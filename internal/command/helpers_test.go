package command_test

import (
	"testing"

	"github.com/eduardokairalla1/netline/internal/command"
	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
	"github.com/eduardokairalla1/netline/internal/state"
)

// startServer runs a server with the IRC commands on a random port.
func startServer(
	t *testing.T, cfg config.Config,
) (addr string, shutdown func()) {
	t.Helper()
	return servertest.Start(t, cfg, command.New(cfg, state.New()))
}

// register sends NICK and USER and reads the welcome burst.
func register(c *servertest.Conn, nick string) {
	c.Send("NICK " + nick + "\r\nUSER " + nick + " 0 * :Test User\r\n")
	for _, numeric := range []string{"001", "002", "003", "004", "005", "422"} {
		c.ExpectPrefix(":netline " + numeric + " " + nick + " ")
	}
}
