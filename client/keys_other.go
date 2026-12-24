//go:build !windows

package main

import "golang.org/x/sys/unix"

// inForeground is false for a program started with "&". Changing the terminal
// would stop such a program.
func inForeground(fd int) bool {
	group, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP)
	return err == nil && group == unix.Getpgrp()
}
