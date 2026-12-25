package main

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// iffColumn is where the IFF starts in a line of the table.
const iffColumn = 53

// tableWidth is the longest line of the display, in characters.
const tableWidth = 79

// line is one line of the display. The tail is drawn in the colour for iff.
type line struct {
	text, tail, iff string
	contact         string           // ID of the contact on this line
	selected        bool             // the current row of the menu, or the chosen contact
	click           func(column int) // nil if clicking does nothing
	cells           []line           // if set, drawn side by side instead of the rest
}

// parts returns the pieces of the line, from left to right.
func (l line) parts() []line {
	if l.cells != nil {
		return l.cells
	}
	return []line{l}
}

func (l line) width() int { return utf8.RuneCountInString(l.text) + utf8.RuneCountInString(l.tail) }

// statusText is the status shown in the menu.
func statusText(addr string, rejected int) string {
	return fmt.Sprintf("listening on %s  bad packets: %d", addr, rejected)
}

// buildLines lays out the display below the menu, for both the window and text
// mode. v chooses the contacts. status is empty if the menu shows it.
func buildLines(all []Contact, filter Filter, v view, status, voice string) []line {
	contacts := filter.Apply(all)
	hidden := len(all) - len(contacts)
	var lines []line
	add := func(format string, args ...any) {
		lines = append(lines, line{text: fmt.Sprintf(format, args...)})
	}
	if status != "" {
		add("%s", status)
	}
	if filter != (Filter{}) {
		add("%s  hidden: %d", filter, hidden)
	}
	add("%s", voice)
	if v.columns && len(contacts) > 0 {
		return append(lines, columnLines(contacts, filter.Shown(), v)...)
	}
	add("%-24s %5s %9s %10s  %-9s %s", "TYPE", "BRG", "RNG (nm)", "ALT (ft)", "IFF", "COALITION")
	for _, c := range v.visible(contacts) {
		kind := strings.ToUpper(c.IFF)
		if c.Marked {
			kind += "*"
		}
		lines = append(lines, line{
			contact: c.ID,
			text:    fmt.Sprintf("%-24s %5s %9s %10s  ", nameText(c), bearingText(c), rangeText(c), altitudeText(c)),
			tail:    fmt.Sprintf("%-9s %s", kind, coalitionText(c)),
			iff:     c.IFF,
		})
	}
	if text := moreText(len(contacts), v); text != "" {
		add("%s", text)
	}
	if len(contacts) == 0 && hidden > 0 {
		add("All contacts are hidden by your settings.")
	} else if len(contacts) == 0 {
		add("No contacts. Waiting for data from DCS...")
	}
	return lines
}

// moreText tells how many contacts of a list are out of view.
func moreText(count int, v view) string {
	first := v.start(count)
	below := max(count-first-v.rows, 0)
	if first > 0 {
		return fmt.Sprintf("... %d above, %d below", first, below)
	} else if below > 0 {
		return fmt.Sprintf("... and %d more", below)
	}
	return ""
}

// columnLines shows each kind in its own column, side by side.
func columnLines(contacts []Contact, kinds []string, v view) []line {
	typeWidth := min(columnType+(v.width+columnGap)/len(kinds)-columnWidth-columnGap, columnTypeMax)
	width := typeWidth + columnWidth - columnType + columnGap
	pad := func(text string) string { return fmt.Sprintf("%-*s", width, text) }
	lines := make([]line, v.rows+3) // title, header, contacts, contacts out of view
	used := 0
	for _, kind := range kinds {
		list := ofKind(contacts, kind)
		column := []line{
			{tail: pad(fmt.Sprintf("%s (%d)", strings.ToUpper(kind), len(list))), iff: kind},
			{text: pad(fmt.Sprintf(" %-*s %3s %5s %5s %s", typeWidth, "TYPE", "BRG", "RNG", "ALT", "SIDE"))},
		}
		for _, c := range v.visible(list) {
			mark := " "
			if c.Marked {
				mark = "*"
			}
			name := []rune(nameText(c))
			text := fmt.Sprintf("%s%-*s %3s %5s %5s ", mark, typeWidth, string(name[:min(len(name), typeWidth)]),
				bearingText(c), rangeText(c), altitudeText(c))
			column = append(column, line{
				contact: c.ID,
				text:    text,
				tail:    fmt.Sprintf("%-*s", width-utf8.RuneCountInString(text), coalitionText(c)),
				iff:     c.IFF,
			})
		}
		if more := moreText(len(list), v); more != "" {
			column = append(column, line{text: pad(more)})
		}
		used = max(used, len(column))
		for i := range lines {
			cell := line{text: pad("")}
			if i < len(column) {
				cell = column[i]
			}
			lines[i].cells = append(lines[i].cells, cell)
		}
	}
	return lines[:used]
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

// coalitionText names the coalition, such as "RED". The IFF column tells whether
// that is the player's own side.
func coalitionText(c Contact) string { return strings.ToUpper(c.Coalition) }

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
		for _, l := range l.parts() {
			if l.selected {
				b.WriteString("\x1b[7m" + l.text + "\x1b[0m")
			} else {
				b.WriteString(l.text)
			}
			if l.tail != "" {
				b.WriteString(ansiColour[l.iff] + l.tail + "\x1b[0m")
			}
		}
		b.WriteString("\x1b[K\r\n") // clear the rest of the old line
	}
	b.WriteString("\x1b[J")
	return b.String()
}
