package cli

import "syscall"

const enableEchoInput = 0x0004

var setConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

func isTerminal(fd uintptr) bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(fd), &mode) == nil
}

func hideInput(fd uintptr) (func(), error) {
	var old uint32
	if err := syscall.GetConsoleMode(syscall.Handle(fd), &old); err != nil {
		return nil, err
	}
	if ok, _, err := setConsoleMode.Call(fd, uintptr(old&^enableEchoInput)); ok == 0 {
		return nil, err
	}
	return func() { _, _, _ = setConsoleMode.Call(fd, uintptr(old)) }, nil
}
