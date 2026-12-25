// Command id_bogy shows contacts exported from DCS World over UDP.
package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"time"

	"id_bogy/internal/iff"
)

func main() {
	port := flag.Int("port", 13303, "UDP port to listen on; must match the port set in DCS")
	listen := flag.String("listen", "0.0.0.0", "local IP address to listen on; 0.0.0.0 accepts data from any PC, 127.0.0.1 only from this one")
	expiry := flag.Duration("expire", 5*time.Second, "remove a contact after this long without an update")
	rows := flag.Int("rows", 20, "maximum number of contacts to show in text mode")
	text := flag.Bool("text", false, "use text mode even if a window can be opened")
	speak := flag.Bool("speak", false, "read contacts aloud through the system audio")
	gender := flag.String("voice", "", "male or female voice; turns on -speak (default: the system's own voice)")
	showIFF := flag.String("show-iff", "", "kinds of contact to show, such as hostile,unknown; only contacts on the display are read aloud (default all)")
	speakIFF := flag.String("speak-iff", "", "kinds of contact to read aloud, of those on the display, such as hostile,unknown; turns on -speak (default all)")
	speakUpdate := flag.String("speak-update", "", "when to read a contact again: realtime (non-stop), an interval such as 30s, or change (only after a noticeable change); turns on -speak (default 30s)")
	rangeText := flag.String("range", "", "nautical miles to show, such as 40 or 10-40; out:40 or out:10-40 hides them (default all ranges)")
	flag.Parse()
	if *gender != "" || *speakIFF != "" || *speakUpdate != "" {
		*speak = true
	}
	if flag.NArg() > 0 || (*gender != "" && *gender != "male" && *gender != "female") || *expiry <= 0 || *rows < 1 {
		flag.Usage()
		os.Exit(2)
	}

	if _, err := listenAddress(*listen, *port); err != nil {
		fail(2, err)
	}
	filter, err := ParseRangeFilter(*rangeText)
	if err != nil {
		fail(2, err)
	}
	shown, err := iff.Parse("-show-iff", *showIFF)
	if err != nil {
		fail(2, err)
	}
	filter = filter.ShowOnly(shown)
	iffs, err := iff.Parse("-speak-iff", *speakIFF)
	if err != nil {
		fail(2, err)
	}
	if len(iffs) > 0 && !slices.ContainsFunc(iffs, func(kind string) bool { return !filter.hides(kind) }) {
		fail(2, errors.New("-show-iff hides every kind in -speak-iff, so nothing would be read aloud"))
	}
	every, err := ParseUpdate(*speakUpdate)
	if err != nil {
		fail(2, err)
	}
	var say sayFunc
	if *speak {
		if say, err = newVoice(*gender); err != nil {
			fail(1, err)
		}
	}
	store := NewStore(*expiry)
	listener := &Listener{ip: *listen, store: store}
	if err := listener.SetPort(*port); err != nil {
		fmt.Fprintf(os.Stderr, "%v\nIs another copy of id_bogy already running?\n", err)
		// Keep a double-clicked console window open long enough to read.
		fmt.Fprint(os.Stderr, "Press Enter to close.")
		fmt.Scanln()
		os.Exit(1)
	}
	defer listener.Close()
	announcer := NewAnnouncer(say, filter, iffs)
	announcer.SetUpdate(every)
	go announcer.Run(store)

	menu := NewMenu(listener, announcer, newVoice, filter, *speak, *gender, iffs, every)
	lines := func(width, maxRows int) []line {
		contacts, rejected := store.Snapshot(time.Now())
		filter := menu.Filter()
		shown := filter.Apply(contacts)
		status := statusText(listener.Addr(), rejected)
		top := menu.Lines(status)
		if !menu.disabled {
			status = ""
		}
		v := view{rows: maxRows - len(top), width: width, columns: useColumns(filter, width)}
		if v.columns {
			v.rows-- // for the names of the kinds
		}
		v.rows = max(v.rows, 1)
		v = menu.View(shown, v)
		announcer.SetView(v)
		return append(top, menu.Choosable(buildLines(contacts, filter, v, status, announcer.Status()))...)
	}
	if !*text && runWindow(closeOwnConsole, func() int { return columnsWidth(menu.Filter()) }, lines, menu.Key) == nil {
		return // the user closed the window
	}
	runText(lines, menu, *rows)
}

// runText shows the display in the terminal until Ctrl+C.
func runText(lines func(width, maxRows int) []line, menu *Menu, rows int) {
	enableANSI()
	keys, restore := readKeys()
	defer restore()
	menu.disabled = keys == nil
	fmt.Print("\x1b[2J")
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		fmt.Print(renderText(lines(textSize(rows))))
		select {
		case <-tick.C:
		case k := <-keys:
			if k == keyQuit {
				return
			}
			menu.Key(k)
		}
	}
}

func listenAddress(ip string, port int) (string, error) {
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("invalid -port %d: use 1 to 65535", port)
	}
	if parsed := net.ParseIP(ip); parsed == nil || parsed.To4() == nil {
		return "", fmt.Errorf("invalid -listen %q: use an IPv4 address without a port", ip)
	}
	return net.JoinHostPort(ip, strconv.Itoa(port)), nil
}

func receive(conn net.PacketConn, store *Store) {
	buf := make([]byte, 65535)
	for {
		n, _, err := conn.ReadFrom(buf)
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		c, err := ParseContact(buf[:n])
		if err != nil {
			store.Reject()
			continue
		}
		store.Update(c, time.Now())
	}
}
