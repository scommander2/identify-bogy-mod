package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"id_bogy/internal/iff"
)

// spec is one contact to make. An empty name or kind means random.
type spec struct{ name, kind string }

// pickSide returns the tester's own side, "red" or "blue", and the other one.
func pickSide(text string) (own, other string, err error) {
	switch side := strings.ToLower(text); side {
	case "random":
		return pickSide([]string{"red", "blue"}[rand.IntN(2)])
	case "red":
		return "red", "blue", nil
	case "blue":
		return "blue", "red", nil
	}
	return "", "", fmt.Errorf("invalid -side %q: use red, blue or random", text)
}

// randomSpecs gives count contacts of the given kinds. Each kind appears at
// least once if there are enough contacts.
func randomSpecs(count int, kinds []string) []spec {
	order := rand.Perm(len(kinds))
	specs := make([]spec, count)
	for i := range specs {
		specs[i].kind = kinds[rand.IntN(len(kinds))]
		if i < len(kinds) {
			specs[i].kind = kinds[order[i]]
		}
	}
	return specs
}

// parseMix reads groups such as "MiG-29S:3:hostile,F-16C_50:2:blue". Parts that
// are empty, missing or "random" are random: the number is then 1 to 4, and the
// coalition one of kinds. red and blue become friendly or hostile, seen from own.
func parseMix(text, own string, kinds []string) ([]spec, error) {
	var specs []spec
	for _, group := range strings.Split(text, ",") {
		bad := func(why string) error {
			return fmt.Errorf("invalid -mix group %q: %s; use type:number:coalition, such as MiG-29S:3:hostile", group, why)
		}
		if strings.TrimSpace(group) == "" {
			return nil, bad("it is empty")
		}
		parts := strings.Split(group, ":")
		if len(parts) > 3 {
			return nil, bad("too many parts")
		}
		var part [3]string
		for i, p := range parts {
			if p = strings.TrimSpace(p); !strings.EqualFold(p, "random") {
				part[i] = p
			}
		}

		name := part[0]
		if strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
			return nil, bad("unprintable character in the type")
		}
		for _, t := range aircraftTypes { // allow mig-29s
			if strings.EqualFold(name, t.name) {
				name = t.name
			}
		}

		count := 1 + rand.IntN(4)
		if part[1] != "" {
			var err error
			if count, err = strconv.Atoi(part[1]); err != nil || count < 1 || count > maxCount {
				return nil, bad(fmt.Sprintf("the number must be 1 to %d", maxCount))
			}
		}

		kind := strings.ToLower(part[2])
		switch {
		case kind == "red" || kind == "blue":
			if kind == own {
				kind = "friendly"
			} else {
				kind = "hostile"
			}
		case kind != "" && !slices.Contains(iff.Kinds, kind):
			return nil, bad("the coalition must be hostile, unknown, neutral, friendly, red or blue")
		}

		for range count {
			s := spec{name, kind}
			if kind == "" {
				s.kind = kinds[rand.IntN(len(kinds))]
			}
			specs = append(specs, s)
		}
		if len(specs) > maxCount {
			return nil, fmt.Errorf("-mix has more than %d contacts", maxCount)
		}
	}
	return specs, nil
}
