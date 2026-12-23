//go:build !windows

package main

import (
	"strings"
	"testing"
)

func TestSpeechCommand(t *testing.T) {
	for _, c := range []struct {
		program      int
		gender, want string
	}{
		{0, "", "-- hi"},
		{0, "male", "-v en+m3 -- hi"},
		{1, "female", "-v en+f3 -- hi"},
		{2, "", "--wait -- hi"},
		{2, "female", "--wait -t female1 -- hi"},
	} {
		if got := strings.Join(speechPrograms[c.program].command(c.gender, "hi"), " "); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}
