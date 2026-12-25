// Command fakesender sends random moving contacts, to try id_bogy without DCS.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"os"
	"strconv"
	"time"

	"id_bogy/internal/iff"
	"id_bogy/internal/version"
)

const (
	interval = 500 * time.Millisecond
	maxRange = 120.0 // nautical miles; aircraft turn back here
	maxCount = 500
)

var aircraftTypes = []struct {
	name           string
	minAlt, maxAlt float64 // feet
	knots          float64
}{
	{"A-10C_2", 2000, 20000, 300},
	{"A-50", 25000, 33000, 400},
	{"AH-64D_BLK_II", 200, 2000, 130},
	{"C-130", 10000, 25000, 300},
	{"F-14B", 10000, 40000, 480},
	{"F-15C", 10000, 45000, 500},
	{"F-16C_50", 5000, 40000, 480},
	{"FA-18C_hornet", 5000, 40000, 460},
	{"Il-76MD", 20000, 33000, 400},
	{"JF-17", 5000, 38000, 460},
	{"M-2000C", 5000, 42000, 480},
	{"Mi-24P", 200, 3000, 150},
	{"Mi-8MT", 200, 3000, 120},
	{"MiG-21Bis", 5000, 40000, 480},
	{"MiG-29S", 5000, 42000, 500},
	{"MiG-31", 20000, 55000, 600},
	{"Su-25T", 1000, 16000, 350},
	{"Su-27", 5000, 45000, 500},
	{"UH-1H", 200, 2000, 100},
	{"Yak-40", 10000, 24000, 270},
}

type aircraft struct {
	id, name, iff, coalition string
	x, y                     float64 // nautical miles east and north of the player
	vx, vy                   float64 // nautical miles per second
	alt                      float64
}

// newAircraft places the contacts at random, seen from a player on side own.
func newAircraft(specs []spec, own, other string) []aircraft {
	coalitions := map[string]string{"friendly": own, "hostile": other, "neutral": "neutral", "unknown": "unknown"}
	firstID := 16777216 + rand.IntN(1000000) // a restart must not reuse the old contacts
	list := make([]aircraft, len(specs))
	for i, s := range specs {
		// A type that is not in the list flies like a random one that is.
		t := aircraftTypes[rand.IntN(len(aircraftTypes))]
		for _, known := range aircraftTypes {
			if known.name == s.name {
				t = known
			}
		}
		if s.name != "" {
			t.name = s.name
		}
		bearing, distance := rand.Float64()*2*math.Pi, 3+rand.Float64()*(maxRange-10)
		heading := rand.Float64() * 2 * math.Pi
		list[i] = aircraft{
			id: strconv.Itoa(firstID + i), name: t.name, iff: s.kind, coalition: coalitions[s.kind],
			x: distance * math.Sin(bearing), y: distance * math.Cos(bearing),
			vx: t.knots / 3600 * math.Sin(heading), vy: t.knots / 3600 * math.Cos(heading),
			alt: t.minAlt + rand.Float64()*(t.maxAlt-t.minAlt),
		}
	}
	return list
}

// move flies straight, and turns towards the player at the maximum range.
func (a *aircraft) move(seconds float64) {
	a.x += a.vx * seconds
	a.y += a.vy * seconds
	if d := math.Hypot(a.x, a.y); d > maxRange && a.x*a.vx+a.y*a.vy > 0 {
		speed := math.Hypot(a.vx, a.vy)
		a.vx, a.vy = -a.x/d*speed, -a.y/d*speed
	}
}

// message is the datagram described in doc/protocol.md.
func (a *aircraft) message() []byte {
	bearing := math.Mod(math.Atan2(a.x, a.y)*180/math.Pi+360, 360)
	data, _ := json.Marshal(map[string]any{
		"v": 1, "id": a.id, "type": a.name, "iff": a.iff, "coalition": a.coalition,
		"bearing":  math.Mod(math.Round(bearing*10)/10, 360), // 359.97 becomes 0, not 360
		"range":    math.Round(math.Hypot(a.x, a.y)*100) / 100,
		"altitude": math.Round(a.alt),
	})
	return data
}

func main() {
	to := flag.String("to", "127.0.0.1:13303", "address and port of id_bogy")
	count := flag.Int("count", 0, "number of contacts, 1 to 500 (default random, 4 to 12)")
	kindText := flag.String("iff", "", "kinds of contact to send, such as hostile,unknown (default all)")
	sideText := flag.String("side", "random", "the tester's own side: red, blue or random; friendly contacts are on it, hostile ones on the other")
	mix := flag.String("mix", "", "exact contacts as type:number:coalition, such as MiG-29S:3:hostile,F-16C_50:2:blue; parts left out are random (default all random)")
	showVersion := flag.Bool("version", false, "show the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("fakesender", version.Version)
		return
	}
	kinds, err := iff.Parse("-iff", *kindText)
	if err == nil && (*count < 0 || *count > maxCount || (*count == 0 && isSet("count"))) {
		err = fmt.Errorf("invalid -count %d: use 1 to %d", *count, maxCount)
	}
	if err == nil && *mix != "" && isSet("count") {
		err = errors.New("use either -count or -mix: -mix has its own numbers")
	}
	if err == nil && flag.NArg() > 0 {
		err = fmt.Errorf("unexpected %q", flag.Arg(0))
	}
	if kinds == nil {
		kinds = iff.Kinds
	}
	var own, other string
	if err == nil {
		own, other, err = pickSide(*sideText)
	}
	var specs []spec
	if err == nil && *mix != "" {
		specs, err = parseMix(*mix, own, kinds)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if specs == nil {
		if *count == 0 {
			*count = 4 + rand.IntN(9)
		}
		specs = randomSpecs(*count, kinds)
	}
	conn, err := net.Dial("udp4", *to)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	list := newAircraft(specs, own, other)
	totals := map[string]int{}
	for _, a := range list {
		totals[a.iff]++
	}
	fmt.Printf("Sending %d contacts to %s, own side %s:", len(list), *to, own)
	for _, kind := range iff.Kinds {
		fmt.Printf("  %s %d", kind, totals[kind])
	}
	fmt.Println("\nPress Ctrl+C to stop.")
	for {
		for i := range list {
			conn.Write(list[i].message()) // refused while id_bogy is not running
			list[i].move(interval.Seconds())
		}
		time.Sleep(interval)
	}
}

func isSet(name string) bool {
	found := false
	flag.Visit(func(f *flag.Flag) { found = found || f.Name == name })
	return found
}
