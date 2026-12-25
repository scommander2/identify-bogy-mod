package main

import (
	"strings"
	"testing"
)

func TestSystemNames(t *testing.T) {
	for data, want := range map[string]string{
		"NAME=\"Ubuntu\"\nPRETTY_NAME=\"Ubuntu 24.04.1 LTS\"\n": "Ubuntu 24.04.1 LTS",
		"PRETTY_NAME='CentOS Stream 9'":                         "CentOS Stream 9",
		"PRETTY_NAME=\"\"\n":                                    "Linux",
		"":                                                      "Linux",
	} {
		if got := parseOSRelease(data); got != want {
			t.Errorf("%q: got %q, want %q", data, got, want)
		}
	}
	for build, want := range map[uint32]string{19045: "Windows 10 build 19045", 22000: "Windows 11 build 22000"} {
		if got := windowsName(10, build); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestMenuShowsVersionAndSystem(t *testing.T) {
	m := newTestMenu(t, nil)
	press(m, "M")
	if text := menuText(m); !strings.Contains(text, "id_bogy dev on "+systemName()) {
		t.Errorf("not in the menu: %s", text)
	}
}
