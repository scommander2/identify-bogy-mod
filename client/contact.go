package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
	"unicode"
)

const protocolVersion = 1

// Contact is one validated DCS contact. See doc/protocol.md.
type Contact struct {
	ID       string
	Type     string
	Bearing  float64 // degrees true, 0 <= b < 360
	Range    float64 // nautical miles over the ground
	Altitude float64 // feet above mean sea level
	IFF      string
	// Coalition is "red", "blue", "neutral" or "unknown".
	Coalition string
	Marked    bool // the user chose the IFF, because DCS sent "unknown"
}

// message uses pointers so that a missing number is not mistaken for zero.
type message struct {
	V        int      `json:"v"`
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Bearing  *float64 `json:"bearing"`
	Range    *float64 `json:"range"`
	Altitude *float64 `json:"altitude"`
	IFF      string   `json:"iff"`
	// Optional, so that export scripts without it keep working.
	Coalition string `json:"coalition"`
}

// ParseContact decodes and validates one datagram.
func ParseContact(data []byte) (Contact, error) {
	var m message
	if err := json.Unmarshal(data, &m); err != nil {
		return Contact{}, err
	}
	if m.V != protocolVersion {
		return Contact{}, fmt.Errorf("unsupported protocol version %d", m.V)
	}
	if m.ID == "" || m.Type == "" {
		return Contact{}, errors.New("missing id or type")
	}
	// Control characters could otherwise drive the terminal.
	for _, r := range m.Type {
		if !unicode.IsPrint(r) {
			return Contact{}, errors.New("unprintable character in type")
		}
	}
	if m.Bearing == nil || m.Range == nil || m.Altitude == nil {
		return Contact{}, errors.New("missing bearing, range or altitude")
	}
	if *m.Bearing < 0 || *m.Bearing >= 360 {
		return Contact{}, errors.New("bearing out of range")
	}
	if *m.Range < 0 {
		return Contact{}, errors.New("negative range")
	}
	switch m.IFF {
	case "friendly", "hostile", "neutral", "unknown":
	default:
		return Contact{}, fmt.Errorf("invalid iff %q", m.IFF)
	}
	switch m.Coalition {
	case "":
		m.Coalition = "unknown"
	case "red", "blue", "neutral", "unknown":
	default:
		return Contact{}, fmt.Errorf("invalid coalition %q", m.Coalition)
	}
	return Contact{m.ID, m.Type, *m.Bearing, *m.Range, *m.Altitude, m.IFF, m.Coalition, false}, nil
}

type entry struct {
	contact Contact
	seen    time.Time
	mark    string // IFF chosen by the user while DCS sends "unknown"; "" for none
}

// Store holds the latest report for each contact.
type Store struct {
	mu       sync.Mutex
	expiry   time.Duration
	entries  map[string]entry
	rejected int
}

func NewStore(expiry time.Duration) *Store {
	return &Store{expiry: expiry, entries: map[string]entry{}}
}

func (s *Store) Update(c Contact, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[c.ID] = entry{c, now, s.entries[c.ID].mark}
}

// Mark gives an unknown contact another IFF, or "unknown" again. It returns false
// if the contact is lost, or if DCS sends its IFF. The mark ends when the contact
// is lost, because DCS can use the same ID for another aircraft later.
func (s *Store) Mark(id, kind string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[id]
	if !ok || e.contact.IFF != "unknown" {
		return false
	}
	if e.mark = kind; kind == "unknown" {
		e.mark = ""
	}
	s.entries[id] = e
	return true
}

func (s *Store) Reject() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rejected++
}

// Snapshot drops expired contacts and returns the rest, nearest first,
// with the number of packets rejected so far.
func (s *Store) Snapshot(now time.Time) ([]Contact, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]Contact, 0, len(s.entries))
	for id, e := range s.entries {
		if now.Sub(e.seen) >= s.expiry {
			delete(s.entries, id)
			continue
		}
		c := e.contact
		if c.IFF == "unknown" && e.mark != "" {
			c.IFF, c.Marked = e.mark, true
		}
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Range != list[j].Range {
			return list[i].Range < list[j].Range
		}
		return list[i].ID < list[j].ID
	})
	return list, s.rejected
}
