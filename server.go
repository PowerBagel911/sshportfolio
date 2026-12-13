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
	"charm.land/wish/v2/logging"
)

const (
	host string = "localhost"
	port string = "23234"
	// hostKeyPath is the server's identity. wish creates it on the first run
	// if it doesn't exist. Keep it forever (visitors' known_hosts remember it)
	// and never commit it (it's a private key).
	hostKeyPath string = ".ssh/id_ed25519"
)

// serve runs the SSH server until Ctrl-C, then shuts it down cleanly.
func serve() error {
	var server *ssh.Server
	var err error
	server, err = wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(hostKeyPath),
		// Middleware wraps the session handler like layers of an onion.
		// The LAST one in this list runs FIRST, so a session goes:
		// logging -> activeterm -> bubbletea (your app).
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler), // run one Bubble Tea program per visitor
			activeterm.Middleware(),          // reject sessions with no terminal (e.g. ssh -T)
			logging.Middleware(),             // log connect / disconnect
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
