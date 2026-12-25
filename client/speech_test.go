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
		"MiG-29S, bearing 0 4 7, range 22.4 miles, altitude 18520 feet, hostile, red": {
			Type: "MiG-29S", Bearing: 47.3, Range: 22.44, Altitude: 18519.6, IFF: "hostile", Coalition: "red"},
		"F-16C 50, bearing 0 0 0, range 1.2 miles, altitude 0 feet, friendly, blue": {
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
	a := NewAnnouncer(nil, Filter{}, nil)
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
	go NewAnnouncer(func(_ context.Context, text string) error { said <- text; return nil }, Filter{}, nil).Run(s)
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

	bad := NewAnnouncer(func(context.Context, string) error { return errors.New("no\nsound") }, Filter{}, nil)
	go bad.Run(s)
	for end := time.Now().Add(2 * time.Second); bad.Status() != "voice failed: no sound"; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("status %q", bad.Status())
		}
	}
}

func TestHasUpdate(t *testing.T) {
	t0 := time.Now()
	old := Contact{Type: "Su-27", IFF: "hostile", Bearing: 350, Range: 40, Altitude: 20000}
	with := func(change func(*Contact)) Contact { c := old; change(&c); return c }
	for name, c := range map[string]struct {
		contact Contact
		after   time.Duration
		every   time.Duration
		want    bool
	}{
		"realtime, unchanged":  {old, 0, realtime, true},
		"interval, too soon":   {with(func(c *Contact) { c.Range = 5 }), 19 * time.Second, 20 * time.Second, false},
		"interval, unchanged":  {old, 20 * time.Second, 20 * time.Second, true},
		"change, unchanged":    {old, time.Hour, onChange, false},
		"change, closer":       {with(func(c *Contact) { c.Range = 35 }), 0, onChange, true},
		"change, slightly":     {with(func(c *Contact) { c.Range = 35.1 }), time.Hour, onChange, false},
		"change, across north": {with(func(c *Contact) { c.Bearing = 10 }), 0, onChange, true},
		"change, small turn":   {with(func(c *Contact) { c.Bearing = 9 }), time.Hour, onChange, false},
		"change, climbed":      {with(func(c *Contact) { c.Altitude = 23000 }), 0, onChange, true},
		"change, coalition":    {with(func(c *Contact) { c.Coalition = "red" }), 0, onChange, true},
		"change, type":         {with(func(c *Contact) { c.Type = "Su-30" }), 0, onChange, true},
	} {
		if got := hasUpdate(report{old, t0}, c.contact, t0.Add(c.after), c.every); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestParseUpdate(t *testing.T) {
	for text, want := range map[string]time.Duration{
		"": 30 * time.Second, "Realtime": realtime, "change": onChange, "10s": 10 * time.Second, "45": 45 * time.Second, "2m": 2 * time.Minute, "1h": time.Hour,
	} {
		if got, err := ParseUpdate(text); err != nil || got != want {
			t.Errorf("%q: got %v, %v", text, got, err)
		}
	}
	for _, text := range []string{"0", "0s", "-5s", "1.5s", "500ms", "2h", "often"} {
		if _, err := ParseUpdate(text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestUpdateOrder(t *testing.T) {
	t0 := time.Now()
	a := NewAnnouncer(nil, Filter{}, nil)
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
		a := NewAnnouncer(nil, Filter{}, iffs)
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

// Contacts behind "... and N more" are not on the display, so they are not read out.
func TestSpeechStopsAtTheLastRow(t *testing.T) {
	now := time.Now()
	list := []Contact{{ID: "a", IFF: "neutral"}, {ID: "b", IFF: "hostile"}, {ID: "c", IFF: "unknown"}, {ID: "d", IFF: "hostile"}}
	// Neutral has no row. Unknown has one, but is not read out.
	a := NewAnnouncer(nil, Filter{}.ShowOnly([]string{"hostile", "unknown"}), []string{"hostile"})
	read := func() (ids string) {
		for c, _, ok := a.next(list, now); ok; c, _, ok = a.next(list, now) {
			ids += c.ID
			a.spoken[c.ID] = report{c, now}
		}
		return ids
	}
	a.SetView(view{rows: 2})
	if got := read(); got != "b" {
		t.Errorf("two rows: read %q", got)
	}
	a.SetView(view{rows: 3})
	if got := read(); got != "d" {
		t.Errorf("one more row: read %q", got)
	}
}

// What is read out must be what the table shows.
func TestSpeechMatchesDisplay(t *testing.T) {
	c := Contact{Type: "MiG-29S", Bearing: 47.6, Range: 22.46, Altitude: 18519.6, IFF: "hostile", Coalition: "red"}
	lines := buildLines([]Contact{c}, Filter{}, view{rows: 9}, "", "")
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
