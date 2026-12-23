package main

import (
	"image"
	"testing"
)

func TestPaint(t *testing.T) {
	contacts := make([]Contact, 50)
	for i := range contacts {
		contacts[i] = Contact{Type: "MiG-29S", Range: 22, Altitude: 18500, IFF: "hostile", Coalition: "red"}
	}
	for _, size := range []image.Point{{900, 520}, {560, 300}, {700, 300}, {300, 100}, {3000, 1500}, {1, 1}} {
		var p painter
		img := image.NewRGBA(image.Rectangle{Max: size})
		rows := 0
		err := p.paint(img, func(maxRows int) []line {
			rows = maxRows
			return buildLines(contacts, RangeFilter{}, 0, maxRows, "0.0.0.0:13303", "voice on")
		})
		if err != nil || rows < 1 {
			t.Fatalf("%v: rows %d, %v", size, rows, err)
		}
		if size.X < 500 {
			continue
		}
		// The coloured text must be there, and must keep clear of the right edge.
		red := 0
		for y := 0; y < size.Y; y++ {
			for x := size.X - 5; x < size.X; x++ {
				if img.RGBAAt(x, y) != windowBackground {
					t.Fatalf("%v: text reaches the right edge", size)
				}
			}
			for x := 0; x < size.X; x++ {
				// Small text is smoothed, so its colour is not exact.
				if c := img.RGBAAt(x, y); c.R > 120 && c.R > 2*c.B {
					red++
				}
			}
		}
		if red == 0 {
			t.Errorf("%v: no hostile text drawn", size)
		}
	}
}
