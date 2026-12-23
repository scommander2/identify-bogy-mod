package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// RangeFilter chooses contacts by range in nautical miles, limits included.
// The zero value allows every contact.
type RangeFilter struct {
	set      bool
	out      bool // hide contacts between the limits instead of showing them
	min, max float64
}

// ParseRangeFilter reads "40", "10-40", "out:40" or "out:10-40". Empty means all.
func ParseRangeFilter(text string) (RangeFilter, error) {
	if text == "" {
		return RangeFilter{}, nil
	}
	f := RangeFilter{set: true}
	limits, out := strings.CutPrefix(text, "out:")
	f.out = out
	low, high, both := strings.Cut(limits, "-")
	if !both {
		low, high = "0", limits
	}
	var err1, err2 error
	f.min, err1 = strconv.ParseFloat(low, 64)
	f.max, err2 = strconv.ParseFloat(high, 64)
	if err1 != nil || err2 != nil || !(f.min >= 0 && f.min < f.max) || math.IsInf(f.max, 0) {
		return RangeFilter{}, fmt.Errorf("invalid -range %q: use nautical miles, such as 40, 10-40, out:40 or out:10-40", text)
	}
	return f, nil
}

func (f RangeFilter) Allows(c Contact) bool {
	inside := c.Range >= f.min && c.Range <= f.max
	return !f.set || inside != f.out
}

// Apply returns the allowed contacts, in the same order.
func (f RangeFilter) Apply(contacts []Contact) []Contact {
	var allowed []Contact
	for _, c := range contacts {
		if f.Allows(c) {
			allowed = append(allowed, c)
		}
	}
	return allowed
}

func (f RangeFilter) String() string {
	switch {
	case !f.set:
		return "all ranges"
	case f.out:
		return fmt.Sprintf("hiding %g to %g nm", f.min, f.max)
	}
	return fmt.Sprintf("showing %g to %g nm", f.min, f.max)
}
