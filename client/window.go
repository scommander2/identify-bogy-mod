package main

import (
	"image"
	"image/color"
	"image/draw"
	"time"
	"unicode/utf8"

	"golang.org/x/exp/shiny/screen"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/mobile/event/key"
	"golang.org/x/mobile/event/lifecycle"
	"golang.org/x/mobile/event/mouse"
	"golang.org/x/mobile/event/paint"
	"golang.org/x/mobile/event/size"
)

var (
	windowBackground = color.RGBA{16, 24, 30, 255}
	windowText       = color.RGBA{215, 225, 230, 255}
	windowSelected   = color.RGBA{45, 75, 95, 255}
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
// called once the window exists. columns gives the width needed to show the kinds
// side by side, or 0. lines gets the width in characters and must return at most
// maxRows contacts, one above the other. press receives the keys and the mouse wheel.
func runWindow(opened func(), columns func() int, lines func(width, maxRows int) []line, press func(rune)) error {
	var result error
	driverMain(func(s screen.Screen) { result = windowLoop(s, opened, columns, lines, press) })
	return result
}

func windowLoop(s screen.Screen, opened func(), columns func() int, lines func(int, int) []line, press func(rune)) error {
	// The size asked for, until a size event gives the real one.
	bounds := image.Point{X: 900, Y: 640}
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
		case key.Event:
			k := windowKey(e)
			if k == 0 {
				continue
			}
			press(k)
		case mouse.Event:
			if e.Button == mouse.ButtonWheelUp {
				press(keyWheelUp)
				break
			}
			if e.Button == mouse.ButtonWheelDown {
				press(keyWheelDown)
				break
			}
			if e.Button != mouse.ButtonLeft || e.Direction != mouse.DirPress {
				continue
			}
			p.click(int(e.X), int(e.Y))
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
		if err := p.paint(buf.RGBA(), columns(), lines); err != nil {
			return err
		}
		w.Upload(image.Point{}, buf, buf.Bounds())
		w.Publish()
	}
}

// windowKey gives the key for the menu, or 0 to ignore the event.
func windowKey(e key.Event) rune {
	if e.Direction == key.DirRelease || e.Modifiers&(key.ModControl|key.ModAlt|key.ModMeta) != 0 {
		return 0
	}
	switch e.Code {
	case key.CodeUpArrow:
		return keyUp
	case key.CodeDownArrow:
		return keyDown
	case key.CodeLeftArrow:
		return keyLeft
	case key.CodeRightArrow:
		return keyRight
	case key.CodeReturnEnter, key.CodeKeypadEnter:
		return keyEnter
	case key.CodeEscape:
		return keyEscape
	case key.CodeDeleteBackspace:
		return keyBackspace
	case key.CodePageUp:
		return keyPageUp
	case key.CodePageDown:
		return keyPageDown
	case key.CodeHome:
		return keyHome
	case key.CodeEnd:
		return keyEnd
	}
	return max(e.Rune, 0)
}

// painter draws the display, with the text sized to fit the table in the width.
type painter struct {
	font *opentype.Font
	face font.Face
	size float64

	shown                       []line // as last drawn, for clicks
	margin, lineHeight, advance int
}

func (p *painter) paint(dst *image.RGBA, columns int, lines func(width, maxRows int) []line) error {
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
	// Show the kinds side by side if the text is still easy to read.
	const readable = 9 // pixels per character
	width := tableWidth
	if columns > 0 && bounds.Dx()/(columns+4) >= readable {
		width = columns
	}
	advance := min(max(bounds.Dx()/(width+4), 5), 29)
	if width == columns {
		width = bounds.Dx()/advance - 4 // room for longer names
	}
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
	p.shown, p.margin, p.lineHeight, p.advance = lines(width, rows), margin, lineHeight, advance
	y := margin/2 + int(size)
	for i, l := range p.shown {
		x := margin
		for _, l := range l.parts() {
			text := utf8.RuneCountInString(l.text) * advance
			if l.selected {
				bar := image.Rect(x, p.top(i), x+text, p.top(i+1))
				draw.Draw(dst, bar, image.NewUniform(windowSelected), image.Point{}, draw.Src)
			}
			d.Dot = fixed.P(x, y)
			d.Src = image.NewUniform(windowText)
			d.DrawString(l.text)
			if l.tail != "" {
				d.Src = image.NewUniform(windowColour[l.iff])
				d.DrawString(l.tail)
			}
			x += l.width() * advance
		}
		y += lineHeight
	}
	return nil
}

// top is the upper edge of a line, leaving room below the letters.
func (p *painter) top(i int) int { return p.margin/2 + i*p.lineHeight }

// click passes a mouse click to the line it is on.
func (p *painter) click(x, y int) {
	if p.lineHeight == 0 || x < p.margin || y < p.margin/2 {
		return
	}
	i := (y - p.margin/2) / p.lineHeight
	if i >= len(p.shown) {
		return
	}
	column := (x - p.margin) / p.advance
	parts := p.shown[i].parts()
	for n, l := range parts {
		if column < l.width() || n == len(parts)-1 {
			if l.click != nil {
				l.click(column)
			}
			return
		}
		column -= l.width()
	}
}
