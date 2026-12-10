package server_test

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

const timeout = 2 * time.Second

// startServer runs a server on a random local port. It returns the address
// and a function that shuts the server down and waits for Serve to return.
func startServer(t *testing.T) (addr string, shutdown func()) {
	t.Helper()

	var lc net.ListenConfig
	listener, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	errc := make(chan error, 1)
	go func() {
		errc <- server.New(config.Default()).Serve(ctx, listener)
	}()

	shutdown = func() {
		cancel()
		select {
		case err := <-errc:
			if err != nil {
				t.Errorf("Serve returned error: %v", err)
			}
		case <-time.After(timeout):
			t.Fatal("Serve did not return after shutdown")
		}
	}
	t.Cleanup(cancel)

	return listener.Addr().String(), shutdown
}

// testConn is a client connection with line helpers.
type testConn struct {
	t      *testing.T
	conn   net.Conn
	reader *bufio.Reader
}

func dial(t *testing.T, addr string) *testConn {
	t.Helper()

	var d net.Dialer
	conn, err := d.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return &testConn{t: t, conn: conn, reader: bufio.NewReader(conn)}
}

func (c *testConn) send(line string) {
	c.t.Helper()

	if _, err := io.WriteString(c.conn, line); err != nil {
		c.t.Fatalf("write: %v", err)
	}
}

func (c *testConn) readLine() (string, error) {
	c.t.Helper()

	if err := c.conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		c.t.Fatalf("set deadline: %v", err)
	}

	return c.reader.ReadString('\n')
}

func (c *testConn) expect(want string) {
	c.t.Helper()

	got, err := c.readLine()
	if err != nil {
		c.t.Fatalf("read: %v", err)
	}
	if got != want {
		c.t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAcknowledgesMessages(t *testing.T) {
	addr, _ := startServer(t)
	c := dial(t, addr)

	c.send("NICK edu\r\n")
	c.expect(":netline NOTICE * :ACK: NICK [\"edu\"]\r\n")

	// bare LF is accepted too
	c.send("privmsg #go :hello world\n")
	c.expect(":netline NOTICE * :ACK: PRIVMSG [\"#go\" \"hello world\"]\r\n")
}

func TestSkipsInvalidMessages(t *testing.T) {
	addr, _ := startServer(t)
	c := dial(t, addr)

	c.send("NICK2 edu\r\n\r\n:onlyprefix\r\nPING x\r\n")
	c.expect(":netline NOTICE * :ACK: PING [\"x\"]\r\n")
}

func TestDiscardsLongLines(t *testing.T) {
	addr, _ := startServer(t)
	c := dial(t, addr)

	c.send("PRIVMSG #go :" + strings.Repeat("a", 2000) + "\r\nPING x\r\n")
	c.expect(":netline NOTICE * :ACK: PING [\"x\"]\r\n")
}

func TestShutdownClosesClients(t *testing.T) {
	addr, shutdown := startServer(t)
	c := dial(t, addr)

	// make sure the client is being served before shutting down
	c.send("PING x\r\n")
	c.expect(":netline NOTICE * :ACK: PING [\"x\"]\r\n")

	shutdown()

	if _, err := c.readLine(); !errors.Is(err, io.EOF) {
		t.Fatalf("read after shutdown: got %v, want EOF", err)
	}
}
