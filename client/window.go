package main

import (
	"image"
	"image/color"
	"image/draw"
	"time"

	"golang.org/x/exp/shiny/screen"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/mobile/event/lifecycle"
	"golang.org/x/mobile/event/paint"
	"golang.org/x/mobile/event/size"
)

var (
	windowBackground = color.RGBA{16, 24, 30, 255}
	windowText       = color.RGBA{215, 225, 230, 255}
	windowColour     = map[string]color.RGBA{
		"hostile":  {255, 95, 85, 255},
		"friendly": {90, 220, 125, 255},
		"neutral":  {190, 200, 205, 255},
		"unknown":  {245, 200, 75, 255},
	}
)

type refresh struct{}

// runWindow shows the display in a window until the user closes it. An error
// means that no window could be opened, for example without a desktop. opened is
// called once the window exists. lines must return at most the given number of
// contacts.
func runWindow(opened func(), lines func(maxRows int) []line) error {
	var result error
	driverMain(func(s screen.Screen) { result = windowLoop(s, opened, lines) })
	return result
}

func windowLoop(s screen.Screen, opened func(), lines func(int) []line) error {
	// The size asked for, until a size event gives the real one.
	bounds := image.Point{X: 900, Y: 520}
	w, err := s.NewWindow(&screen.NewWindowOptions{Width: bounds.X, Height: bounds.Y, Title: "id_bogy"})
	if err != nil {
		return err
	}
	defer w.Release()
	opened()

	done := make(chan struct{})
	defer close(done)
	go func() {
		tick := time.NewTicker(500 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				w.Send(refresh{})
			case <-done:
				return
			}
		}
	}()

	var buf screen.Buffer
	defer func() {
		if buf != nil {
			buf.Release()
		}
	}()
	var p painter
	for {
		switch e := w.NextEvent().(type) {
		case lifecycle.Event:
			if e.To == lifecycle.StageDead {
				return nil
			}
			continue
		case size.Event:
			bounds = e.Size()
		case paint.Event, refresh:
		default:
			continue
		}
		if bounds.X <= 0 || bounds.Y <= 0 {
			continue // minimised
		}
		if buf == nil || buf.Size() != bounds {
			if buf != nil {
				buf.Release()
				buf = nil
			}
			if buf, err = s.NewBuffer(bounds); err != nil {
				buf = nil
				continue // try again at the next refresh
			}
		}
		if err := p.paint(buf.RGBA(), lines); err != nil {
			return err
		}
		w.Upload(image.Point{}, buf, buf.Bounds())
		w.Publish()
	}
}

// painter draws the display, with the text sized to fit the table in the width.
type painter struct {
	font *opentype.Font
	face font.Face
	size float64
}

func (p *painter) paint(dst *image.RGBA, lines func(maxRows int) []line) error {
	bounds := dst.Bounds()
	if p.font == nil {
		f, err := opentype.Parse(gomono.TTF)
		if err != nil {
			return err
		}
		p.font = f
	}
	// Characters are a whole number of pixels wide, which is 0.6 of the font size.
	// Leave a margin of 2 characters each side.
	advance := min(max(bounds.Dx()/(tableWidth+4), 5), 29)
	size := float64(advance) / 0.6
	if p.face == nil || size != p.size {
		face, err := opentype.NewFace(p.font, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
		if err != nil {
			return err
		}
		p.face, p.size = face, size
	}
	lineHeight := int(size * 1.4)
	margin := int(size * 1.2)
	const otherLines = 5 // headers and "... and N more"
	rows := max((bounds.Dy()-margin)/lineHeight-otherLines, 1)

	draw.Draw(dst, bounds, image.NewUniform(windowBackground), image.Point{}, draw.Src)
	d := font.Drawer{Dst: dst, Face: p.face}
	y := margin/2 + int(size)
	for _, l := range lines(rows) {
		d.Dot = fixed.P(margin, y)
		d.Src = image.NewUniform(windowText)
		d.DrawString(l.text)
		if l.tail != "" {
			d.Src = image.NewUniform(windowColour[l.iff])
			d.DrawString(l.tail)
		}
		y += lineHeight
	}
	return nil
}
