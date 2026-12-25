package main

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"
)

// columnContacts gives 6 hostile, 1 unknown and 3 friendly contacts, by range.
func columnContacts() (list []Contact) {
	for i, kind := range []string{"hostile", "friendly", "hostile", "hostile", "unknown", "friendly", "hostile", "hostile", "friendly", "hostile"} {
		list = append(list, Contact{ID: fmt.Sprint(i), Type: fmt.Sprintf("T%d", i), Range: float64(i), IFF: kind, Coalition: "red"})
	}
	return list
}

func ids(contacts []Contact) (text string) {
	for _, c := range contacts {
		text += c.ID
	}
	return text
}

func TestVisible(t *testing.T) {
	list := columnContacts()
	for _, c := range []struct {
		v    view
		want string
	}{
		{view{}, "0123456789"},
		{view{rows: 3}, "012"},
		{view{first: 2, rows: 3}, "234"},
		{view{first: 99, rows: 3}, "789"},
		{view{rows: 2, columns: true}, "01245"},           // hostile 0 2, friendly 1 5, unknown 4
		{view{first: 1, rows: 2, columns: true}, "23458"}, // the unknown one stays in view
		{view{first: 4, rows: 2, columns: true}, "45789"},
	} {
		if got := ids(c.v.visible(list)); got != c.want {
			t.Errorf("%+v: got %s, want %s", c.v, got, c.want)
		}
	}
}

func TestColumnsNeedWidth(t *testing.T) {
	for _, c := range []struct {
		kinds []string
		need  int
	}{{nil, 170}, {[]string{"hostile", "friendly"}, 84}} {
		f := Filter{}.ShowOnly(c.kinds)
		if columnsWidth(f) != c.need || useColumns(f, c.need-1) || !useColumns(f, c.need) {
			t.Errorf("%q: needs %d, want %d", c.kinds, columnsWidth(f), c.need)
		}
	}
	if useColumns(Filter{}.ShowOnly([]string{"hostile"}), 1000) {
		t.Error("columns for one kind")
	}
}

func TestColumnLines(t *testing.T) {
	list := columnContacts()
	list[4].Marked = true
	list[1].Type, list[1].Altitude, list[1].Range = strings.Repeat("é", 40), 55000, 999.9
	for _, width := range []int{170, 171, 190, 400} {
		lines := buildLines(list, Filter{}, view{rows: 2, columns: true, width: width}, "", "voice on")
		if len(lines) != 6 { // voice, kinds, header, 2 contacts, more
			t.Fatalf("%d lines", len(lines))
		}
		for _, l := range lines[1:] {
			total := 0
			for _, cell := range l.parts() {
				if len(l.cells) != 4 || cell.width() != l.cells[0].width() {
					t.Errorf("width %d: columns are not aligned", width)
				}
				total += cell.width()
			}
			if total-columnGap > width {
				t.Errorf("%d characters in %d", total-columnGap, width)
			}
		}
		text := renderText(lines)
		for _, want := range []string{"HOSTILE (6)", "UNKNOWN (1)", "NEUTRAL (0)", "FRIENDLY (3)", "... and 4 more", "... and 1 more", "*T4 "} {
			if !strings.Contains(text, want) {
				t.Errorf("width %d: missing %q", width, want)
			}
		}
	}
	if lines := buildLines(list, Filter{}.ShowOnly([]string{"hostile", "friendly"}), view{rows: 9, columns: true, width: 84}, "", ""); len(lines[2].cells) != 2 {
		t.Error("hidden kinds have a column")
	}
	if text := renderText(buildLines(nil, Filter{}, view{rows: 9, columns: true, width: 200}, "", "")); !strings.Contains(text, "Waiting for data") {
		t.Error("no message without contacts")
	}
}

func TestColumnsKeysSpeechAndMarks(t *testing.T) {
	m := newTestMenu(t, nil)
	store, now := m.listener.store, time.Now()
	for _, c := range columnContacts() {
		store.Update(c, now)
	}
	size := view{rows: 2, columns: true, width: 170}
	draw := func() []line {
		contacts, _ := store.Snapshot(now)
		v := m.View(contacts, size)
		return append(m.Lines(""), m.Choosable(buildLines(contacts, m.Filter(), v, "", ""))...)
	}
	check := func(step any, chosen, visible string) {
		t.Helper()
		lines := draw()
		highlighted := ""
		for _, l := range lines {
			for _, cell := range l.parts() {
				if cell.selected {
					highlighted += cell.contact
				}
			}
		}
		if highlighted != chosen || ids(m.onDisplay()) != visible {
			t.Errorf("%v: chosen %q, visible %s; want %q, %s", step, highlighted, ids(m.onDisplay()), chosen, visible)
		}
		// Speech covers the same contacts.
		a := NewAnnouncer(nil, Filter{}, nil)
		a.SetView(m.view)
		contacts, _ := store.Snapshot(now)
		read := ""
		for c, _, ok := a.next(contacts, now); ok; c, _, ok = a.next(contacts, now) {
			read += c.ID
			a.spoken[c.ID] = report{c, now}
		}
		if read != visible {
			t.Errorf("%v: reads %s, shows %s", step, read, visible)
		}
	}
	check("start", "", "01245")
	for _, s := range []struct {
		key             rune
		chosen, visible string
	}{
		{keyDown, "0", "01245"},
		{keyDown, "2", "01245"},
		{keyDown, "3", "23458"},  // scrolls
		{keyRight, "4", "23458"}, // unknown has one row
		{keyRight, "5", "23458"}, // neutral is empty
		{keyRight, "5", "23458"},
		{keyDown, "8", "23458"},
		{keyLeft, "4", "23458"},
	} {
		press(m, s.key)
		check(s.key, s.chosen, s.visible)
	}

	press(m, "h") // moves to the hostile column, still in view
	check("mark", "4", "3458")
	press(m, "u")
	check("undo", "4", "34568")

	// The mouse chooses in a column, and marks through the line at the top.
	var p painter
	img := image.NewRGBA(image.Rect(0, 0, 1920, 900))
	click := func(find string, at int) {
		t.Helper()
		if err := p.paint(img, columnsWidth(m.Filter()), func(int, int) []line { return draw() }); err != nil {
			t.Fatal(err)
		}
		for i, l := range p.shown {
			column := 0
			for _, cell := range l.parts() {
				if n := strings.Index(cell.text, find); n >= 0 {
					p.click(p.margin+(column+n+at)*p.advance+2, p.top(i)+p.lineHeight/2)
					return
				}
				column += cell.width()
			}
		}
		t.Fatalf("no %q", find)
	}
	press(m, keyHome, keyEscape)
	click("T1 ", 3)
	check("click", "1", "01245")
	click("T4 ", 0)
	click("[F]", 2)
	contacts, _ := store.Snapshot(now)
	if contacts[4].IFF != "friendly" || !contacts[4].Marked || m.open {
		t.Errorf("click on [F]: %+v", contacts[4])
	}
	click("[M]", 1)
	if !m.open {
		t.Error("click on [M] did not open the menu")
	}
}

func TestWindowUsesColumnsWhenWide(t *testing.T) {
	need := columnsWidth(Filter{})
	for _, c := range []struct {
		width   int
		columns bool
	}{{900, false}, {1500, false}, {1600, true}, {1920, true}, {3840, true}} {
		var p painter
		got := 0
		img := image.NewRGBA(image.Rect(0, 0, c.width, 700))
		if err := p.paint(img, need, func(width, rows int) []line {
			got = width
			return buildLines(columnContacts(), Filter{}, view{rows: rows, columns: useColumns(Filter{}, width), width: width}, "", "")
		}); err != nil {
			t.Fatal(err)
		}
		if useColumns(Filter{}, got) != c.columns {
			t.Errorf("%d pixels: %d characters", c.width, got)
		}
		for y := range 700 {
			for x := c.width - 5; x < c.width; x++ {
				if img.RGBAAt(x, y) != windowBackground {
					t.Fatalf("%d pixels: text reaches the right edge", c.width)
				}
			}
		}
	}
}
