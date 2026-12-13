package server_test

import (
	"strings"
	"testing"
	"time"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/server"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
)

// echoHandler echoes every message, with two test commands:
// REGISTER marks the client registered and QUIT disconnects it.
type echoHandler struct {
	closed chan string
}

func newEchoHandler() *echoHandler {
	return &echoHandler{closed: make(chan string, 1)}
}

func (h *echoHandler) Connect(c *server.Client) server.Session {
	return &echoSession{h: h, c: c}
}

type echoSession struct {
	h *echoHandler
	c *server.Client
}

func (s *echoSession) Handle(msg irc.Message) {
	switch msg.Command {
	case "REGISTER":
		s.c.MarkRegistered()
	case "QUIT":
		s.c.Disconnect("bye")
	default:
		s.c.Send(msg)
	}
}

func (s *echoSession) Closed(reason string) {
	s.h.closed <- reason
}

// start runs an echo server and connects to it.
func start(
	t *testing.T, cfg config.Config,
) (c *servertest.Conn, shutdown func()) {
	t.Helper()

	addr, shutdown := servertest.Start(t, cfg, newEchoHandler())
	return servertest.Dial(t, addr), shutdown
}

func TestHandlesMessages(t *testing.T) {
	c, _ := start(t, config.Default())

	c.Send("PRIVMSG #go :hello world\r\n")
	c.Expect("PRIVMSG #go :hello world\r\n")
}

func TestSkipsInvalidMessages(t *testing.T) {
	c, _ := start(t, config.Default())

	c.Send("NICK2 edu\r\n\r\n:onlyprefix\r\nPING x\r\n")
	c.Expect("PING x\r\n")
}

func TestAcceptsBareLF(t *testing.T) {
	c, _ := start(t, config.Default())

	c.Send("ping x\n")
	c.Expect("PING x\r\n")
}

func TestDiscardsLongLines(t *testing.T) {
	c, _ := start(t, config.Default())

	c.Send("PRIVMSG #go :" + strings.Repeat("a", 2000) + "\r\nPING x\r\n")
	c.Expect("PING x\r\n")
}

func TestDisconnectFlushesError(t *testing.T) {
	c, _ := start(t, config.Default())

	c.Send("QUIT\r\n")
	c.Expect("ERROR :Closing Link: 127.0.0.1 (bye)\r\n")
	c.ExpectEOF()
}

func TestSessionClosed(t *testing.T) {
	tests := []struct {
		name string
		quit func(c *servertest.Conn)
		want string
	}{
		{
			name: "disconnect",
			quit: func(c *servertest.Conn) { c.Send("QUIT\r\n") },
			want: "bye",
		},
		{
			name: "connection closed",
			quit: func(c *servertest.Conn) { c.Close() },
			want: "Connection closed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newEchoHandler()
			addr, _ := servertest.Start(t, config.Default(), h)
			c := servertest.Dial(t, addr)

			// make sure the client is being served
			c.Send("PING x\r\n")
			c.Expect("PING x\r\n")

			tt.quit(c)
			select {
			case got := <-h.closed:
				if got != tt.want {
					t.Errorf("reason = %q, want %q", got, tt.want)
				}
			case <-time.After(servertest.Timeout):
				t.Fatal("Closed was not called")
			}
		})
	}
}

func TestShutdownClosesClients(t *testing.T) {
	c, shutdown := start(t, config.Default())

	// make sure the client is being served before shutting down
	c.Send("PING x\r\n")
	c.Expect("PING x\r\n")

	shutdown()
	c.ExpectEOF()
}
