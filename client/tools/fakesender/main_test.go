package main

import (
	"encoding/json"
	"math"
	"testing"

	"id_bogy/internal/iff"
)

func TestNewAircraft(t *testing.T) {
	for _, kinds := range [][]string{iff.Kinds, {"hostile"}, {"neutral", "friendly"}} {
		for _, count := range []int{1, 4, 50} {
			list := newAircraft(count, kinds)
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
	list := newAircraft(100, iff.Kinds)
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
