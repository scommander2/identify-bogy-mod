package main

import (
	"fmt"
	"math"
	"strings"
)

// tableWidth is the longest line of the table, in characters.
const tableWidth = 79

// line is one line of the display. The tail is drawn in the colour for iff.
type line struct {
	text, tail, iff string
}

// buildLines lays out the display used by both the window and text mode.
func buildLines(all []Contact, filter RangeFilter, rejected, maxRows int, addr, voice string) []line {
	contacts := filter.Apply(all)
	hidden := len(all) - len(contacts)
	var lines []line
	add := func(format string, args ...any) {
		lines = append(lines, line{text: fmt.Sprintf(format, args...)})
	}
	add("id_bogy  listening on %s  contacts: %d  bad packets: %d", addr, len(contacts), rejected)
	if filter.set {
		add("%s  hidden: %d", filter, hidden)
	}
	add("%s", voice)
	add("%-24s %5s %9s %10s  %-9s %s", "TYPE", "BRG", "RNG (nm)", "ALT (ft)", "IFF", "COALITION")
	for i, c := range contacts {
		if i == maxRows {
			add("... and %d more", len(contacts)-maxRows)
			break
		}
		lines = append(lines, line{
			text: fmt.Sprintf("%-24s %5s %9s %10s  ", nameText(c), bearingText(c), rangeText(c), altitudeText(c)),
			tail: fmt.Sprintf("%-9s %s", strings.ToUpper(c.IFF), coalitionText(c)),
			iff:  c.IFF,
		})
	}
	if len(contacts) == 0 && hidden > 0 {
		add("No contacts in the chosen range.")
	} else if len(contacts) == 0 {
		add("No contacts. Waiting for data from DCS...")
	}
	return lines
}

// The functions below give the values as shown. Speech uses them too, so that it
// matches the display.

func nameText(c Contact) string {
	name := []rune(c.Type)
	return string(name[:min(len(name), 24)])
}

func bearingText(c Contact) string {
	// 359.7 must display as 000, not 360.
	return fmt.Sprintf("%03d", int(math.Round(c.Bearing))%360)
}

func rangeText(c Contact) string { return fmt.Sprintf("%.1f", c.Range) }

func altitudeText(c Contact) string { return fmt.Sprintf("%d", int(math.Round(c.Altitude))) }

// coalitionText names the coalition and whose side it is on, such as "RED, other side".
func coalitionText(c Contact) string {
	text := strings.ToUpper(c.Coalition)
	switch c.IFF {
	case "friendly":
		text += ", my side"
	case "hostile":
		text += ", other side"
	}
	return text
}

var ansiColour = map[string]string{
	"hostile":  "\x1b[31m",
	"friendly": "\x1b[32m",
	"neutral":  "\x1b[37m",
	"unknown":  "\x1b[33m",
}

// renderText draws one full frame in a terminal, over the previous one.
func renderText(lines []line) string {
	var b strings.Builder
	b.WriteString("\x1b[H")
	for _, l := range lines {
		b.WriteString(l.text)
		if l.tail != "" {
			b.WriteString(ansiColour[l.iff] + l.tail + "\x1b[0m")
		}
		b.WriteString("\x1b[K\r\n") // clear the rest of the old line
	}
	b.WriteString("\x1b[J")
	return b.String()
}
