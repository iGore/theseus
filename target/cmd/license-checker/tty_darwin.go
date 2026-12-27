package main

import (
	"syscall"
	"unsafe"
)

func isTTY(fd uintptr) bool {
	var term syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCGETA), uintptr(unsafe.Pointer(&term)))
	return errno == 0
}
