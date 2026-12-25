package main

import "golang.org/x/sys/windows"

func systemName() string {
	v := windows.RtlGetVersion()
	return windowsName(v.MajorVersion, v.BuildNumber)
}
