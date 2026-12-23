// Command id_bogy shows contacts exported from DCS World over UDP.
package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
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
	speakIFF := flag.String("speak-iff", "", "kinds of contact to read aloud, such as hostile,unknown; turns on -speak (default all)")
	rangeText := flag.String("range", "", "nautical miles to show, such as 40 or 10-40; out:40 or out:10-40 hides them (default all ranges)")
	flag.Parse()
	if *gender != "" || *speakIFF != "" {
		*speak = true
	}
	if flag.NArg() > 0 || (*gender != "" && *gender != "male" && *gender != "female") || *expiry <= 0 || *rows < 1 {
		flag.Usage()
		os.Exit(2)
	}

	addr, err := listenAddress(*listen, *port)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	filter, err := ParseRangeFilter(*rangeText)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	iffs, err := iff.Parse("-speak-iff", *speakIFF)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	voiceStatus := func() string { return "" }
	var announcer *Announcer
	if *speak {
		say, err := newVoice(*gender)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		announcer = NewAnnouncer(say, filter, iffs)
		voiceStatus = announcer.Status
	}
	conn, err := net.ListenPacket("udp4", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot listen on %s: %v\nIs another copy of id_bogy already running?\n", addr, err)
		// Keep a double-clicked console window open long enough to read.
		fmt.Fprint(os.Stderr, "Press Enter to close.")
		fmt.Scanln()
		os.Exit(1)
	}
	defer conn.Close()
	if u, ok := conn.(*net.UDPConn); ok {
		u.SetReadBuffer(1 << 20) // contacts arrive in bursts
	}

	store := NewStore(*expiry)
	go receive(conn, store)
	if announcer != nil {
		go announcer.Run(store)
	}

	lines := func(maxRows int) []line {
		contacts, rejected := store.Snapshot(time.Now())
		return buildLines(contacts, filter, rejected, maxRows, conn.LocalAddr().String(), voiceStatus())
	}
	if !*text && runWindow(closeOwnConsole, lines) == nil {
		return // the user closed the window
	}
	enableANSI()
	fmt.Print("\x1b[2J")
	for {
		fmt.Print(renderText(lines(*rows)))
		time.Sleep(500 * time.Millisecond)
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
