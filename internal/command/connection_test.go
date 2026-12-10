package command_test

import (
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
)

func TestPing(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("PING :hello there\r\n")
	c.Expect(":netline PONG netline :hello there\r\n")

	c.Send("PING\r\n")
	c.Expect(":netline 409 * :No origin specified\r\n")
}

func TestQuit(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)
	register(c, "edu")

	c.Send("QUIT :bye bye\r\n")
	c.Expect("ERROR :Closing Link: 127.0.0.1 (Quit: bye bye)\r\n")
	c.ExpectEOF()
}

func TestQuitBeforeRegistration(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("QUIT\r\n")
	c.Expect("ERROR :Closing Link: 127.0.0.1 (Client Quit)\r\n")
	c.ExpectEOF()
}
