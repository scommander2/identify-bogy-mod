// Package iff holds the kinds of contact, shared by the client and the test program.
package iff

import (
	"fmt"
	"slices"
	"strings"
)

var Kinds = []string{"hostile", "unknown", "neutral", "friendly"}

// Parse reads a list such as "hostile,unknown", without duplicates. Empty gives
// nil, which means all. option is named in the error.
func Parse(option, text string) ([]string, error) {
	if text == "" {
		return nil, nil
	}
	var kinds []string
	for _, name := range strings.Split(text, ",") {
		name = strings.ToLower(strings.TrimSpace(name))
		if !slices.Contains(Kinds, name) {
			return nil, fmt.Errorf("invalid %s %q: use hostile, unknown, neutral and friendly, separated by commas", option, text)
		}
		if !slices.Contains(kinds, name) {
			kinds = append(kinds, name)
		}
	}
	return kinds, nil
}
