//go:build windows
// +build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW      = user32.NewProc("MessageBoxW")
)

const (
	MB_OK                = 0x00000000
	MB_ICONERROR         = 0x00000010
	MB_TOPMOST           = 0x00040000
)

// showWindowsMessageBox shows a Windows message box
func showWindowsMessageBox(message string) error {
	title, _ := syscall.UTF16PtrFromString("File Watcher - Error")
	text, _ := syscall.UTF16PtrFromString(message)
	
	ret, _, _ := procMessageBoxW.Call(
		0, // hWnd
		uintptr(unsafe.Pointer(text)),
		uintptr(unsafe.Pointer(title)),
		MB_OK|MB_ICONERROR|MB_TOPMOST,
	)
	
	_ = ret
	return nil
}

