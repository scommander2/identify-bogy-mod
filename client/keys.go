package main

import (
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"
)

const keyQuit rune = 3 // Ctrl+C

// readKeys sends the keys pressed in the terminal, for the menu in text mode.
// It returns nil if there is no terminal to read from. Call restore before the
// program ends.
func readKeys() (keys <-chan rune, restore func()) {
	in, out := int(os.Stdin.Fd()), int(os.Stdout.Fd())
	if !term.IsTerminal(in) || !term.IsTerminal(out) || !inForeground(in) {
		return nil, func() {}
	}
	old, err := term.MakeRaw(in)
	if err != nil {
		return nil, func() {}
	}
	ch := make(chan rune, 64)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-signals
		ch <- keyQuit
	}()
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := os.Stdin.Read(buf)
			for _, k := range parseKeys(buf[:n]) {
				ch <- k
			}
			if err != nil {
				return
			}
		}
	}()
	return ch, func() { term.Restore(in, old) }
}

// parseKeys translates what a terminal sends. Other keys are ignored.
func parseKeys(data []byte) []rune {
	letters := map[byte]rune{'A': keyUp, 'B': keyDown, 'C': keyRight, 'D': keyLeft, 'H': keyHome, 'F': keyEnd}
	numbers := map[string]rune{"1": keyHome, "7": keyHome, "4": keyEnd, "8": keyEnd, "5": keyPageUp, "6": keyPageDown}
	var keys []rune
	for i := 0; i < len(data); i++ {
		b := data[i]
		switch {
		case b == 0x1b && i+1 < len(data) && (data[i+1] == '[' || data[i+1] == 'O'):
			// A sequence ends with a byte from '@' on.
			start := i + 2
			for i = start; i < len(data) && data[i] < '@'; i++ {
			}
			if i == len(data) {
				break
			}
			k := letters[data[i]]
			if data[i] == '~' { // such as 5~, or 5;2~ with Shift
				number, _, _ := strings.Cut(string(data[start:i]), ";")
				k = numbers[number]
			}
			if k != 0 {
				keys = append(keys, k)
			}
		case b == 0x1b:
			keys = append(keys, keyEscape)
		case b == '\r' || b == '\n':
			keys = append(keys, keyEnter)
		case b == 0x7f || b == '\b':
			keys = append(keys, keyBackspace)
		case b == byte(keyQuit) || b >= ' ' && b < 0x7f:
			keys = append(keys, rune(b))
		}
	}
	return keys
}

// textSize gives the width of the terminal, or 0 if it is not known, and the
// number of contacts that fit in it, at most limit.
func textSize(limit int) (width, rows int) {
	const otherLines = 6 // headers, "... and N more" and the cursor
	if width, height, err := term.GetSize(int(os.Stdout.Fd())); err == nil && height > 0 {
		return width, max(min(limit, height-otherLines), 1)
	}
	return 0, limit
}
