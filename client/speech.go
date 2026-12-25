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

	"id_bogy/internal/iff"
)

// When to read a contact out again: every so often, or one of the two special
// values. realtime repeats the contacts in turn without a pause, and onChange
// waits for a noticeable change.
const (
	defaultUpdate = 30 * time.Second
	maxUpdate     = time.Hour
	realtime      = time.Duration(0)
	onChange      = time.Duration(-1)
)

// A noticeable change. Aircraft always move a little, so reading out every
// change would be the same as realtime.
const (
	changedRange    = 5.0    // nautical miles
	changedBearing  = 20.0   // degrees
	changedAltitude = 3000.0 // feet
)

// ParseUpdate reads "realtime", "change", or an interval such as "30s", "2m" or "30".
func ParseUpdate(text string) (time.Duration, error) {
	switch strings.ToLower(text) {
	case "":
		return defaultUpdate, nil
	case "realtime":
		return realtime, nil
	case "change":
		return onChange, nil
	}
	every, err := time.ParseDuration(text)
	if err != nil {
		every, err = time.ParseDuration(text + "s")
	}
	if err != nil || every < time.Second || every > maxUpdate || every%time.Second != 0 {
		return 0, fmt.Errorf("invalid -speak-update %q: use realtime, change, or whole seconds from 1s to 3600s", text)
	}
	return every, nil
}

type sayFunc func(ctx context.Context, text string) error

// Announcer reads contacts aloud, one at a time: first when they appear or
// their IFF changes, then again when they have an update.
type Announcer struct {
	mu     sync.Mutex
	say    sayFunc // nil while speech is off
	filter Filter
	every  time.Duration     // between reports of the same contact, realtime or onChange
	iffs   []string          // kinds of contact to read out; empty means all
	view   view              // what the display has room for
	spoken map[string]report // by contact ID
	stop   func()            // cuts off what is being read out; nil if nothing is
	err    error
}

// report is what was last read out for a contact.
type report struct {
	contact Contact
	at      time.Time
}

func NewAnnouncer(say sayFunc, filter Filter, iffs []string) *Announcer {
	return &Announcer{say: say, filter: filter, iffs: iffs, every: defaultUpdate, spoken: map[string]report{}}
}

// SetVoice changes the voice, or turns speech off if say is nil. Turning it on
// again reads out every contact as new.
func (a *Announcer) SetVoice(say sayFunc) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.say, a.err = say, nil
	if say == nil {
		a.spoken = map[string]report{}
		if a.stop != nil {
			a.stop()
		}
	}
}

func (a *Announcer) SetFilter(filter Filter) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.filter = filter
}

// SetUpdate sets how often updates of a contact are read out: an interval, realtime or onChange.
func (a *Announcer) SetUpdate(every time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.every = every
}

// SetView sets which contacts are on the display. The rest are not read out.
func (a *Announcer) SetView(v view) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.view = v
}

func (a *Announcer) SetKinds(iffs []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.iffs = iffs
}

// Run announces contacts from the store until the program ends.
func (a *Announcer) Run(store *Store) {
	for {
		if !a.sayNext(store) {
			time.Sleep(250 * time.Millisecond)
		}
	}
}

// sayNext reads out one contact. It returns false if there is nothing to say.
func (a *Announcer) sayNext(store *Store) bool {
	contacts, _ := store.Snapshot(time.Now())
	a.mu.Lock()
	say := a.say
	if say == nil {
		a.mu.Unlock()
		return false
	}
	c, update, ok := a.next(contacts, time.Now())
	if !ok {
		a.mu.Unlock()
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a.stop = cancel
	a.mu.Unlock()

	text := Phrase(c)
	if update {
		text = "Update, " + text
	}
	err := say(ctx, text)

	a.mu.Lock()
	a.stop = nil
	if ctx.Err() == context.Canceled { // speech was turned off
		a.mu.Unlock()
		return true
	}
	a.err = err
	if err == nil {
		a.spoken[c.ID] = report{c, time.Now()}
	}
	a.mu.Unlock()
	if err != nil {
		time.Sleep(5 * time.Second) // then try again
	}
	return true
}

// Status is shown in the header of the contact table.
func (a *Announcer) Status() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.say == nil {
		return ""
	}
	if a.err != nil {
		text := []rune("voice failed: " + strings.Join(strings.Fields(a.err.Error()), " "))
		return string(text[:min(len(text), 79)]) // keep to one line of the console
	}
	if len(a.iffs) > 0 && len(a.iffs) < len(iff.Kinds) {
		return "voice on: " + strings.Join(a.iffs, ", ")
	}
	return "voice on"
}

// next picks the contact to read out now, and tells whether it is an update.
// New contacts come before updates. New contacts are read in the order given,
// which is that of the table; updates start with the one that has waited longest.
// Contacts that are not on the display are skipped. It also forgets lost contacts,
// but not those that only left the display: a contact flying along the range limit
// would otherwise count as new again and again.
func (a *Announcer) next(contacts []Contact, now time.Time) (best Contact, update, ok bool) {
	present := map[string]bool{}
	var bestAt time.Time
	for _, c := range contacts {
		present[c.ID] = true
	}
	for _, c := range a.view.visible(a.filter.Apply(contacts)) {
		last, known := a.spoken[c.ID]
		isUpdate := known && last.contact.IFF == c.IFF
		if len(a.iffs) > 0 && !slices.Contains(a.iffs, c.IFF) {
			continue
		}
		if isUpdate && !hasUpdate(last, c, now, a.every) {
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

// hasUpdate tells whether to read a contact out again.
func hasUpdate(last report, c Contact, now time.Time, every time.Duration) bool {
	if every != onChange {
		return now.Sub(last.at) >= every
	}
	old := last.contact
	turn := math.Abs(c.Bearing - old.Bearing)
	turn = math.Min(turn, 360-turn) // 350 to 010 is 20 degrees
	return c.Type != old.Type || c.Coalition != old.Coalition ||
		math.Abs(c.Range-old.Range) >= changedRange ||
		turn >= changedBearing ||
		math.Abs(c.Altitude-old.Altitude) >= changedAltitude
}

// Phrase is what is read out for a contact: the values in the table, in the order
// of its columns. For example "MiG-29S, bearing 0 4 7, range 22.4 miles, altitude
// 18520 feet, hostile, red".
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
