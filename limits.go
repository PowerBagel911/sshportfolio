package main

import (
	"net"
	"strconv"
	"sync"
	"time"

	"charm.land/log/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
)

// limiter caps how many sessions are open at once, in total and per visitor
// address. Each session redraws the page every 30ms, so CPU runs out long
// before memory or connections do; the total cap keeps a flood from eating
// the whole server.
type limiter struct {
	mu      sync.Mutex     // sessions start and end on different goroutines
	maxAll  int            // most sessions open at once, from everyone
	maxEach int            // most sessions open at once, from one address
	total   int            // sessions open right now
	perIP   map[string]int // sessions open right now, per ipKey
}

func newLimiter(maxAll int, maxEach int) *limiter {
	return &limiter{maxAll: maxAll, maxEach: maxEach, perIP: map[string]int{}}
}

// acquire takes a slot for key. false means a cap is full: turn them away.
func (l *limiter) acquire(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if (l.total >= l.maxAll) || (l.perIP[key] >= l.maxEach) {
		return false
	}
	l.total++
	l.perIP[key]++
	return true
}

// release gives back a slot taken by acquire.
func (l *limiter) release(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.total--
	l.perIP[key]--
	if l.perIP[key] <= 0 {
		delete(l.perIP, key) // keep the map from growing with every visitor ever
	}
}

// middleware turns away sessions over a cap with a friendly line, before
// anything expensive (the Bubble Tea program) starts.
func (l *limiter) middleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			var key string = ipKey(sess.RemoteAddr())
			if !l.acquire(key) {
				log.Info("session refused, limit reached", "ip", key)
				wish.Fatalln(sess, "Busy right now, try again in a minute.")
				return
			}
			defer l.release(key)

			var start time.Time = time.Now()
			log.Info("connect", "ip", key, "user", logSafe(sess.User()))
			var done chan struct{} = make(chan struct{})
			next(capSize(sess, done))
			close(done) // stops this session's resize relay
			log.Info("disconnect", "ip", key, "after", time.Since(start).Round(time.Second))
		}
	}
}

// ipKey says who a visitor is: their IPv4 address, or their IPv6 /64
// (one IPv6 user can pick from billions of addresses in their /64).
func ipKey(addr net.Addr) string {
	var tcp *net.TCPAddr
	var ok bool
	tcp, ok = addr.(*net.TCPAddr)
	if !ok {
		return addr.String()
	}
	if tcp.IP.To4() != nil {
		return tcp.IP.To4().String()
	}
	return tcp.IP.Mask(net.CIDRMask(64, 128)).String()
}

// maxWidth / maxHeight: the biggest terminal the app draws for. A 4K screen
// in a small font is around 300x100. The visitor's SSH client picks the
// size, and Bubble Tea keeps a screen buffer that big, so a fake 5000x5000
// terminal used to run the server out of memory with one session.
const maxWidth int = 300
const maxHeight int = 100

func capWindow(w ssh.Window) ssh.Window {
	w.Width = min(w.Width, maxWidth)
	w.Height = min(w.Height, maxHeight)
	return w
}

// sizeCappedSession is the visitor's session, except that every terminal
// size it reports (at the start and on each resize) goes through capWindow.
type sizeCappedSession struct {
	ssh.Session
	pty   ssh.Pty
	winch <-chan ssh.Window
	ok    bool
}

func (s sizeCappedSession) Pty() (ssh.Pty, <-chan ssh.Window, bool) {
	return s.pty, s.winch, s.ok
}

// capSize gives the app a session whose sizes all go through capWindow.
// done is closed when the session ends.
func capSize(sess ssh.Session, done <-chan struct{}) ssh.Session {
	var pty ssh.Pty
	var winch <-chan ssh.Window
	var ok bool
	pty, winch, ok = sess.Pty()
	pty.Window = capWindow(pty.Window)

	var capped chan ssh.Window = make(chan ssh.Window)
	go relaySizes(winch, capped, done)
	return sizeCappedSession{Session: sess, pty: pty, winch: capped, ok: ok}
}

// relaySizes passes resizes from in to out, capped, until the session ends
// or the ssh library closes in. out is never closed: the Bubble Tea
// middleware reads it without checking, and a closed channel would flood
// the app with 0x0 sizes (that bug pinned a whole CPU with nobody connected).
func relaySizes(in <-chan ssh.Window, out chan<- ssh.Window, done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		case w, ok := <-in:
			if !ok {
				return
			}
			select {
			case out <- capWindow(w):
			case <-done:
				return
			}
		}
	}
}

// logSafe quotes text a visitor chose (like their SSH username) so a newline
// in it can't forge a fake line in the logs.
func logSafe(s string) string {
	return strconv.Quote(s)
}
