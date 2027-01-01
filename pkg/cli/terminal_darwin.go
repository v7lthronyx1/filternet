package cli

import (
	"syscall"
	"unsafe"
)

func termios(fd uintptr, request uintptr, t *syscall.Termios) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, request, uintptr(unsafe.Pointer(t))); e != 0 {
		return e
	}
	return nil
}

func isTerminal(fd uintptr) bool {
	var t syscall.Termios
	return termios(fd, syscall.TIOCGETA, &t) == nil
}

func hideInput(fd uintptr) (func(), error) {
	var old syscall.Termios
	if err := termios(fd, syscall.TIOCGETA, &old); err != nil {
		return nil, err
	}
	hidden := old
	hidden.Lflag &^= syscall.ECHO
	hidden.Lflag |= syscall.ICANON | syscall.ISIG
	if err := termios(fd, syscall.TIOCSETA, &hidden); err != nil {
		return nil, err
	}
	return func() { _ = termios(fd, syscall.TIOCSETA, &old) }, nil
}
