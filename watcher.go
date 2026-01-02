package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// WatcherManager manages multiple file system watchers
type WatcherManager struct {
	watchers map[string]*fsnotify.Watcher
	config   *Config
	logger   *Logger
	stopCh   chan struct{}
	wg       sync.WaitGroup
	mu       sync.RWMutex
}

// NewWatcherManager creates a new watcher manager
func NewWatcherManager(config *Config, logger *Logger) *WatcherManager {
	return &WatcherManager{
		watchers: make(map[string]*fsnotify.Watcher),
		config:   config,
		logger:   logger,
		stopCh:   make(chan struct{}),
	}
}

// Start starts watching all configured directories
func (wm *WatcherManager) Start() error {
	directories := wm.config.GetDirectories()

	for _, dir := range directories {
		if err := wm.AddWatcher(dir); err != nil {
			fmt.Printf("Warning: failed to add watcher for %s: %v\n", dir.Path, err)
		}
	}

	// Start network access checker
	wm.wg.Add(1)
	go wm.checkNetworkAccess()

	return nil
}

// Stop stops all watchers
func (wm *WatcherManager) Stop() {
	close(wm.stopCh)

	wm.mu.Lock()
	for path, watcher := range wm.watchers {
		watcher.Close()
		delete(wm.watchers, path)
	}
	wm.mu.Unlock()

	wm.wg.Wait()
}

// AddWatcher adds a watcher for a directory
func (wm *WatcherManager) AddWatcher(dir DirectoryConfig) error {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	// Check if already watching
	if _, exists := wm.watchers[dir.Path]; exists {
		return fmt.Errorf("already watching: %s", dir.Path)
	}

	// Handle SMB/NFS paths
	watchPath := dir.Path
	if dir.IsSMB {
		// For SMB, we need to mount or access it first
		if err := wm.validateSMBAccess(dir); err != nil {
			return fmt.Errorf("SMB access validation failed: %w", err)
		}
		// On Windows, UNC paths can be watched directly
		// On Linux/macOS, SMB needs to be mounted first
		if runtime.GOOS != "windows" {
			return fmt.Errorf("SMB paths on non-Windows require manual mount")
		}
	} else if dir.IsNFS {
		// NFS paths should be mounted
		if err := wm.isPathAccessible(dir.Path); err != nil {
			return fmt.Errorf("NFS path not accessible: %s: %w", dir.Path, err)
		}
	} else {
		// Local path - check accessibility
		if err := wm.isPathAccessible(dir.Path); err != nil {
			return fmt.Errorf("local path not accessible: %s: %w", dir.Path, err)
		}
	}

	// Create fsnotify watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}

	// Add the path
	if err := watcher.Add(watchPath); err != nil {
		watcher.Close()
		return fmt.Errorf("failed to add path to watcher: %w", err)
	}

	wm.watchers[dir.Path] = watcher

	// Start goroutine to handle events
	wm.wg.Add(1)
	go wm.watchEvents(dir.Path, watcher)

	return nil
}

// RemoveWatcher removes a watcher for a directory
func (wm *WatcherManager) RemoveWatcher(path string) error {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	watcher, exists := wm.watchers[path]
	if !exists {
		return fmt.Errorf("watcher not found: %s", path)
	}

	watcher.Close()
	delete(wm.watchers, path)
	return nil
}

// watchEvents handles file system events for a watcher
func (wm *WatcherManager) watchEvents(path string, watcher *fsnotify.Watcher) {
	defer wm.wg.Done()

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}

			// Handle the event
			wm.handleEvent(path, event)

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			wm.logger.LogError(fmt.Sprintf("Watcher error for %s: %v", path, err))

		case <-wm.stopCh:
			return
		}
	}
}

// handleEvent processes a file system event
func (wm *WatcherManager) handleEvent(basePath string, event fsnotify.Event) {
	eventType := ""
	switch {
	case event.Op&fsnotify.Create == fsnotify.Create:
		eventType = "CREATE"
	case event.Op&fsnotify.Write == fsnotify.Write:
		eventType = "MODIFY"
	case event.Op&fsnotify.Remove == fsnotify.Remove:
		eventType = "DELETE"
	case event.Op&fsnotify.Rename == fsnotify.Rename:
		eventType = "RENAME"
	case event.Op&fsnotify.Chmod == fsnotify.Chmod:
		eventType = "PERMISSION_CHANGE"
	}

	if eventType != "" {
		// Get file info if possible
		info, err := os.Stat(event.Name)
		var size int64
		var isDir bool
		var mode os.FileMode
		if err == nil {
			size = info.Size()
			isDir = info.IsDir()
			mode = info.Mode()
		}

		wm.logger.LogEvent(LogEvent{
			Timestamp: time.Now(),
			Path:      basePath,
			File:      event.Name,
			Event:     eventType,
			Size:      size,
			IsDir:     isDir,
			Mode:      mode.String(),
		})
	}
}

// validateSMBAccess validates SMB access with credentials
func (wm *WatcherManager) validateSMBAccess(dir DirectoryConfig) error {
	if runtime.GOOS == "windows" {
		// On Windows, UNC paths can be accessed directly if credentials are set
		// We'll just check if the path is accessible
		return wm.isPathAccessible(dir.Path)
	}

	// For Linux/macOS, SMB needs to be mounted
	// This is a simplified check - in production, you'd want to use go-smb2
	// to actually connect and verify credentials
	if dir.Username != "" && dir.Password != "" {
		// Try to connect using go-smb2
		return wm.testSMBConnection(dir)
	}

	return nil
}

// testSMBConnection tests SMB connection using go-smb2
func (wm *WatcherManager) testSMBConnection(dir DirectoryConfig) error {
	// Parse UNC path: \\server\share\path
	path := strings.TrimPrefix(dir.Path, "\\\\")
	parts := strings.SplitN(path, "\\", 2)
	if len(parts) < 2 {
		return fmt.Errorf("invalid SMB path format")
	}

	server := parts[0]
	sharePath := parts[1]
	shareParts := strings.SplitN(sharePath, "\\", 2)
	share := shareParts[0]

	// This is a placeholder - actual SMB connection would require more setup
	// For now, we'll just validate the path format
	_ = server
	_ = share

	return nil
}

// isPathAccessible checks if a path is accessible
func (wm *WatcherManager) isPathAccessible(path string) error {
	_, err := os.Stat(path)
	return err
}

// checkNetworkAccess periodically checks for network access on SMB/NFS paths
func (wm *WatcherManager) checkNetworkAccess() {
	defer wm.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			directories := wm.config.GetDirectories()
			for _, dir := range directories {
				if dir.IsSMB || dir.IsNFS {
					if wm.isPathAccessible(dir.Path) == nil {
						wm.logger.LogEvent(LogEvent{
							Timestamp: time.Now(),
							Path:      dir.Path,
							File:      "",
							Event:     "NETWORK_ACCESS_DETECTED",
							Size:      0,
							IsDir:     false,
							Mode:      "",
						})
					}
				}
			}

		case <-wm.stopCh:
			return
		}
	}
}

// checkFileLocks checks for file locks using platform-specific commands
func (wm *WatcherManager) checkFileLocks(path string) ([]string, error) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		// Use 'net file' to check open files
		cmd = "net"
		args = []string{"file"}
	case "darwin", "linux":
		// Use 'lsof' to check open files
		cmd = "lsof"
		args = []string{"+D", path}
	default:
		return nil, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	// This would require os/exec to run - simplified for now
	_ = cmd
	_ = args

	return nil, nil
}
