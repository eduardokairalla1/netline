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
	closed chan struct{}
}

func newEchoHandler() *echoHandler {
	return &echoHandler{closed: make(chan struct{}, 1)}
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

func (s *echoSession) Closed() {
	s.h.closed <- struct{}{}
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
	h := newEchoHandler()
	addr, _ := servertest.Start(t, config.Default(), h)
	c := servertest.Dial(t, addr)

	c.Send("QUIT\r\n")
	c.ExpectPrefix("ERROR ")

	select {
	case <-h.closed:
	case <-time.After(servertest.Timeout):
		t.Fatal("Closed was not called")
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
