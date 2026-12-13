// Package servertest runs a server over TCP for tests.
package servertest

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server"
)

// Timeout bounds every read and the shutdown.
const Timeout = 2 * time.Second

// Start runs a server on a random local port; shutdown stops it.
func Start(
	t *testing.T, cfg config.Config, handler server.Handler,
) (addr string, shutdown func()) {
	t.Helper()

	var lc net.ListenConfig
	listener, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	errc := make(chan error, 1)
	go func() {
		errc <- server.New(cfg, handler).Serve(ctx, listener)
	}()

	shutdown = func() {
		cancel()
		select {
		case err := <-errc:
			if err != nil {
				t.Errorf("Serve returned error: %v", err)
			}
		case <-time.After(Timeout):
			t.Fatal("Serve did not return after shutdown")
		}
	}
	t.Cleanup(cancel)

	return listener.Addr().String(), shutdown
}

// Conn is a client connection with line helpers.
type Conn struct {
	t      *testing.T
	conn   net.Conn
	reader *bufio.Reader
}

// Dial connects to addr.
func Dial(t *testing.T, addr string) *Conn {
	t.Helper()

	var d net.Dialer
	conn, err := d.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return &Conn{t: t, conn: conn, reader: bufio.NewReader(conn)}
}

// Send writes raw text to the server.
func (c *Conn) Send(text string) {
	c.t.Helper()

	if _, err := io.WriteString(c.conn, text); err != nil {
		c.t.Fatalf("write: %v", err)
	}
}

// ReadLine reads one line, CRLF included.
func (c *Conn) ReadLine() (string, error) {
	c.t.Helper()

	if err := c.conn.SetReadDeadline(time.Now().Add(Timeout)); err != nil {
		c.t.Fatalf("set deadline: %v", err)
	}

	return c.reader.ReadString('\n')
}

// Expect reads a line and checks it equals want.
func (c *Conn) Expect(want string) {
	c.t.Helper()

	got, err := c.ReadLine()
	if err != nil {
		c.t.Fatalf("read: %v", err)
	}
	if got != want {
		c.t.Fatalf("got %q, want %q", got, want)
	}
}

// ExpectPrefix reads a line and checks it starts with prefix.
func (c *Conn) ExpectPrefix(prefix string) string {
	c.t.Helper()

	got, err := c.ReadLine()
	if err != nil {
		c.t.Fatalf("read: %v", err)
	}
	if !strings.HasPrefix(got, prefix) {
		c.t.Fatalf("got %q, want prefix %q", got, prefix)
	}

	return got
}

// Close closes the connection.
func (c *Conn) Close() {
	_ = c.conn.Close()
}

// ExpectEOF checks that the server closed the connection.
func (c *Conn) ExpectEOF() {
	c.t.Helper()

	line, err := c.ReadLine()
	if !errors.Is(err, io.EOF) {
		c.t.Fatalf("got %q (err %v), want EOF", line, err)
	}
}
