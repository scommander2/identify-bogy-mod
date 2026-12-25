package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"id_bogy/internal/iff"
)

// Filter chooses the contacts to show, by range in nautical miles, limits
// included, and by kind. The zero value allows every contact.
type Filter struct {
	set      bool
	out      bool // hide contacts between the limits instead of showing them
	min, max float64
	hide     [4]bool // kinds not to show, in the order of iff.Kinds
}

// ParseRangeFilter reads "40", "10-40", "out:40" or "out:10-40". Empty means all.
func ParseRangeFilter(text string) (Filter, error) {
	if text == "" {
		return Filter{}, nil
	}
	f := Filter{set: true}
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
		return Filter{}, fmt.Errorf("invalid -range %q: use nautical miles, such as 40, 10-40, out:40 or out:10-40", text)
	}
	return f, nil
}

// ShowOnly returns the filter with only these kinds shown. Empty means all.
func (f Filter) ShowOnly(kinds []string) Filter {
	for i, kind := range iff.Kinds {
		f.hide[i] = len(kinds) > 0 && !slices.Contains(kinds, kind)
	}
	return f
}

func (f Filter) hides(kind string) bool {
	i := slices.Index(iff.Kinds, kind)
	return i >= 0 && f.hide[i]
}

// Shown lists the kinds that are not hidden.
func (f Filter) Shown() []string {
	return slices.DeleteFunc(slices.Clone(iff.Kinds), f.hides)
}

func (f Filter) Allows(c Contact) bool {
	if f.hides(c.IFF) {
		return false
	}
	inside := c.Range >= f.min && c.Range <= f.max
	return !f.set || inside != f.out
}

// Apply returns the allowed contacts, in the same order.
func (f Filter) Apply(contacts []Contact) []Contact {
	var allowed []Contact
	for _, c := range contacts {
		if f.Allows(c) {
			allowed = append(allowed, c)
		}
	}
	return allowed
}

func (f Filter) String() string {
	text := "all ranges"
	if f.set && f.out {
		text = fmt.Sprintf("hiding %g to %g nm", f.min, f.max)
	} else if f.set {
		text = fmt.Sprintf("showing %g to %g nm", f.min, f.max)
	}
	if shown := f.Shown(); len(shown) < len(iff.Kinds) {
		text += ", only " + strings.Join(shown, ", ")
	}
	return text
}
