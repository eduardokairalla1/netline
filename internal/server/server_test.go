package server_test

import (
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/server"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
)

// echoHandler echoes every message.
type echoHandler struct{}

func (echoHandler) Connect(c *server.Client) server.Session {
	return &echoSession{c: c}
}

type echoSession struct {
	c *server.Client
}

func (s *echoSession) Handle(msg irc.Message) {
	s.c.Send(msg)
}

func (s *echoSession) Closed() {}

// start runs an echo server and connects to it.
func start(
	t *testing.T, cfg config.Config,
) (c *servertest.Conn, shutdown func()) {
	t.Helper()

	addr, shutdown := servertest.Start(t, cfg, echoHandler{})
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

func TestShutdownClosesClients(t *testing.T) {
	c, shutdown := start(t, config.Default())

	// make sure the client is being served before shutting down
	c.Send("PING x\r\n")
	c.Expect("PING x\r\n")

	shutdown()
	c.ExpectEOF()
}
