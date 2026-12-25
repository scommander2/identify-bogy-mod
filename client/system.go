package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"

	"id_bogy/internal/version"
)

// aboutText tells the version of the client and the system it runs on, such as
// "id_bogy v1.2.3 on Ubuntu 24.04.1 LTS (amd64)". The menu shows it under Status.
var aboutText = sync.OnceValue(func() string {
	return fmt.Sprintf("id_bogy %s on %s (%s)", version.Version, systemName(), runtime.GOARCH)
})

// parseOSRelease returns the name in a Linux os-release file, or "Linux".
func parseOSRelease(data string) string {
	for _, l := range strings.Split(data, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(l), "PRETTY_NAME="); ok {
			if name := strings.Trim(value, `"'`); name != "" {
				return name
			}
		}
	}
	return "Linux"
}

// windowsName tells Windows 11 from 10 by the build, because both report version 10.
func windowsName(major, build uint32) string {
	if major == 10 && build >= 22000 {
		major = 11
	}
	return fmt.Sprintf("Windows %d build %d", major, build)
}
