//go:build !windows

package main

import (
	"io"
	"log"

	"github.com/jezek/xgb"
	"golang.org/x/exp/shiny/driver/x11driver"
	"golang.org/x/exp/shiny/screen"
)

func driverMain(f func(screen.Screen)) {
	xgb.Logger = log.New(io.Discard, "", 0) // failing to connect is normal: we use text mode
	x11driver.Main(f)
}

func closeOwnConsole() {}
