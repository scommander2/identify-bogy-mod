//go:build !windows

package main

import "os"

func systemName() string {
	data, _ := os.ReadFile("/etc/os-release") // without it, the name is "Linux"
	return parseOSRelease(string(data))
}
