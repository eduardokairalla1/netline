// Package server implements the Netline IRC server.
package server

import (
	"context"
	"errors"
	"log"
	"net"
)

// StartServer listens on addr and serves connections until ctx is canceled.
func StartServer(ctx context.Context, addr string) error {
	// create a listener with a context-aware Accept loop
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}

	// serve connections
	return Serve(ctx, listener)
}

// Serve accepts connections on listener and serves each one in its own
// goroutine. It closes the listener and returns nil when ctx is canceled.
func Serve(ctx context.Context, listener net.Listener) error {
	defer listener.Close()

	// stop the server when the context is canceled
	stop := context.AfterFunc(ctx, func() {
		log.Printf("shutting down")
		_ = listener.Close()
	})
	defer stop()

	log.Printf("listening on %s", listener.Addr())

	// accept connections until the listener is closed
	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			log.Printf("error accepting connection: %v", err)
			continue
		}

		// open a new goroutine for each connection
		go handleConnection(conn)
	}
}
