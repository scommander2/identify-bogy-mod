package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"id_bogy/internal/iff"
)

func TestPhrase(t *testing.T) {
	cases := map[string]Contact{
		"MiG-29S, bearing 0 4 7, range 22.4 miles, altitude 18520 feet, hostile, red, other side": {
			Type: "MiG-29S", Bearing: 47.3, Range: 22.44, Altitude: 18519.6, IFF: "hostile", Coalition: "red"},
		"F-16C 50, bearing 0 0 0, range 1.2 miles, altitude 0 feet, friendly, blue, my side": {
			Type: "F-16C_50", Bearing: 359.7, Range: 1.2, Altitude: -0.3, IFF: "friendly", Coalition: "blue"},
		"Yak-40, bearing 1 8 0, range 0.3 miles, altitude 90 feet, neutral": {
			Type: "Yak-40", Bearing: 180, Range: 0.3, Altitude: 90, IFF: "neutral", Coalition: "neutral"},
		"Su-27, bearing 1 8 0, range 5.0 miles, altitude 90 feet, unknown, red": {
			Type: "Su-27", Bearing: 180, Range: 5, Altitude: 90, IFF: "unknown", Coalition: "red"},
	}
	for want, c := range cases {
		if got := Phrase(c); got != want {
			t.Errorf("got  %q\nwant %q", got, want)
		}
	}
}

func TestAnnouncerOrder(t *testing.T) {
	a := NewAnnouncer(nil, RangeFilter{}, nil)
	list := []Contact{{ID: "f", IFF: "friendly"}, {ID: "h1", IFF: "hostile"}, {ID: "u", IFF: "unknown"}, {ID: "h2", IFF: "hostile"}}
	drain := func(cs []Contact) string {
		var ids []string
		now := time.Now()
		for c, _, ok := a.next(cs, now); ok; c, _, ok = a.next(cs, now) {
			ids = append(ids, c.ID)
			a.spoken[c.ID] = report{c, now}
		}
		return strings.Join(ids, " ")
	}
	if got := drain(list); got != "f h1 u h2" {
		t.Errorf("first pass: %q", got)
	}
	list[2].IFF = "hostile"
	if got := drain(list); got != "u" {
		t.Errorf("after IFF change: %q", got)
	}
	drain(list[1:]) // f is lost
	if got := drain(list); got != "f" {
		t.Errorf("after return: %q", got)
	}
}

func TestAnnouncerSpeaksOnceAndReportsFailure(t *testing.T) {
	s := NewStore(time.Minute)
	s.Update(Contact{ID: "1", Type: "Su-27", IFF: "hostile"}, time.Now())
	said := make(chan string, 10)
	go NewAnnouncer(func(_ context.Context, text string) error { said <- text; return nil }, RangeFilter{}, nil).Run(s)
	select {
	case <-said:
	case <-time.After(2 * time.Second):
		t.Fatal("nothing said")
	}
	select {
	case text := <-said:
		t.Fatalf("said again: %s", text)
	case <-time.After(700 * time.Millisecond):
	}

	bad := NewAnnouncer(func(context.Context, string) error { return errors.New("no\nsound") }, RangeFilter{}, nil)
	go bad.Run(s)
	for end := time.Now().Add(2 * time.Second); bad.Status() != "voice failed: no sound"; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("status %q", bad.Status())
		}
	}
}

func TestHasUpdate(t *testing.T) {
	t0 := time.Now()
	old := Contact{IFF: "hostile", Bearing: 350, Range: 40, Altitude: 20000}
	with := func(change func(*Contact)) Contact { c := old; change(&c); return c }
	for name, c := range map[string]struct {
		contact Contact
		after   time.Duration
		want    bool
	}{
		"unchanged":        {old, time.Hour, false},
		"closer":           {with(func(c *Contact) { c.Range = 35 }), 15 * time.Second, true},
		"too soon":         {with(func(c *Contact) { c.Range = 35 }), 14 * time.Second, false},
		"slightly closer":  {with(func(c *Contact) { c.Range = 35.1 }), time.Hour, false},
		"across north":     {with(func(c *Contact) { c.Bearing = 10 }), time.Minute, true},
		"small turn north": {with(func(c *Contact) { c.Bearing = 9 }), time.Hour, false},
		"climbed":          {with(func(c *Contact) { c.Altitude = 23000 }), time.Minute, true},
		"friendly":         {with(func(c *Contact) { c.IFF = "friendly"; c.Range = 5 }), time.Hour, true},
	} {
		if got := hasUpdate(report{old, t0}, c.contact, t0.Add(c.after)); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestUpdateOrder(t *testing.T) {
	t0 := time.Now()
	a := NewAnnouncer(nil, RangeFilter{}, nil)
	a.spoken["near"] = report{Contact{ID: "near", IFF: "hostile", Range: 20}, t0.Add(time.Second)}
	a.spoken["far"] = report{Contact{ID: "far", IFF: "hostile", Range: 60}, t0}
	list := []Contact{{ID: "near", IFF: "hostile", Range: 10}, {ID: "new", IFF: "friendly", Range: 30}, {ID: "far", IFF: "hostile", Range: 50}}
	now := t0.Add(time.Minute)
	for _, want := range []struct {
		id     string
		update bool
	}{{"new", false}, {"far", true}, {"near", true}} {
		c, update, ok := a.next(list, now)
		if !ok || c.ID != want.id || update != want.update {
			t.Fatalf("got %s update=%v ok=%v, want %+v", c.ID, update, ok, want)
		}
		a.spoken[c.ID] = report{c, now}
	}
	if c, _, ok := a.next(list, now); ok {
		t.Fatalf("read out again: %s", c.ID)
	}
}

func TestSpeakIFF(t *testing.T) {
	now := time.Now()
	list := []Contact{{ID: "n", IFF: "neutral"}, {ID: "f", IFF: "friendly"}, {ID: "h", IFF: "hostile"}, {ID: "u", IFF: "unknown"}}
	for text, want := range map[string]string{
		"": "n f h u", "hostile": "h", "friendly,hostile": "f h", " Unknown , neutral,unknown": "n u", "neutral,friendly,hostile,unknown": "n f h u",
	} {
		iffs, err := iff.Parse("-speak-iff", text)
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		a := NewAnnouncer(nil, RangeFilter{}, iffs)
		var ids []string
		for c, _, ok := a.next(list, now); ok; c, _, ok = a.next(list, now) {
			ids = append(ids, c.ID)
			a.spoken[c.ID] = report{c, now}
		}
		if got := strings.Join(ids, " "); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
	for _, text := range []string{"foe", "hostile,", ",", "hostile unknown"} {
		if _, err := iff.Parse("-speak-iff", text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

// What is read out must be what the table shows.
func TestSpeechMatchesDisplay(t *testing.T) {
	c := Contact{Type: "MiG-29S", Bearing: 47.6, Range: 22.46, Altitude: 18519.6, IFF: "hostile", Coalition: "red"}
	lines := buildLines([]Contact{c}, RangeFilter{}, 0, 9, "", "")
	row := lines[len(lines)-1]
	want := strings.Fields(strings.ToLower(strings.ReplaceAll(row.text+row.tail, ",", "")))
	said := strings.ReplaceAll(strings.ToLower(Phrase(c)), "0 4 8", "048")
	for _, word := range []string{"bearing ", "range ", "miles", "altitude ", "feet", ","} {
		said = strings.ReplaceAll(said, word, "")
	}
	if got := strings.Fields(said); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("said %v, shown %v", got, want)
	}
}
