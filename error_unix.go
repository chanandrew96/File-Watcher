//go:build !windows
// +build !windows

package main

// showWindowsMessageBox is a no-op on non-Windows platforms
func showWindowsMessageBox(message string) error {
	// On non-Windows, errors are shown via stderr
	return nil
}

