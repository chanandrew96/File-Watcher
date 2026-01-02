package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/zalando/go-keyring"
)

// Config represents the application configuration
type Config struct {
	Directories []DirectoryConfig `json:"directories"`
	LogDir      string            `json:"log_dir"`
	LogFormat   string            `json:"log_format"` // "json" or "text"
	mu          sync.RWMutex      `json:"-"`
}

// DirectoryConfig represents a monitored directory with optional credentials
type DirectoryConfig struct {
	Path     string `json:"path"`
	Username string `json:"username,omitempty"` // For SMB/NFS
	Password string `json:"-"`                  // Never stored in JSON, use keyring
	IsSMB    bool   `json:"is_smb,omitempty"`
	IsNFS    bool   `json:"is_nfs,omitempty"`
}

const (
	ConfigFileName = "config.json"
	ServiceName    = "file-watcher"
	LogFormatJSON  = "json"
	LogFormatText  = "text"
)

// LoadConfig loads configuration from JSON file, creates default if missing
func LoadConfig() (*Config, error) {
	configPath := getConfigPath()
	
	config := &Config{
		Directories: []DirectoryConfig{},
		LogDir:       getDefaultLogDir(),
		LogFormat:   LogFormatText,
	}

	// Try to load existing config
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Create default config
			if err := SaveConfig(config); err != nil {
				return nil, fmt.Errorf("failed to create default config: %w", err)
			}
			return config, nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Load passwords from keyring
	for i := range config.Directories {
		if config.Directories[i].Username != "" {
			password, err := keyring.Get(ServiceName, config.Directories[i].Path)
			if err == nil {
				config.Directories[i].Password = password
			}
		}
	}

	return config, nil
}

// SaveConfig saves configuration to JSON file (without passwords)
func SaveConfig(config *Config) error {
	config.mu.RLock()
	defer config.mu.RUnlock()

	configPath := getConfigPath()
	
	// Ensure config directory exists
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create a copy without passwords for JSON
	saveConfig := &Config{
		Directories: make([]DirectoryConfig, len(config.Directories)),
		LogDir:      config.LogDir,
		LogFormat:   config.LogFormat,
	}

	for i, dir := range config.Directories {
		saveConfig.Directories[i] = DirectoryConfig{
			Path:     dir.Path,
			Username: dir.Username,
			IsSMB:    dir.IsSMB,
			IsNFS:    dir.IsNFS,
		}
		// Save password to keyring if provided
		if dir.Password != "" && dir.Username != "" {
			if err := keyring.Set(ServiceName, dir.Path, dir.Password); err != nil {
				// Log warning but continue
				fmt.Printf("Warning: failed to save password to keyring: %v\n", err)
			}
		}
	}

	data, err := json.MarshalIndent(saveConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// AddDirectory adds a new directory to monitor
func (c *Config) AddDirectory(dir DirectoryConfig) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Check for duplicates
	for _, existing := range c.Directories {
		if existing.Path == dir.Path {
			return fmt.Errorf("directory already exists: %s", dir.Path)
		}
	}

	c.Directories = append(c.Directories, dir)
	return SaveConfig(c)
}

// RemoveDirectory removes a directory from monitoring
func (c *Config) RemoveDirectory(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, dir := range c.Directories {
		if dir.Path == path {
			// Remove password from keyring
			if dir.Username != "" {
				_ = keyring.Delete(ServiceName, dir.Path)
			}
			c.Directories = append(c.Directories[:i], c.Directories[i+1:]...)
			return SaveConfig(c)
		}
	}

	return fmt.Errorf("directory not found: %s", path)
}

// UpdateDirectory updates an existing directory configuration
func (c *Config) UpdateDirectory(oldPath string, newDir DirectoryConfig) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, dir := range c.Directories {
		if dir.Path == oldPath {
			// Remove old password from keyring if path changed
			if oldPath != newDir.Path && dir.Username != "" {
				_ = keyring.Delete(ServiceName, oldPath)
			}
			c.Directories[i] = newDir
			// Save new password to keyring
			if newDir.Password != "" && newDir.Username != "" {
				_ = keyring.Set(ServiceName, newDir.Path, newDir.Password)
			}
			return SaveConfig(c)
		}
	}

	return fmt.Errorf("directory not found: %s", oldPath)
}

// GetDirectories returns a copy of directories list
func (c *Config) GetDirectories() []DirectoryConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]DirectoryConfig, len(c.Directories))
	copy(result, c.Directories)
	return result
}

// SetLogDir sets the log directory
func (c *Config) SetLogDir(dir string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.LogDir = dir
	return SaveConfig(c)
}

// GetLogDir returns the log directory
func (c *Config) GetLogDir() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.LogDir
}

// SetLogFormat sets the log format
func (c *Config) SetLogFormat(format string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if format != LogFormatJSON && format != LogFormatText {
		return fmt.Errorf("invalid log format: %s", format)
	}

	c.LogFormat = format
	return SaveConfig(c)
}

// GetLogFormat returns the log format
func (c *Config) GetLogFormat() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.LogFormat
}

// getConfigPath returns the platform-specific config file path
func getConfigPath() string {
	var configDir string
	switch runtime.GOOS {
	case "windows":
		configDir = filepath.Join(os.Getenv("APPDATA"), "FileWatcher")
	case "darwin":
		configDir = filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "FileWatcher")
	default: // Linux and others
		configDir = filepath.Join(os.Getenv("HOME"), ".config", "file-watcher")
	}
	return filepath.Join(configDir, ConfigFileName)
}

// getDefaultLogDir returns the platform-specific default log directory
func getDefaultLogDir() string {
	var logDir string
	switch runtime.GOOS {
	case "windows":
		logDir = filepath.Join(os.Getenv("APPDATA"), "FileWatcher", "logs")
	case "darwin":
		logDir = filepath.Join(os.Getenv("HOME"), "Library", "Logs", "FileWatcher")
	default: // Linux and others
		logDir = filepath.Join(os.Getenv("HOME"), ".local", "share", "file-watcher", "logs")
	}
	return logDir
}

