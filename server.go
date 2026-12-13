package main

import (
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
)

// maxSession is a hard cap on one visit. The app also quits on its own after
// idleTimeout (main.go) without a keypress; this catches anything that slips past.
// (wish.WithIdleTimeout can't do the idle job: it resets on every write, and
// the animations write a frame every 30ms, so it would never fire.)
const maxSession time.Duration = 30 * time.Minute

// serve runs the SSH server until Ctrl-C / SIGTERM, then shuts it down cleanly.
//   - host: "localhost" = only this machine can connect; "0.0.0.0" = anyone (server)
//   - hostKeyPath: the server's identity. wish creates it on the first run if it
//     doesn't exist. Keep it forever (visitors' known_hosts remember it) and
//     never commit it (it's a private key).
//   - sessions / conns: caps on open sessions and raw connections, in total
//     and per address (limits.go, conns.go)
func serve(host string, port string, hostKeyPath string, sessions *limiter, conns *limiter) error {
	var server *ssh.Server
	var err error
	server, err = wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(hostKeyPath),
		wish.WithMaxTimeout(maxSession),
		withConnLimits(conns),
		// Middleware wraps the session handler like layers of an onion.
		// The LAST one in this list runs FIRST, so a session goes:
		// limits (which also logs connect / disconnect) -> activeterm -> bubbletea (your app).
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler), // run one Bubble Tea program per visitor
			activeterm.Middleware(),          // reject sessions with no terminal (e.g. ssh -T)
			sessions.middleware(),            // turn away sessions over the caps, log the rest
		),
	)
	if err != nil {
		return err
	}

	// done receives a value when the OS sends Ctrl-C (SIGINT) or a stop
	// request (SIGTERM, which systemd sends in M8).
	var done chan os.Signal = make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	log.Info("starting SSH server", "host", host, "port", port)
	// ListenAndServe blocks forever, so it runs in its own goroutine,
	// leaving this one free to wait for the signal below.
	go func() {
		var err error = server.ListenAndServe()
		if (err != nil) && (!errors.Is(err, ssh.ErrServerClosed)) {
			log.Error("could not start server", "error", err)
			done <- nil // wake main up so the program exits
		}
	}()

	<-done // block here until a signal (or a startup failure) arrives

	log.Info("stopping SSH server")
	// Give connected visitors up to 30s to be closed cleanly.
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}

// teaHandler is called once per SSH session. Each visitor gets a brand new
// model, so their menu, intro and ping-pong match are theirs alone.
func teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	return newModel(), nil
}
