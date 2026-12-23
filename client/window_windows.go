package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/exp/shiny/driver/windriver"
	"golang.org/x/exp/shiny/screen"
)

func driverMain(f func(screen.Screen)) { windriver.Main(f) }

// closeOwnConsole closes the console window that Windows opens when the program
// is double-clicked. A terminal that the program was started from is kept.
func closeOwnConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	var pids [2]uint32
	n, _, _ := kernel32.NewProc("GetConsoleProcessList").Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	if n == 1 {
		kernel32.NewProc("FreeConsole").Call()
	}
}
