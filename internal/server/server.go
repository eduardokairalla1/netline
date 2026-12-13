// Package server implements the Netline IRC server.
package server

import (
	"context"
	"errors"
	"log"
	"net"
	"sync"

	"github.com/eduardokairalla1/netline/internal/config"
)

// Server is an IRC server. Create one with New.
type Server struct {
	cfg     config.Config
	handler Handler
	mu      sync.Mutex
	clients map[*Client]struct{}
	wg      sync.WaitGroup
}

// New returns a server. cfg must come from config.Load or config.Default.
func New(cfg config.Config, handler Handler) *Server {
	return &Server{
		cfg:     cfg,
		handler: handler,
		clients: make(map[*Client]struct{}),
	}
}

// ListenAndServe listens on the configured address until ctx is canceled.
func (s *Server) ListenAndServe(ctx context.Context) error {
	// create a listener with a context-aware Accept loop
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", s.cfg.Server.Listen)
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

			// listener is closed: close all clients and return
			if errors.Is(err, net.ErrClosed) {
				s.closeClients()
				return nil
			}
			log.Printf("error accepting connection: %v", err)
			continue
		}

		// create a new client and add it to the server's client list
		c := newClient(conn, s.cfg.Limits.SendQueue, s.cfg.Timeouts.Write)
		s.addClient(c)

		// open a new goroutine for each connection
		s.wg.Go(func() {
			s.serveClient(c)
		})
	}
}

// serveClient runs a client until it disconnects.
func (s *Server) serveClient(c *Client) {
	defer s.removeClient(c)

	log.Printf("client connected: %s", c.remote)

	session := s.handler.Connect(c)
	defer func() { session.Closed(c.closeReason()) }()

	// watch for timeouts
	s.wg.Go(func() {
		s.keepalive(c)
	})

	c.serve(session.Handle)
	log.Printf("client disconnected: %s", c.remote)
}

// addClient adds a client to the server's client list.
func (s *Server) addClient(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients[c] = struct{}{}
}

// removeClient removes a client from the server's client list.
func (s *Server) removeClient(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, c)
}

// closeClients closes every client and waits for them.
func (s *Server) closeClients() {
	s.mu.Lock()

	for c := range s.clients {
		c.setReason("Server shutting down")
		c.Close()
	}

	s.mu.Unlock()
	s.wg.Wait()
}
