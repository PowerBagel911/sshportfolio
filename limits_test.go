package main

import (
	"net"
	"strings"
	"testing"
	"time"

	"charm.land/ssh"
)

// IPv4 visitors are counted by their address; IPv6 visitors by their /64,
// because one IPv6 user can pick from billions of addresses in their /64.
func TestIPKey(t *testing.T) {
	var cases = []struct {
		addr string
		want string
	}{
		{"203.0.113.7", "203.0.113.7"},
		{"2001:db8:1:2:aaaa::1", "2001:db8:1:2::"},
		{"2001:db8:1:2:ffff:ffff:ffff:ffff", "2001:db8:1:2::"}, // same /64 as above
		{"2001:db8:1:3::1", "2001:db8:1:3::"},                  // next /64 over
	}
	for _, c := range cases {
		var got string = ipKey(&net.TCPAddr{IP: net.ParseIP(c.addr), Port: 50000})
		if got != c.want {
			t.Errorf("ipKey(%s) = %s, want %s", c.addr, got, c.want)
		}
	}
}

// Both caps hold, and closing a session frees its slot.
func TestLimiterCaps(t *testing.T) {
	var l *limiter = newLimiter(3, 2) // 3 sessions in total, 2 per address

	if !l.acquire("a") || !l.acquire("a") {
		t.Fatal("first 2 sessions from a should get in")
	}
	if l.acquire("a") {
		t.Fatal("3rd session from a should be refused (per-address cap)")
	}
	if !l.acquire("b") {
		t.Fatal("b should get the last slot")
	}
	if l.acquire("c") {
		t.Fatal("c should be refused (total cap)")
	}

	l.release("a")
	if !l.acquire("c") {
		t.Fatal("c should get in after a session from a closed")
	}
	if l.acquire("a") {
		t.Fatal("still full: a must not get back in")
	}
}

// A visitor's SSH client picks its own terminal size. A huge one must be cut
// down before the app sees it: one 5000x5000 session used to run the server
// out of memory.
func TestCapWindow(t *testing.T) {
	var got ssh.Window = capWindow(ssh.Window{Width: 5000, Height: 5000})
	if (got.Width != maxWidth) || (got.Height != maxHeight) {
		t.Fatalf("got %dx%d, want %dx%d", got.Width, got.Height, maxWidth, maxHeight)
	}
	got = capWindow(ssh.Window{Width: 120, Height: 40})
	if (got.Width != 120) || (got.Height != 40) {
		t.Fatalf("a normal size changed: got %dx%d", got.Width, got.Height)
	}
}

// When a session ends the ssh library closes its resize channel. The relay
// must stop then, not spin forever feeding the app 0x0 sizes (that pinned a
// whole CPU with nobody connected).
func TestRelayStopsWhenResizesEnd(t *testing.T) {
	var in chan ssh.Window = make(chan ssh.Window, 1)
	var out chan ssh.Window = make(chan ssh.Window, 10)
	var finished chan struct{} = make(chan struct{})
	go func() {
		relaySizes(in, out, make(chan struct{}))
		close(finished)
	}()

	in <- ssh.Window{Width: 5000, Height: 5000}
	close(in)
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("relay kept running after the resize channel closed")
	}
	if len(out) != 1 {
		t.Fatalf("want exactly 1 size passed on, got %d", len(out))
	}
	if got := <-out; got.Width != maxWidth {
		t.Fatalf("passed-on size not capped: %dx%d", got.Width, got.Height)
	}
}

// A visitor only ever sends keystrokes, so a connection that sends more than
// maxInbound is a flood: it gets cut off. Closing frees its slot exactly once.
func TestConnInboundCapAndRelease(t *testing.T) {
	var slots *limiter = newLimiter(1, 1)
	if !slots.acquire("a") {
		t.Fatal("setup: should get the slot")
	}
	var client, server net.Conn = net.Pipe()
	var c net.Conn = &limitedConn{Conn: server, release: func() { slots.release("a") }}

	go func() {
		var chunk []byte = make([]byte, 64*1024)
		for i := 0; i < (maxInbound/len(chunk))+2; i++ {
			if _, err := client.Write(chunk); err != nil {
				return
			}
		}
	}()
	var buf []byte = make([]byte, 64*1024)
	var total int
	var err error
	for err == nil {
		var n int
		n, err = c.Read(buf)
		total += n
	}
	if total > maxInbound {
		t.Fatalf("read %d bytes, want at most %d", total, maxInbound)
	}

	c.Close()
	c.Close() // a second close must not free a second slot
	if !slots.acquire("a") || slots.acquire("b") {
		t.Fatal("closing should free exactly one slot")
	}
}

// Client-chosen text (like the SSH username) goes into the logs quoted, so a
// newline in it can't forge a fake log line.
func TestLogSafe(t *testing.T) {
	if got := logSafe("bob\nINFO fake line"); strings.Contains(got, "\n") {
		t.Fatalf("newline got through: %q", got)
	}
}
