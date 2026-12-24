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
	return NewMenu(l, NewAnnouncer(nil, RangeFilter{}, nil), newVoice, RangeFilter{}, false, "", nil, defaultUpdate)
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
	a := NewAnnouncer(say, RangeFilter{}, nil)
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
		if err := p.paint(img, func(int) []line { return m.Lines("listening") }); err != nil {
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
	lines := m.Lines(statusText("255.255.255.255:65535", 500, 12345))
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
	got := parseKeys([]byte("m\x1b[A\x1bOB\x1b[C\x1b[D\r\x7f\x1b[3~\x1b[1;5A5\x03\x1b"))
	want := []rune{'m', keyUp, keyDown, keyRight, keyLeft, keyEnter, keyBackspace, keyUp, '5', keyQuit, keyEscape}
	if !slices.Equal(got, want) {
		t.Errorf("terminal: got %v, want %v", got, want)
	}
	for want, e := range map[rune]key.Event{
		keyUp:    {Code: key.CodeUpArrow, Rune: -1, Direction: key.DirPress},
		keyEnter: {Code: key.CodeReturnEnter, Rune: '\r', Direction: key.DirPress},
		'm':      {Code: key.CodeM, Rune: 'm', Direction: key.DirNone},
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
		m = NewMenu(nil, NewAnnouncer(nil, RangeFilter{}, nil), nil, RangeFilter{}, true, "", nil, every)
		if m.every() != every || m.seconds != seconds {
			t.Errorf("%v: started with %v, %d s", every, m.every(), m.seconds)
		}
	}
}
