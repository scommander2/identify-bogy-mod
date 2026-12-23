//go:build !windows

package main

import (
	"context"
	"errors"
	"os/exec"
)

type speechProgram struct {
	name   string
	args   []string
	gender map[string][]string // extra arguments for each voice
}

var espeakVoices = map[string][]string{"male": {"-v", "en+m3"}, "female": {"-v", "en+f3"}}

var speechPrograms = []speechProgram{
	{"espeak-ng", nil, espeakVoices},
	{"espeak", nil, espeakVoices},
	{"spd-say", []string{"--wait"}, map[string][]string{"male": {"-t", "male1"}, "female": {"-t", "female1"}}},
}

func (p speechProgram) command(gender, text string) []string {
	args := append([]string{}, p.args...)
	args = append(args, p.gender[gender]...)
	return append(args, "--", text)
}

// newVoice uses the first speech program found on the system. gender is "male",
// "female" or "" for the program's default voice.
func newVoice(gender string) (func(context.Context, string) error, error) {
	for _, p := range speechPrograms {
		path, err := exec.LookPath(p.name)
		if err != nil {
			continue
		}
		return func(ctx context.Context, text string) error {
			return runVoice(exec.CommandContext(ctx, path, p.command(gender, text)...))
		}, nil
	}
	return nil, errors.New("-speak needs a speech program: install espeak-ng (see doc/installation.md)")
}
