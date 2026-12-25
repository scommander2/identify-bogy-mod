package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

const good = `{"v":1,"id":"7","type":"MiG-29S","bearing":47.3,"range":22.4,"altitude":18500,"iff":"hostile"}`

func TestParseContact(t *testing.T) {
	c, err := ParseContact([]byte(good))
	want := Contact{"7", "MiG-29S", 47.3, 22.4, 18500, "hostile", "unknown", false}
	if err != nil || c != want {
		t.Fatalf("got %+v, %v", c, err)
	}
	withSide := strings.Replace(good, `"iff"`, `"coalition":"red","iff"`, 1)
	if c, err := ParseContact([]byte(withSide)); err != nil || c.Coalition != "red" {
		t.Fatalf("coalition: got %+v, %v", c, err)
	}
	bad := map[string][2]string{
		"version":         {`"v":1`, `"v":2`},
		"no id":           {`"id":"7",`, ``},
		"no type":         {`"MiG-29S"`, `""`},
		"escape in type":  {`MiG-29S`, `\u001b[2J`},
		"no bearing":      {`"bearing":47.3,`, ``},
		"no altitude":     {`"altitude":18500,`, ``},
		"bearing 360":     {`47.3`, `360`},
		"negative range":  {`22.4`, `-1`},
		"coalition":       {`"iff"`, `"coalition":"green","iff"`},
		"iff":             {`hostile`, `foe`},
		"truncated":       {`"hostile"}`, `"hos`},
		"bearing as text": {`47.3`, `"47"`},
	}
	for name, r := range bad {
		in := strings.Replace(good, r[0], r[1], 1)
		if in == good {
			t.Fatalf("%s: replacement did nothing", name)
		}
		if _, err := ParseContact([]byte(in)); err == nil {
			t.Errorf("%s: accepted %s", name, in)
		}
	}
}

func TestStoreSortsUpdatesAndExpires(t *testing.T) {
	s, t0 := NewStore(5*time.Second), time.Now()
	s.Update(Contact{ID: "far", Range: 50}, t0)
	s.Update(Contact{ID: "near", Range: 90}, t0)
	s.Update(Contact{ID: "near", Range: 10}, t0.Add(3*time.Second))
	got, _ := s.Snapshot(t0.Add(4 * time.Second))
	if len(got) != 2 || got[0].ID != "near" || got[1].ID != "far" {
		t.Fatalf("order: %+v", got)
	}
	got, _ = s.Snapshot(t0.Add(5 * time.Second))
	if len(got) != 1 || got[0].ID != "near" {
		t.Fatalf("expiry: %+v", got)
	}
}

func TestRender(t *testing.T) {
	cs := []Contact{{Type: "Su-27", Bearing: 359.7, IFF: "hostile", Coalition: "red"}, {Type: "HIDDEN", IFF: "unknown"}}
	out := renderText(buildLines(cs, Filter{}, view{rows: 1}, statusText("addr", 3), "voice on"))
	for _, want := range []string{"Su-27", " 000 ", "HOSTILE   RED\x1b", "voice on", "and 1 more", "bad packets: 3"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	if out := renderText(buildLines(cs, Filter{}, view{rows: 1}, "", "")); strings.Contains(out, "bad packets") {
		t.Error("status shown outside the menu")
	}
	if strings.Contains(out, "HIDDEN") {
		t.Error("row limit ignored")
	}
}

func TestReceiveSurvivesBadPacket(t *testing.T) {
	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s := NewStore(time.Minute)
	go receive(conn, s)
	out, err := net.Dial("udp4", conn.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	out.Write([]byte("junk"))
	out.Write([]byte(good))
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if cs, bad := s.Snapshot(time.Now()); len(cs) == 1 && bad == 1 {
			return
		}
	}
	t.Fatal("contact not received after bad packet")
}

func TestListenAddress(t *testing.T) {
	if got, err := listenAddress("0.0.0.0", 14000); err != nil || got != "0.0.0.0:14000" {
		t.Errorf("got %q, %v", got, err)
	}
	for _, port := range []int{-1, 0, 65536} {
		if _, err := listenAddress("127.0.0.1", port); err == nil {
			t.Errorf("accepted port %d", port)
		}
	}
	for _, ip := range []string{"", "0.0.0.0:13303", "somehost", "::1"} {
		if _, err := listenAddress(ip, 13303); err == nil {
			t.Errorf("accepted address %q", ip)
		}
	}
}
