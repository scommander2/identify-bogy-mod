package main

import (
	"os"
	"syscall"
)

// enableANSI turns on escape sequences, which the classic Windows console
// leaves off by default.
func enableANSI() {
	const enableVirtualTerminalProcessing = 0x0004
	h := syscall.Handle(os.Stdout.Fd())
	var mode uint32
	if syscall.GetConsoleMode(h, &mode) != nil {
		return // output is redirected
	}
	syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode").
		Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
}
