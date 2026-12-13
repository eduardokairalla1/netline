package command_test

import (
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
)

func TestMotd(t *testing.T) {
	cfg := config.Default()
	cfg.Server.MOTD = "Welcome!\n\n" + strings.Repeat("x", 600) + "\n"
	addr, _ := startServer(t, cfg)
	c := servertest.Dial(t, addr)

	c.Send("NICK edu\r\nUSER edu 0 * :E\r\n")
	skipUntil(c, ":netline 005 ")

	c.Expect(":netline 375 edu :- netline Message of the day - \r\n")
	c.Expect(":netline 372 edu :- Welcome!\r\n")
	c.Expect(":netline 372 edu :- \r\n")

	// long lines are cut to fit
	line := c.ExpectPrefix(":netline 372 edu :- xxx")
	if len(line) != 512 {
		t.Errorf("long MOTD line is %d bytes, want 512", len(line))
	}
	c.Expect(":netline 376 edu :End of /MOTD command.\r\n")

	// the MOTD command sends it again
	c.Send("MOTD\r\n")
	c.ExpectPrefix(":netline 375 ")
}

func TestMotdMissing(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := connect(t, addr, "edu") // register expects the 422

	c.Send("MOTD\r\n")
	c.Expect(":netline 422 edu :MOTD File is missing\r\n")
}
