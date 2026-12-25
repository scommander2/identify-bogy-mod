package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/mobile/event/key"
)

func newTestMenu(t *testing.T, newVoice voiceMaker) *Menu {
	t.Helper()
	l := &Listener{ip: "127.0.0.1", store: NewStore(time.Minute)}
	if err := l.SetPort(freePort(t)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	return NewMenu(l, NewAnnouncer(nil, Filter{}, nil), newVoice, Filter{}, false, "", nil, defaultUpdate)
}

func freePort(t *testing.T) int {
	t.Helper()
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).Port
}

func press(m *Menu, keys ...any) {
	for _, k := range keys {
		switch k := k.(type) {
		case rune:
			m.Key(k)
		case string:
			for _, r := range k {
				m.Key(r)
			}
		}
	}
}

func menuText(m *Menu) string { return renderText(m.Lines("listening")) }

func TestMenuOpensAndCloses(t *testing.T) {
	m := newTestMenu(t, nil)
	press(m, keyRight, "5", keyEnter) // ignored while closed
	if m.open || m.edit != "" || len(m.Lines("listening")) != 1 {
		t.Fatal("closed menu reacted")
	}
	press(m, "M")
	if !m.open || !strings.Contains(menuText(m), "UDP port") || !strings.Contains(menuText(m), "Status: listening") {
		t.Fatal("did not open")
	}
	press(m, keyEscape)
	if m.open {
		t.Fatal("did not close")
	}
}

func TestMenuRange(t *testing.T) {
	m := newTestMenu(t, nil)
	press(m, "m", keyDown)
	for _, want := range []string{"showing 0 to 40 nm", "hiding 0 to 40 nm", "showing 10 to 40 nm", "hiding 10 to 40 nm", "all ranges", "showing 0 to 40 nm", "hiding 0 to 40 nm", "showing 10 to 40 nm"} {
		press(m, keyRight)
		if got := m.Filter().String(); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	press(m, keyDown, "22.5", keyEnter, keyDown, keyRight)
	if got := m.Filter().String(); got != "showing 22.5 to 45 nm" {
		t.Fatalf("got %q", got)
	}
	if m.announcer.filter != m.Filter() {
		t.Error("speech uses another filter")
	}
	press(m, "20", keyUp) // moving away applies it, but it is below From
	if got := m.Filter().String(); got != "showing 22.5 to 45 nm" || !strings.Contains(menuText(m), "must be less") {
		t.Errorf("got %q, message %q", got, m.message)
	}
	m.row = rowTo
	press(m, "20", keyEnter, keyRight) // the arrows still work after a refusal
	if m.to != 50 {
		t.Errorf("limit %g after a refused number", m.to)
	}
	m.row = rowFrom
	press(m, "7", keyEscape)
	if !m.open || m.from != 22.5 {
		t.Error("Escape did not only cancel typing")
	}
	press(m, "1.2.3", keyEnter)
	if m.from != 22.5 || m.message == "" {
		t.Error("accepted 1.2.3")
	}
}

func TestMenuStartsFromOptions(t *testing.T) {
	for _, text := range []string{"", "40", "5", "3-8", "out:40", "out:10-40"} {
		f, err := ParseRangeFilter(text)
		if err != nil {
			t.Fatal(err)
		}
		m := NewMenu(nil, NewAnnouncer(nil, f, nil), nil, f, false, "", nil, defaultUpdate)
		if m.Filter() != f {
			t.Errorf("%q became %v", text, m.Filter())
		}
		m.row = rowShow
		for range showModes {
			m.change(1)
			if f := m.Filter(); f.set && f.min >= f.max {
				t.Errorf("%q: invalid filter %v", text, f)
			}
		}
	}
}

func TestMenuPort(t *testing.T) {
	m := newTestMenu(t, nil)
	old := m.listener.port
	taken, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	for _, bad := range []int{0, 65536, taken.LocalAddr().(*net.UDPAddr).Port} {
		m.open, m.row = true, rowPort
		press(m, fmt.Sprint(bad), keyEnter)
		if m.listener.port != old || m.message == "" {
			t.Fatalf("port %d: now %d, message %q", bad, m.listener.port, m.message)
		}
	}
	received := func(port int) bool {
		m.listener.store.Update(Contact{}, time.Time{}) // expires at once
		out, err := net.Dial("udp4", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			t.Fatal(err)
		}
		defer out.Close()
		_, before := m.listener.store.Snapshot(time.Now())
		out.Write([]byte("junk"))
		for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if _, n := m.listener.store.Snapshot(time.Now()); n > before {
				return true
			}
		}
		return false
	}
	if !received(old) {
		t.Fatal("old port lost after a refused change")
	}
	port := freePort(t)
	press(m, fmt.Sprint(port), keyEnter)
	if m.listener.port != port || !received(port) {
		t.Fatalf("not receiving on the new port, message %q", m.message)
	}
	if received(old) {
		t.Error("still receiving on the old port")
	}
}

func TestMenuSpeech(t *testing.T) {
	var asked []string
	broken := false
	m := newTestMenu(t, func(gender string) (sayFunc, error) {
		if broken {
			return nil, errors.New("no speech program")
		}
		asked = append(asked, gender)
		return func(context.Context, string) error { return nil }, nil
	})
	press(m, "m", keyDown, keyDown)
	broken = true
	press(m, keyRight)
	if m.speak || m.announcer.say != nil || !strings.Contains(menuText(m), "no speech program") {
		t.Fatal("failure not reported")
	}
	broken = false
	press(m, keyRight, keyDown, keyRight, keyRight, keyRight, keyLeft)
	if !m.speak || !slices.Equal(asked, []string{"", "male", "female", "", "female"}) {
		t.Fatalf("voices %q", asked)
	}
	press(m, keyDown, keyDown, keyDown, keyDown, keyRight, keyDown, keyEnter, keyDown, ' ') // unknown, neutral, friendly off
	if !slices.Equal(m.announcer.iffs, []string{"hostile"}) || m.announcer.Status() != "voice on: hostile" {
		t.Fatalf("kinds %q, %q", m.announcer.iffs, m.announcer.Status())
	}
	m.row = rowKinds
	press(m, keyRight)
	if !slices.Equal(m.announcer.iffs, []string{"hostile"}) || m.message == "" {
		t.Fatal("last kind turned off")
	}
	m.row = rowSpeech
	press(m, keyRight)
	if m.announcer.say != nil || m.announcer.Status() != "" {
		t.Fatal("speech still on")
	}
}

func TestTurningSpeechOffStopsTheVoice(t *testing.T) {
	s := NewStore(time.Minute)
	s.Update(Contact{ID: "1", Type: "Su-27", IFF: "hostile"}, time.Now())
	started, stopped := make(chan bool, 5), make(chan bool, 5)
	say := func(ctx context.Context, _ string) error {
		started <- true
		<-ctx.Done()
		stopped <- true
		return ctx.Err()
	}
	a := NewAnnouncer(say, Filter{}, nil)
	go a.Run(s)
	for range 2 { // the second time shows that it is read again as new
		for _, step := range []chan bool{started, stopped} {
			select {
			case <-step:
			case <-time.After(3 * time.Second):
				t.Fatal("timed out")
			}
			if step == started {
				a.SetVoice(nil)
			}
		}
		if a.Status() != "" {
			t.Errorf("status %q", a.Status())
		}
		a.SetVoice(say)
	}
}

func TestMenuClicks(t *testing.T) {
	m := newTestMenu(t, func(string) (sayFunc, error) { return func(context.Context, string) error { return nil }, nil })
	var p painter
	img := image.NewRGBA(image.Rect(0, 0, 900, 640))
	click := func(find string, column int) {
		t.Helper()
		if err := p.paint(img, 0, func(int, int) []line { return m.Lines("listening") }); err != nil {
			t.Fatal(err)
		}
		for i, l := range p.shown {
			if strings.Contains(l.text, find) {
				p.click(p.margin+column*p.advance+2, p.top(i)+p.lineHeight/2)
				return
			}
		}
		t.Fatalf("no line %q", find)
	}
	left, right := menuArrow, menuArrow+menuValueWidth+3
	click("Menu", 2)
	if !m.open {
		t.Fatal("click did not open the menu")
	}
	if text := m.Lines("listening")[1].text; text[left] != '<' || text[right] != '>' {
		t.Fatalf("arrows are elsewhere in %q", text)
	}
	click("Show", right)
	click("Show", left+4)
	click("Show", left)
	if m.show != "within" {
		t.Errorf("show %q", m.show)
	}
	click("Limit", left+2)
	press(m, "60")
	click("Read aloud", right)
	if m.to != 60 || !m.speak {
		t.Errorf("limit %g, speech %v", m.to, m.speak)
	}
	click("Close", 1)
	p.click(-5, -5)
	p.click(5000, 5000)
	if m.open {
		t.Error("click did not close the menu")
	}
}

func TestMenuFitsTheWidth(t *testing.T) {
	m := newTestMenu(t, nil)
	m.open, m.speak, m.show, m.message = true, true, "outside", strings.Repeat("long message ", 20)
	lines := m.Lines(statusText("255.255.255.255:65535", 12345))
	if len(lines) != 15 {
		t.Errorf("%d lines", len(lines))
	}
	for _, l := range lines {
		if len(l.text) > tableWidth {
			t.Errorf("too long: %q", l.text)
		}
	}
	m.disabled = true
	if len(m.Lines("listening")) != 0 {
		t.Error("shown without a keyboard")
	}
}

func TestKeys(t *testing.T) {
	got := parseKeys([]byte("m\x1b[A\x1bOB\x1b[C\x1b[D\r\x7f\x1b[3~\x1b[1;5A5\x1b[5~\x1b[6;2~\x1b[H\x1bOF\x1b[1~\x1b[4~\x03\x1b"))
	want := []rune{'m', keyUp, keyDown, keyRight, keyLeft, keyEnter, keyBackspace, keyUp, '5', keyPageUp, keyPageDown, keyHome, keyEnd, keyHome, keyEnd, keyQuit, keyEscape}
	if !slices.Equal(got, want) {
		t.Errorf("terminal: got %v, want %v", got, want)
	}
	for want, e := range map[rune]key.Event{
		keyUp:       {Code: key.CodeUpArrow, Rune: -1, Direction: key.DirPress},
		keyPageDown: {Code: key.CodePageDown, Rune: -1, Direction: key.DirPress},
		keyEnd:      {Code: key.CodeEnd, Rune: -1, Direction: key.DirPress},
		keyEnter:    {Code: key.CodeReturnEnter, Rune: '\r', Direction: key.DirPress},
		'm':         {Code: key.CodeM, Rune: 'm', Direction: key.DirNone},
	} {
		if got := windowKey(e); got != want {
			t.Errorf("window: got %d, want %d", got, want)
		}
	}
	for _, e := range []key.Event{
		{Code: key.CodeM, Rune: 'm', Direction: key.DirRelease},
		{Code: key.CodeM, Rune: 'm', Modifiers: key.ModControl},
		{Code: key.CodeF1, Rune: -1, Direction: key.DirPress},
	} {
		if got := windowKey(e); got != 0 {
			t.Errorf("window: %v gave %d", e, got)
		}
	}
}

func TestMenuUpdates(t *testing.T) {
	m := newTestMenu(t, nil)
	m.open, m.speak, m.row = true, true, rowUpdates
	check := func(want time.Duration) {
		t.Helper()
		if m.announcer.every != want {
			t.Errorf("every %v, want %v", m.announcer.every, want)
		}
	}
	for _, want := range []time.Duration{onChange, realtime} {
		press(m, keyRight)
		check(want)
		if strings.Contains(menuText(m), "Every") {
			t.Errorf("interval shown for %v", want)
		}
	}
	press(m, keyRight, keyDown, keyRight)
	check(35 * time.Second)
	press(m, "2.0", keyEnter) // no decimals here
	check(20 * time.Second)
	for _, bad := range []string{"0", "3601"} {
		if press(m, bad, keyEnter); m.message == "" {
			t.Errorf("accepted %s", bad)
		}
	}
	press(m, keyLeft, keyLeft, keyLeft, keyLeft, keyLeft)
	check(time.Second)

	for every, seconds := range map[time.Duration]int{realtime: 30, onChange: 30, 12 * time.Second: 12} {
		m = NewMenu(nil, NewAnnouncer(nil, Filter{}, nil), nil, Filter{}, true, "", nil, every)
		if m.every() != every || m.seconds != seconds {
			t.Errorf("%v: started with %v, %d s", every, m.every(), m.seconds)
		}
	}
}

func TestMenuKinds(t *testing.T) {
	m := newTestMenu(t, func(string) (sayFunc, error) { return func(context.Context, string) error { return nil }, nil })
	m.open = true
	check := func(step string, shown, read []string) {
		t.Helper()
		if got := m.Filter().Shown(); !slices.Equal(got, shown) || m.announcer.filter != m.Filter() {
			t.Errorf("%s: shown %q, want %q; speech uses %v", step, got, shown, m.announcer.filter)
		}
		if !slices.Equal(m.announcer.iffs, read) {
			t.Errorf("%s: read %q, want %q", step, m.announcer.iffs, read)
		}
	}
	for i := range 3 { // speech is off: shown or hidden
		m.row = rowKinds + i
		press(m, keyRight)
	}
	friendly := []string{"friendly"}
	check("hide three", friendly, friendly)
	m.row = rowKinds + 3
	if press(m, keyRight); m.message == "" {
		t.Error("the last kind was hidden")
	}
	check("hide the last", friendly, friendly)
	m.row = rowSpeech
	press(m, keyRight)
	m.row = rowKinds // hostile: hidden, read aloud, shown
	press(m, keyRight)
	check("read hostile", []string{"hostile", "friendly"}, []string{"hostile", "friendly"})
	press(m, keyRight)
	check("show hostile", []string{"hostile", "friendly"}, friendly)
	m.row = rowKinds + 3
	for _, k := range []rune{keyLeft, keyRight} { // hide, or only show
		if press(m, k); m.message == "" {
			t.Error("the last kind read aloud was turned off")
		}
		check("refused", []string{"hostile", "friendly"}, friendly)
	}
	m.row = rowSpeech
	press(m, keyRight)
	m.row = rowKinds + 3
	press(m, keyRight)
	m.row = rowSpeech
	press(m, keyRight) // the only kind to read is hidden now, so read what is shown
	check("speech on again", []string{"hostile"}, []string{"hostile"})
}

func testContacts(n int) (list []Contact) {
	for i := range n {
		list = append(list, Contact{ID: fmt.Sprint("id", i), Type: fmt.Sprintf("T%d", i), Range: float64(i), IFF: "unknown"})
	}
	return list
}

func TestScroll(t *testing.T) {
	m := newTestMenu(t, nil)
	list := testContacts(10)
	const rows = 4
	m.View(list, view{rows: rows})
	// chosen is the contact highlighted on the display, or -1.
	check := func(k rune, first, chosen int, footer string) {
		t.Helper()
		press(m, k)
		got := m.View(list, view{rows: rows})
		lines := m.Choosable(buildLines(list, m.Filter(), got, "", ""))
		out, highlighted := renderText(lines), -1
		for _, l := range lines {
			if l.selected {
				fmt.Sscanf(l.contact, "id%d", &highlighted)
			}
		}
		if got.first != first || highlighted != chosen || strings.Count(out, "UNKNOWN ") != min(rows, len(list)) ||
			!strings.Contains(out, footer) || !strings.Contains(out, fmt.Sprintf("T%d ", first)) {
			t.Errorf("key %d: first %d, chosen %d; want %d, %d and %q in\n%s", k, got.first, highlighted, first, chosen, footer, out)
		}
		// Speech covers the same contacts.
		a := NewAnnouncer(nil, m.Filter(), nil)
		a.SetView(got)
		if c, _, ok := a.next(list, time.Now()); !ok || c.ID != fmt.Sprint("id", first) {
			t.Errorf("key %d: reads %q first, want %d", k, c.ID, first)
		}
	}
	check(keyDown, 0, 0, "... and 6 more")
	check(keyUp, 0, 0, "... and 6 more")
	for i := 1; i < 4; i++ {
		check(keyDown, 0, i, "... and 6 more")
	}
	check(keyDown, 1, 4, "... 1 above, 5 below")
	check(keyPageDown, 5, -1, "... 5 above, 1 below")
	check(keyWheelDown, 6, -1, "... 6 above, 0 below")
	check(keyWheelUp, 3, 4, "... 3 above, 3 below") // in view again
	check(keyUp, 3, 3, "... 3 above, 3 below")
	check(keyUp, 2, 2, "... 2 above, 4 below")
	check(keyPageUp, 0, 2, "... and 6 more")
	check(keyEnd, 6, -1, "... 6 above, 0 below")
	check(keyDown, 6, 6, "... 6 above, 0 below") // starts at the top of the display
	for i := 7; i < 10; i++ {
		check(keyDown, 6, i, "... 6 above, 0 below")
	}
	check(keyDown, 6, 9, "... 6 above, 0 below")
	check(keyHome, 0, -1, "... and 6 more")
	press(m, 'm')
	check(keyDown, 0, -1, "... and 6 more") // the arrows move in the menu
	if m.row != rowShow {
		t.Error("the arrow did not move in the menu")
	}
	check(keyPageDown, 4, -1, "... 4 above, 2 below")
	list = list[:5] // contacts were lost
	check(0, 1, -1, "... 1 above, 0 below")
	list = list[:3]
	check(0, 0, -1, "")
}

func TestMark(t *testing.T) {
	m := newTestMenu(t, nil)
	store, t0 := m.listener.store, time.Now()
	list := testContacts(4)
	list[1].IFF = "friendly"
	for _, c := range list {
		store.Update(c, t0)
	}
	draw := func() []line {
		contacts, _ := store.Snapshot(t0)
		first := m.View(contacts, view{rows: 3})
		return append(m.Lines(""), m.Choosable(buildLines(contacts, m.Filter(), first, "", ""))...)
	}
	check := func(step string, want ...string) {
		t.Helper()
		contacts, _ := store.Snapshot(t0)
		var got []string
		for _, c := range contacts {
			kind := c.IFF
			if c.Marked {
				kind += "*"
			}
			got = append(got, kind)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", step, got, want)
		}
		draw()
	}
	draw()
	press(m, "h")
	if m.message == "" {
		t.Error("nothing chosen, but no message")
	}
	check("nothing chosen", "unknown", "friendly", "unknown", "unknown")
	press(m, keyDown, "H")
	check("hostile", "hostile*", "friendly", "unknown", "unknown")
	if out := renderText(draw()); !strings.Contains(out, "HOSTILE*") || !strings.Contains(out, "[H] hostile") {
		t.Errorf("display:\n%s", out)
	}
	press(m, keyDown, "h")
	check("known to DCS", "hostile*", "friendly", "unknown", "unknown")
	if !strings.Contains(renderText(draw()), "Only unknown contacts") {
		t.Error("no message for a known contact")
	}
	press(m, keyDown, "n")
	check("neutral", "hostile*", "friendly", "neutral*", "unknown")

	// The mark and the choice stay with the aircraft when the order changes.
	list[2].Range = 0.5
	store.Update(list[2], t0)
	check("moved", "hostile*", "neutral*", "friendly", "unknown")
	press(m, "f")
	check("friendly", "hostile*", "friendly*", "friendly", "unknown")

	// Out of view, it cannot be marked by accident.
	press(m, keyEnd, keyWheelDown)
	draw() // shows the last 3 of 4, so row 0 is out of view
	m.chosen = "id0"
	press(m, "u")
	check("out of view", "hostile*", "friendly*", "friendly", "unknown")
	press(m, keyHome)
	draw()
	press(m, "u")
	check("undone", "unknown", "friendly*", "friendly", "unknown")

	// Filters and speech use the mark.
	contacts, _ := store.Snapshot(t0)
	if got := (Filter{}).ShowOnly([]string{"friendly"}).Apply(contacts); len(got) != 2 {
		t.Errorf("filter: %+v", got)
	}
	if c, _, ok := NewAnnouncer(nil, Filter{}, []string{"friendly"}).next(contacts, t0); !ok || c.ID != "id2" || !strings.Contains(Phrase(c), ", friendly") {
		t.Errorf("speech: %+v", c)
	}

	// What DCS sends comes first.
	list[2].IFF = "hostile"
	store.Update(list[2], t0)
	check("identified by DCS", "unknown", "hostile", "friendly", "unknown")

	// A click chooses; a second one on the IFF changes it.
	var p painter
	img := image.NewRGBA(image.Rect(0, 0, 900, 640))
	click := func(find string, column int) {
		t.Helper()
		if err := p.paint(img, 0, func(int, int) []line { return draw() }); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(p.shown, func(l line) bool { return strings.HasPrefix(l.text, find) })
		if i < 0 {
			t.Fatalf("no line %q", find)
		}
		if !strings.HasPrefix(p.shown[i].tail, strings.ToUpper(p.shown[i].iff)) || len(p.shown[i].text) != iffColumn {
			t.Errorf("the IFF is not at column %d", iffColumn)
		}
		p.click(p.margin+column*p.advance+2, p.top(i)+p.lineHeight/2)
	}
	press(m, keyEscape)
	click("T0", iffColumn+2)
	check("first click", "unknown", "hostile", "friendly", "unknown")
	click("T0", iffColumn+2)
	check("second click", "neutral*", "hostile", "friendly", "unknown")
	click("T0", 3)
	check("click elsewhere", "neutral*", "hostile", "friendly", "unknown")

	// The mark ends when the contact is lost.
	t1 := t0.Add(2 * time.Minute)
	store.Snapshot(t1)
	store.Update(list[0], t1)
	if got, _ := store.Snapshot(t1); len(got) != 1 || got[0].IFF != "unknown" {
		t.Errorf("after it was lost: %+v", got)
	}
}
