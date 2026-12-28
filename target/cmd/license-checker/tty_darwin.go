//go:build darwin

package main

import (
	"syscall"
	"unsafe"
)

func isTTY(fd uintptr) bool {
	var t syscall.Termios
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGETA, uintptr(unsafe.Pointer(&t)))
	return err == 0
}
