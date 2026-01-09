package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
)

func main() {
	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		showError("Failed to load config", err)
		os.Exit(1)
	}

	// Create logger
	logger, err := NewLogger(config.GetLogDir(), config.GetLogFormat())
	if err != nil {
		showError("Failed to create logger", err)
		os.Exit(1)
	}
	defer logger.Stop()

	// Create watcher manager
	watcherManager := NewWatcherManager(config, logger)

	// Start watching (non-blocking - continue even if some watchers fail)
	if err := watcherManager.Start(); err != nil {
		// Log warning but continue - user can add directories via GUI
		logger.LogError(fmt.Sprintf("Warning: Some watchers failed to start: %v", err))
	}
	defer watcherManager.Stop()

	// Create and run GUI
	gui, err := NewGUI(config, watcherManager, logger)
	if err != nil {
		showError("Failed to create GUI", err)
		os.Exit(1)
	}
	defer gui.Stop()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		watcherManager.Stop()
		logger.Stop()
		gui.Stop()
		os.Exit(0)
	}()

	// Run GUI (blocking)
	gui.Run()
}

// showError displays error message to user
func showError(title string, err error) {
	errorMsg := fmt.Sprintf("%s: %v", title, err)
	fmt.Fprintf(os.Stderr, "%s\n", errorMsg)
	
	// Try to show message box on Windows if possible
	// This helps when console is hidden (windowsgui flag)
	if runtime.GOOS == "windows" {
		// Use Windows API to show message box
		_ = showWindowsMessageBox(errorMsg)
	}
}

