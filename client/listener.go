package main

import (
	"fmt"
	"net"
	"os"
)

// Listener receives contacts on a UDP port that can be changed while running.
// Use it from one goroutine at a time.
type Listener struct {
	ip    string
	store *Store
	port  int
	conn  net.PacketConn
}

// SetPort moves to another port. If that fails, the old port stays in use.
func (l *Listener) SetPort(port int) error {
	addr, err := listenAddress(l.ip, port)
	if err != nil {
		return err
	}
	if l.conn != nil && port == l.port {
		return nil
	}
	conn, err := net.ListenPacket("udp4", addr)
	if err != nil {
		return fmt.Errorf("Cannot listen on %s: %w", addr, err)
	}
	if u, ok := conn.(*net.UDPConn); ok {
		u.SetReadBuffer(1 << 20) // contacts arrive in bursts
	}
	l.Close()
	l.port, l.conn = port, conn
	go receive(conn, l.store)
	return nil
}

func (l *Listener) Addr() string { return l.conn.LocalAddr().String() }

func (l *Listener) Close() {
	if l.conn != nil {
		l.conn.Close() // ends receive
	}
}

// fail reports an error before the display has started, and exits.
func fail(code int, err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(code)
}
