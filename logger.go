package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogEvent represents a file system event to be logged
type LogEvent struct {
	Timestamp time.Time `json:"timestamp"`
	Path      string    `json:"path"`
	File      string    `json:"file"`
	Event     string    `json:"event"`
	Size      int64     `json:"size,omitempty"`
	IsDir     bool      `json:"is_dir,omitempty"`
	Mode      string    `json:"mode,omitempty"`
}

// Logger handles logging of file system events
type Logger struct {
	logDir  string
	format  string
	file    *os.File
	mu      sync.RWMutex
	eventCh chan LogEvent
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

// NewLogger creates a new logger instance
func NewLogger(logDir, format string) (*Logger, error) {
	logger := &Logger{
		logDir:  logDir,
		format:  format,
		eventCh: make(chan LogEvent, 100),
		stopCh:  make(chan struct{}),
	}

	// Ensure log directory exists
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Open log file
	if err := logger.openLogFile(); err != nil {
		return nil, err
	}

	// Start event processor
	logger.wg.Add(1)
	go logger.processEvents()

	return logger, nil
}

// openLogFile opens or creates the log file
func (l *Logger) openLogFile() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Close existing file if open
	if l.file != nil {
		l.file.Close()
	}

	// Generate log file name based on format
	var filename string
	if l.format == "json" {
		filename = fmt.Sprintf("file-watcher-%s.json", time.Now().Format("2006-01-02"))
	} else {
		filename = fmt.Sprintf("file-watcher-%s.log", time.Now().Format("2006-01-02"))
	}

	filepath := filepath.Join(l.logDir, filename)

	// Open file in append mode
	file, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	l.file = file
	return nil
}

// UpdateLogDir updates the log directory and reopens the log file
func (l *Logger) UpdateLogDir(newDir string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Ensure new log directory exists
	if err := os.MkdirAll(newDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	l.logDir = newDir
	return l.openLogFile()
}

// UpdateFormat updates the log format and reopens the log file
func (l *Logger) UpdateFormat(newFormat string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if newFormat != "json" && newFormat != "text" {
		return fmt.Errorf("invalid log format: %s", newFormat)
	}

	l.format = newFormat
	return l.openLogFile()
}

// LogEvent logs a file system event
func (l *Logger) LogEvent(event LogEvent) {
	select {
	case l.eventCh <- event:
	default:
		// Channel full, log error
		fmt.Printf("Warning: event channel full, dropping event\n")
	}
}

// LogError logs an error message
func (l *Logger) LogError(message string) {
	event := LogEvent{
		Timestamp: time.Now(),
		Path:      "",
		File:      "",
		Event:     "ERROR",
	}

	// Add error message to file path field for text format
	if l.format == "text" {
		event.Path = message
	}

	l.LogEvent(event)
}

// processEvents processes events from the channel and writes to file
func (l *Logger) processEvents() {
	defer l.wg.Done()

	for {
		select {
		case event := <-l.eventCh:
			if err := l.writeEvent(event); err != nil {
				fmt.Printf("Error writing log event: %v\n", err)
			}

		case <-l.stopCh:
			// Drain remaining events
			for {
				select {
				case event := <-l.eventCh:
					l.writeEvent(event)
				default:
					return
				}
			}
		}
	}
}

// writeEvent writes an event to the log file
func (l *Logger) writeEvent(event LogEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Check if we need to rotate log file (new day)
	currentFilename := l.file.Name()
	var expectedFilename string
	if l.format == "json" {
		expectedFilename = fmt.Sprintf("file-watcher-%s.json", time.Now().Format("2006-01-02"))
	} else {
		expectedFilename = fmt.Sprintf("file-watcher-%s.log", time.Now().Format("2006-01-02"))
	}

	if filepath.Base(currentFilename) != expectedFilename {
		// Need to rotate
		if err := l.openLogFile(); err != nil {
			return err
		}
	}

	var line string
	if l.format == "json" {
		data, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("failed to marshal event: %w", err)
		}
		line = string(data) + "\n"
	} else {
		// Text format
		line = fmt.Sprintf("[%s] %s | %s | %s | Size: %d | Dir: %v | Mode: %s\n",
			event.Timestamp.Format("2006-01-02 15:04:05.000"),
			event.Event,
			event.Path,
			event.File,
			event.Size,
			event.IsDir,
			event.Mode,
		)
	}

	_, err := l.file.WriteString(line)
	if err != nil {
		return fmt.Errorf("failed to write to log file: %w", err)
	}

	// Flush to ensure data is written
	return l.file.Sync()
}

// GetLogPath returns the current log file path
func (l *Logger) GetLogPath() string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.file != nil {
		return l.file.Name()
	}
	return ""
}

// GetLogDir returns the log directory
func (l *Logger) GetLogDir() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.logDir
}

// Stop stops the logger and closes the log file
func (l *Logger) Stop() {
	close(l.stopCh)
	l.wg.Wait()

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
}

// ReadLogs reads log entries from the current log file
func (l *Logger) ReadLogs(maxLines int) ([]string, error) {
	l.mu.RLock()
	logPath := l.GetLogPath()
	l.mu.RUnlock()

	if logPath == "" {
		return []string{}, nil
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read log file: %w", err)
	}

	lines := []string{}
	currentLine := ""
	for _, b := range data {
		if b == '\n' {
			if currentLine != "" {
				lines = append(lines, currentLine)
				currentLine = ""
				if maxLines > 0 && len(lines) >= maxLines {
					break
				}
			}
		} else {
			currentLine += string(b)
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	// Return last maxLines if specified
	if maxLines > 0 && len(lines) > maxLines {
		return lines[len(lines)-maxLines:], nil
	}

	return lines, nil
}
