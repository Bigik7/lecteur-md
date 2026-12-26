//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

func showError(msg string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	title, _ := syscall.UTF16PtrFromString("LecteurMD")
	text, _ := syscall.UTF16PtrFromString(msg)
	_, _, _ = proc.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}
