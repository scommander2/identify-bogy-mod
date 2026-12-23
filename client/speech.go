package main

import (
	"context"
	"fmt"
	"math"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"
)

// A contact is read out again once it differs this much from the last report,
// but not sooner than updateInterval after it.
const (
	updateRange    = 5.0    // nautical miles
	updateBearing  = 20.0   // degrees
	updateAltitude = 3000.0 // feet
	updateInterval = 15 * time.Second
)

// Announcer reads contacts aloud, one at a time: first when they appear or
// their IFF changes, then again when they have an update.
type Announcer struct {
	say    func(ctx context.Context, text string) error
	filter RangeFilter
	iffs   []string          // kinds of contact to read out; empty means all
	spoken map[string]report // by contact ID

	mu  sync.Mutex
	err error
}

// report is what was last read out for a contact.
type report struct {
	contact Contact
	at      time.Time
}

func NewAnnouncer(say func(context.Context, string) error, filter RangeFilter, iffs []string) *Announcer {
	return &Announcer{say: say, filter: filter, iffs: iffs, spoken: map[string]report{}}
}

// Run announces contacts from the store until the program ends.
func (a *Announcer) Run(store *Store) {
	for {
		contacts, _ := store.Snapshot(time.Now())
		c, update, ok := a.next(contacts, time.Now())
		if !ok {
			time.Sleep(250 * time.Millisecond)
			continue
		}
		text := Phrase(c)
		if update {
			text = "Update, " + text
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := a.say(ctx, text)
		cancel()
		a.mu.Lock()
		a.err = err
		a.mu.Unlock()
		if err != nil {
			time.Sleep(5 * time.Second) // then try again
			continue
		}
		a.spoken[c.ID] = report{c, time.Now()}
	}
}

// Status is shown in the header of the contact table.
func (a *Announcer) Status() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.err != nil {
		text := []rune("voice failed: " + strings.Join(strings.Fields(a.err.Error()), " "))
		return string(text[:min(len(text), 79)]) // keep to one line of the console
	}
	if len(a.iffs) > 0 {
		return "voice on: " + strings.Join(a.iffs, ", ")
	}
	return "voice on"
}

// next picks the contact to read out now, and tells whether it is an update.
// New contacts come before updates. New contacts are read in the order given,
// which is that of the table; updates start with the one that has waited longest. It also forgets lost contacts, but not those that only left
// the chosen range: a contact flying along the limit would otherwise count as new
// again and again.
func (a *Announcer) next(contacts []Contact, now time.Time) (best Contact, update, ok bool) {
	present := map[string]bool{}
	var bestAt time.Time
	for _, c := range contacts {
		present[c.ID] = true
		last, known := a.spoken[c.ID]
		isUpdate := known && last.contact.IFF == c.IFF
		if !a.filter.Allows(c) || (len(a.iffs) > 0 && !slices.Contains(a.iffs, c.IFF)) {
			continue
		}
		if isUpdate && !hasUpdate(last, c, now) {
			continue
		}
		var better bool
		switch {
		case !ok:
			better = true
		case isUpdate != update:
			better = update
		default:
			better = isUpdate && last.at.Before(bestAt)
		}
		if better {
			best, update, bestAt, ok = c, isUpdate, last.at, true
		}
	}
	for id := range a.spoken {
		if !present[id] {
			delete(a.spoken, id)
		}
	}
	return best, update, ok
}

func hasUpdate(last report, c Contact, now time.Time) bool {
	if now.Sub(last.at) < updateInterval {
		return false
	}
	turn := math.Abs(c.Bearing - last.contact.Bearing)
	turn = math.Min(turn, 360-turn) // 350 to 010 is 20 degrees
	return math.Abs(c.Range-last.contact.Range) >= updateRange ||
		turn >= updateBearing ||
		math.Abs(c.Altitude-last.contact.Altitude) >= updateAltitude
}

// Phrase is what is read out for a contact: the values in the table, in the order
// of its columns. For example "MiG-29S, bearing 0 4 7, range 22.4 miles, altitude
// 18520 feet, hostile, red, other side".
func Phrase(c Contact) string {
	parts := []string{
		strings.ReplaceAll(nameText(c), "_", " "),
		"bearing " + strings.Join(strings.Split(bearingText(c), ""), " "),
		"range " + rangeText(c) + " miles",
		"altitude " + altitudeText(c) + " feet",
		c.IFF,
	}
	if c.Coalition != c.IFF { // do not say "neutral, neutral"
		parts = append(parts, strings.ToLower(coalitionText(c)))
	}
	return strings.Join(parts, ", ")
}

// runVoice runs a speech command and includes what it printed in any error.
func runVoice(cmd *exec.Cmd) error {
	out, err := cmd.CombinedOutput()
	if err != nil {
		if len(out) == 0 {
			return err
		}
		return fmt.Errorf("%s (%w)", out, err)
	}
	return nil
}
