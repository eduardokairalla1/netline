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

func TestWhois(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(bob, "bob", "#go")
	join(bob, "bob", "#Rust")

	alice.Send("WHOIS BOB\r\n")
	alice.Expect(":netline 311 alice bob bob 127.0.0.1 * :Test User\r\n")
	alice.Expect(":netline 319 alice bob :#go #Rust\r\n")
	alice.Expect(":netline 312 alice bob netline :Netline IRC server\r\n")
	alice.ExpectPrefix(":netline 317 alice bob 0 ")
	alice.Expect(":netline 318 alice BOB :End of /WHOIS list\r\n")

	// the nick is the last param; several nicks are allowed
	alice.Send("WHOIS netline nobody,alice\r\n")
	alice.Expect(":netline 401 alice nobody :No such nick/channel\r\n")
	alice.Expect(":netline 318 alice nobody :End of /WHOIS list\r\n")
	alice.ExpectPrefix(":netline 311 alice alice ")
	alice.ExpectPrefix(":netline 312 alice alice ") // no channels: no 319
	alice.ExpectPrefix(":netline 317 ")
	alice.ExpectPrefix(":netline 318 ")

	alice.Send("WHOIS\r\n")
	alice.Expect(":netline 431 alice :No nickname given\r\n")
}

func TestWhoisHidesUnregisteredUsers(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")

	pending := servertest.Dial(t, addr)
	pending.Send("NICK pending\r\nPING x\r\n")
	pending.ExpectPrefix(":netline PONG ")

	alice.Send("WHOIS pending\r\nPRIVMSG pending :hi\r\n")
	alice.Expect(":netline 401 alice pending :No such nick/channel\r\n")
	alice.ExpectPrefix(":netline 318 ")
	alice.Expect(":netline 401 alice pending :No such nick/channel\r\n")
}

func TestWho(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")
	join(bob, "bob", "#go")
	alice.ExpectPrefix(":bob!")

	alice.Send("WHO #GO\r\n")
	alice.Expect(":netline 352 alice #go alice 127.0.0.1 netline alice H " +
		":0 Test User\r\n")
	alice.Expect(":netline 352 alice #go bob 127.0.0.1 netline bob H " +
		":0 Test User\r\n")
	alice.Expect(":netline 315 alice #GO :End of /WHO list\r\n")

	alice.Send("WHO bob\r\n")
	alice.ExpectPrefix(":netline 352 alice * bob ")
	alice.Expect(":netline 315 alice bob :End of /WHO list\r\n")

	alice.Send("WHO nobody\r\nWHO\r\n")
	alice.Expect(":netline 315 alice nobody :End of /WHO list\r\n")
	alice.Expect(":netline 315 alice * :End of /WHO list\r\n")
}

func TestList(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")
	join(bob, "bob", "#go")
	alice.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")
	join(bob, "bob", "#rust")
	bob.Send("TOPIC #go :Gophers\r\n")
	bob.ExpectPrefix(":bob!")
	alice.ExpectPrefix(":bob!bob@127.0.0.1 TOPIC #go")

	alice.Send("LIST\r\n")
	alice.Expect(":netline 321 alice Channel :Users  Name\r\n")
	alice.Expect(":netline 322 alice #go 2 Gophers\r\n")
	alice.Expect(":netline 322 alice #rust 1 :\r\n")
	alice.Expect(":netline 323 alice :End of /LIST\r\n")

	alice.Send("LIST #rust,#nope\r\n")
	alice.ExpectPrefix(":netline 321 ")
	alice.ExpectPrefix(":netline 322 alice #rust ")
	alice.ExpectPrefix(":netline 323 ")
}

func TestIdleTime(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	connect(t, addr, "bob")

	// sending a message resets the idle time
	alice.Send("PRIVMSG bob :hi\r\nWHOIS alice\r\n")
	skipUntil(alice, ":netline 317 alice alice 0 ")
}
