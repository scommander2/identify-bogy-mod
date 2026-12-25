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

func TestShowOnly(t *testing.T) {
	list := []Contact{{ID: "h", IFF: "hostile", Range: 5}, {ID: "u", IFF: "unknown", Range: 50}, {ID: "n", IFF: "neutral", Range: 5}, {ID: "f", IFF: "friendly", Range: 5}}
	near, _ := ParseRangeFilter("40")
	for _, c := range []struct {
		filter     Filter
		kinds      []string
		ids, title string
	}{
		{Filter{}, nil, "hunf", "all ranges"},
		{Filter{}, []string{"friendly", "hostile"}, "hf", "all ranges, only hostile, friendly"},
		{near, []string{"hostile", "unknown"}, "h", "showing 0 to 40 nm, only hostile, unknown"},
	} {
		f, ids := c.filter.ShowOnly(c.kinds), ""
		for _, contact := range f.Apply(list) {
			ids += contact.ID
		}
		if ids != c.ids || f.String() != c.title {
			t.Errorf("%v: got %s, %q", c.kinds, ids, f)
		}
	}
	out := renderText(buildLines(list, Filter{}.ShowOnly([]string{"neutral"}), view{rows: 9}, "", ""))
	if !strings.Contains(out, "only neutral  hidden: 3") || strings.Contains(out, "HOSTILE") {
		t.Errorf("display:\n%s", out)
	}
	a := NewAnnouncer(nil, Filter{}.ShowOnly([]string{"neutral"}), nil)
	if c, _, ok := a.next(list, time.Now()); !ok || c.ID != "n" {
		t.Errorf("read out %q, which is not shown", c.ID)
	}
}
