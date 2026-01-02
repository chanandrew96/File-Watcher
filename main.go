package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Create logger
	logger, err := NewLogger(config.GetLogDir(), config.GetLogFormat())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Stop()

	// Create watcher manager
	watcherManager := NewWatcherManager(config, logger)

	// Start watching
	if err := watcherManager.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start watchers: %v\n", err)
		os.Exit(1)
	}
	defer watcherManager.Stop()

	// Create and run GUI
	gui := NewGUI(config, watcherManager, logger)
	defer gui.Stop()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down...")
		watcherManager.Stop()
		logger.Stop()
		gui.Stop()
		os.Exit(0)
	}()

	// Run GUI (blocking)
	gui.Run()
}
