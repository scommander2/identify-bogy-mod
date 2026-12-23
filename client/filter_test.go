package main

import (
	"strings"
	"testing"
	"time"
)

func TestRangeFilter(t *testing.T) {
	list := []Contact{{ID: "a", Range: 0}, {ID: "b", Range: 10}, {ID: "c", Range: 25.5}, {ID: "d", Range: 40}, {ID: "e", Range: 40.1}}
	for text, want := range map[string]string{
		"": "abcde", "40": "abcd", "10-40": "bcd", "out:40": "e", "out:10-40": "ae", "25.5-30": "c",
	} {
		f, err := ParseRangeFilter(text)
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		var got strings.Builder
		for _, c := range f.Apply(list) {
			got.WriteString(c.ID)
		}
		if got.String() != want {
			t.Errorf("%q: got %s, want %s", text, got.String(), want)
		}
	}
	for _, text := range []string{"0", "-5", "40-10", "10-10", "abc", "10-", "nan", "inf", "0-inf", "out:", "in:40", "1-2-3"} {
		if _, err := ParseRangeFilter(text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestAnnouncerRespectsRange(t *testing.T) {
	f, _ := ParseRangeFilter("40")
	a, now := NewAnnouncer(nil, f, nil), time.Now()
	near, far := Contact{ID: "1", IFF: "hostile", Range: 39}, Contact{ID: "1", IFF: "hostile", Range: 41}
	if _, _, ok := a.next([]Contact{far}, now); ok {
		t.Error("announced a contact outside the range")
	}
	if _, _, ok := a.next([]Contact{near}, now); !ok {
		t.Error("contact entering the range not announced")
	}
	a.spoken["1"] = report{near, now}
	a.next([]Contact{far}, now)
	if _, _, ok := a.next([]Contact{near}, now); ok {
		t.Error("contact crossing the limit announced again")
	}
}
