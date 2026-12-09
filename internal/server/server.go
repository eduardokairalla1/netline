// Package server implements the Netline IRC server.
package server

import (
	"context"
	"errors"
	"log"
	"net"
)

// defaultName is the server name used as the prefix of server messages.
const defaultName = "netline"

// Server is an IRC server. Create one with New.
type Server struct {
	name string
}

// New returns a server ready to serve connections.
func New() *Server {
	return &Server{name: defaultName}
}

// ListenAndServe listens on addr and serves connections until ctx is
// canceled.
func (s *Server) ListenAndServe(ctx context.Context, addr string) error {
	// create a listener with a context-aware Accept loop
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}

	// serve connections
	return s.Serve(ctx, listener)
}

// Serve serves each connection on listener in its own goroutine.
func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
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

		// create a new client for the connection
		c := newClient(conn)

		// open a new goroutine for each connection
		go s.serveClient(c)
	}
}

// serveClient runs a client until it disconnects.
func (s *Server) serveClient(c *Client) {
	log.Printf("client connected: %s", c.remote)
	c.serve(s.handleMessage)
	log.Printf("client disconnected: %s", c.remote)
}
