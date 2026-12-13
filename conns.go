package main

import (
	"net"
	"sync"
	"time"

	"charm.land/log/v2"
	"charm.land/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// Connection limits. These act on raw TCP connections, before the SSH
// handshake, so they also cover floods that never open a session (which the
// session limits in limits.go can't see).
const (
	maxInbound       int           = 1 << 20          // a visitor only sends keystrokes; 1 MB is plenty
	newConnsPerMin   int           = 10               // per address; slows reconnect-and-leak floods
	handshakeTimeout time.Duration = 10 * time.Second // drops slow or silent handshakes
	quietTimeout     time.Duration = 30 * time.Second // drops connections that go silent (open sessions write every 30ms)
)

// withConnLimits caps connections per address and in total, rate-limits new
// connections per address, cuts off any connection that sends more than
// maxInbound bytes, and only offers the cheap modern key exchanges (the
// default list includes 2048-bit Diffie-Hellman, which costs far more CPU per
// handshake and so is a cheap way to flood us).
func withConnLimits(slots *limiter) ssh.Option {
	var mu sync.Mutex
	var recent map[string]int = map[string]int{} // new connections per address this minute
	var windowStart time.Time = time.Now()

	return func(s *ssh.Server) error {
		s.HandshakeTimeout = handshakeTimeout
		s.IdleTimeout = quietTimeout
		s.ServerConfigCallback = func(ctx ssh.Context) *gossh.ServerConfig {
			var cfg *gossh.ServerConfig = &gossh.ServerConfig{}
			cfg.KeyExchanges = []string{gossh.KeyExchangeMLKEM768X25519, gossh.KeyExchangeCurve25519}
			return cfg
		}
		s.ConnCallback = func(ctx ssh.Context, conn net.Conn) net.Conn {
			var key string = ipKey(conn.RemoteAddr())

			mu.Lock()
			if time.Since(windowStart) > time.Minute {
				recent = map[string]int{} // ponytail: fixed one-minute window, fine at this scale
				windowStart = time.Now()
			}
			recent[key]++
			var tooFast bool = recent[key] > newConnsPerMin
			mu.Unlock()

			if tooFast || !slots.acquire(key) {
				log.Info("connection refused, limit reached", "ip", key)
				return nil // the library closes it
			}
			return &limitedConn{Conn: conn, release: func() { slots.release(key) }}
		}
		return nil
	}
}

// limitedConn is a connection that stops reading after maxInbound bytes
// and frees its slot exactly once when closed.
type limitedConn struct {
	net.Conn
	release func()
	read    int
	once    sync.Once
}

func (c *limitedConn) Read(b []byte) (int, error) {
	if c.read >= maxInbound {
		c.Close()
		return 0, net.ErrClosed
	}
	if len(b) > maxInbound-c.read {
		b = b[:maxInbound-c.read]
	}
	var n int
	var err error
	n, err = c.Conn.Read(b)
	c.read += n
	return n, err
}

func (c *limitedConn) Close() error {
	c.once.Do(c.release)
	return c.Conn.Close()
}
