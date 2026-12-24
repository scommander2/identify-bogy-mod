package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"id_bogy/internal/iff"
)

func TestNewAircraft(t *testing.T) {
	for _, kinds := range [][]string{iff.Kinds, {"hostile"}, {"neutral", "friendly"}} {
		for _, count := range []int{1, 4, 50} {
			list := newAircraft(randomSpecs(count, kinds), "blue", "red")
			seen, ids, sides := map[string]bool{}, map[string]bool{}, map[string]string{}
			for _, a := range list {
				seen[a.iff], ids[a.id] = true, true
				if s, ok := sides[a.iff]; ok && s != a.coalition {
					t.Errorf("%s contacts on two sides", a.iff)
				}
				sides[a.iff] = a.coalition
			}
			if len(list) != count || len(ids) != count {
				t.Errorf("count %d: %d contacts, %d ids", count, len(list), len(ids))
			}
			for _, kind := range kinds {
				if count >= len(kinds) && !seen[kind] {
					t.Errorf("count %d of %v: no %s", count, kinds, kind)
				}
				delete(seen, kind)
			}
			if len(seen) > 0 {
				t.Errorf("unwanted kinds %v", seen)
			}
			if sides["hostile"] != "" && sides["hostile"] == sides["friendly"] {
				t.Error("hostile and friendly on the same side")
			}
		}
	}
}

func TestMessagesStayValid(t *testing.T) {
	list := newAircraft(randomSpecs(100, iff.Kinds), "red", "blue")
	for step := 0; step < 7200; step++ { // an hour of flight
		for i := range list {
			a := &list[i]
			if step%20 == 0 {
				var m struct{ Bearing, Range, Altitude float64 }
				if err := json.Unmarshal(a.message(), &m); err != nil {
					t.Fatal(err)
				}
				if m.Bearing < 0 || m.Bearing >= 360 || m.Range > maxRange+1 || m.Altitude < 0 {
					t.Fatalf("bad values: %+v", m)
				}
			}
			a.move(0.5)
		}
	}
	north := aircraft{x: -0.001, y: 50}
	var m struct{ Bearing float64 }
	json.Unmarshal(north.message(), &m)
	if m.Bearing != 0 {
		t.Errorf("just west of north: %v", m.Bearing)
	}
	east := aircraft{x: 10, y: 0}
	json.Unmarshal(east.message(), &m)
	if math.Abs(m.Bearing-90) > 0.01 {
		t.Errorf("east: %v", m.Bearing)
	}
}

func TestSide(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		own, other, err := pickSide("random")
		if err != nil || own == other {
			t.Fatal(own, other, err)
		}
		seen[own] = true
	}
	if len(seen) != 2 {
		t.Errorf("random side is always %v", seen)
	}
	own, other, err := pickSide("Red")
	if err != nil || own != "red" || other != "blue" {
		t.Fatal(own, other, err)
	}
	for _, a := range newAircraft(randomSpecs(50, iff.Kinds), own, other) {
		want := map[string]string{"friendly": "red", "hostile": "blue", "neutral": "neutral", "unknown": "unknown"}[a.iff]
		if a.coalition != want {
			t.Errorf("%s is %s, want %s", a.iff, a.coalition, want)
		}
	}
	if _, _, err := pickSide("green"); err == nil {
		t.Error("accepted green")
	}
}

func TestMix(t *testing.T) {
	specs, err := parseMix("mig-29s:3:hostile, F-16C_50:2:Blue,Su-57:1:red,random:1:neutral", "blue", iff.Kinds)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for i, a := range newAircraft(specs, "blue", "red") {
		if specs[i].name == "" {
			a.name = "any"
		}
		got[strings.Join([]string{a.name, a.iff, a.coalition}, " ")]++
	}
	want := map[string]int{"MiG-29S hostile red": 3, "F-16C_50 friendly blue": 2, "Su-57 hostile red": 1, "any neutral neutral": 1}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}

	counts, kinds := map[int]bool{}, map[string]bool{}
	for range 300 {
		specs, err := parseMix("A-50", "red", []string{"neutral", "unknown"})
		if err != nil {
			t.Fatal(err)
		}
		counts[len(specs)] = true
		for _, s := range specs {
			kinds[s.kind] = true
			if s.name != "A-50" {
				t.Fatalf("type %q", s.name)
			}
		}
	}
	if fmt.Sprint(counts) != "map[1:true 2:true 3:true 4:true]" || fmt.Sprint(kinds) != "map[neutral:true unknown:true]" {
		t.Errorf("random parts: %v %v", counts, kinds)
	}

	for _, text := range []string{" ", "Su-27,", "Su-27:0", "Su-27:x", "Su-27:501", "Su-27:1:foe", "Su-27:1:red:2", "Su\x1b:1:red", "Su-27:300,A-50:300"} {
		if _, err := parseMix(text, "red", iff.Kinds); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}
