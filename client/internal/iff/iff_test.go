package iff

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	for text, want := range map[string][]string{
		"": nil, "hostile": {"hostile"}, " Unknown , neutral,unknown": {"unknown", "neutral"},
	} {
		if got, err := Parse("-show-iff", text); err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: got %q, %v", text, got, err)
		}
	}
	for _, text := range []string{"foe", "hostile,", ",", "hostile unknown"} {
		if _, err := Parse("-show-iff", text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}
