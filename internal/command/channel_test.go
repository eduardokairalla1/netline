package command_test

import (
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
)

// connect registers a new client with the given nick.
func connect(t *testing.T, addr, nick string) *servertest.Conn {
	t.Helper()

	c := servertest.Dial(t, addr)
	register(c, nick)
	return c
}

// join joins a channel and reads the JOIN and NAMES replies.
func join(c *servertest.Conn, nick, channel string) {
	c.Send("JOIN " + channel + "\r\n")
	c.ExpectPrefix(":" + nick + "!" + nick + "@127.0.0.1 JOIN " + channel)
	c.ExpectPrefix(":netline 353 " + nick + " = " + channel + " ")
	c.ExpectPrefix(":netline 366 " + nick + " " + channel + " ")
}

// skipUntil reads lines until one starts with prefix.
func skipUntil(c *servertest.Conn, prefix string) {
	for line := ""; !strings.HasPrefix(line, prefix); {
		line = c.ExpectPrefix(":")
	}
}

func TestJoin(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")

	alice.Send("JOIN #Go\r\n")
	alice.Expect(":alice!alice@127.0.0.1 JOIN #Go\r\n")
	alice.Expect(":netline 353 alice = #Go alice\r\n")
	alice.Expect(":netline 366 alice #Go :End of /NAMES list\r\n")

	// the channel keeps its first spelling
	bob.Send("JOIN #go\r\n")
	bob.Expect(":bob!bob@127.0.0.1 JOIN #Go\r\n")
	bob.Expect(":netline 353 bob = #Go :alice bob\r\n")
	bob.Expect(":netline 366 bob #Go :End of /NAMES list\r\n")
	alice.Expect(":bob!bob@127.0.0.1 JOIN #Go\r\n")

	// joining again does nothing
	bob.Send("JOIN #GO\r\nPING x\r\n")
	bob.Expect(":netline PONG netline x\r\n")
}

func TestJoinErrors(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := connect(t, addr, "alice")

	c.Send("JOIN go,#ok\r\n")
	c.Expect(":netline 403 alice go :No such channel\r\n")
	c.ExpectPrefix(":alice!alice@127.0.0.1 JOIN #ok")

	c.Send("JOIN\r\n")
	c.ExpectPrefix(":netline 353 ")
	c.ExpectPrefix(":netline 366 ")
	c.Expect(":netline 461 alice JOIN :Not enough parameters\r\n")
}

func TestJoinBeforeRegistration(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("JOIN #go\r\n")
	c.Expect(":netline 451 * :You have not registered\r\n")
}

func TestPart(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")
	join(bob, "bob", "#go")
	alice.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")

	bob.Send("PART #GO :see you\r\n")
	bob.Expect(":bob!bob@127.0.0.1 PART #go :see you\r\n")
	alice.Expect(":bob!bob@127.0.0.1 PART #go :see you\r\n")

	alice.Send("PART #go\r\n")
	alice.Expect(":alice!alice@127.0.0.1 PART #go\r\n")
}

func TestPartErrors(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")

	bob.Send("PART #nope,#go\r\n")
	bob.Expect(":netline 403 bob #nope :No such channel\r\n")
	bob.Expect(":netline 442 bob #go :You're not on that channel\r\n")
}

func TestNames(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	join(alice, "alice", "#go")

	alice.Send("NAMES #go,#nope\r\n")
	alice.Expect(":netline 353 alice = #go alice\r\n")
	alice.Expect(":netline 366 alice #go :End of /NAMES list\r\n")
	alice.Expect(":netline 366 alice #nope :End of /NAMES list\r\n")

	alice.Send("NAMES\r\n")
	alice.Expect(":netline 366 alice * :End of /NAMES list\r\n")
}

func TestNamesSplitsLongLists(t *testing.T) {
	addr, _ := startServer(t, config.Default())

	// 20 members with 30-byte nicks do not fit in one line
	var conns []*servertest.Conn
	for i := range 20 {
		nick := strings.Repeat("n", 28) + string(rune('a'+i/10)) +
			string(rune('a'+i%10))
		c := servertest.Dial(t, addr)
		c.Send("NICK " + nick + "\r\nUSER u 0 * :U\r\nJOIN #big\r\n")

		skipUntil(c, ":"+nick+"!") // skip the welcome burst
		conns = append(conns, c)
	}

	c := connect(t, addr, "reader")
	c.Send("NAMES #big\r\n")

	seen := 0
	for {
		line := c.ExpectPrefix(":netline ")
		if strings.HasPrefix(line, ":netline 366 ") {
			break
		}
		if len(line) > 512 {
			t.Fatalf("line is %d bytes: %q", len(line), line)
		}
		_, nicks, _ := strings.Cut(line, " :")
		seen += len(strings.Fields(nicks))
	}
	if seen != 20 {
		t.Errorf("got %d nicks, want 20", seen)
	}
	_ = conns // keep the members connected
}

func TestNamesLargerThanSendQueue(t *testing.T) {
	cfg := config.Default()
	cfg.Limits.SendQueue = 1024
	addr, _ := startServer(t, cfg)

	// about 1.5 KB of NAMES replies for a 1 KB send queue
	for i := range 50 {
		nick := strings.Repeat("n", 28) + string(rune('a'+i/26)) +
			string(rune('a'+i%26))
		c := servertest.Dial(t, addr)
		c.Send("NICK " + nick + "\r\nUSER u 0 * :U\r\nJOIN #big\r\n")
		skipUntil(c, ":"+nick+"!")
	}

	c := connect(t, addr, "reader")
	c.Send("NAMES #big\r\n")
	skipUntil(c, ":netline 366 ")

	// still connected
	c.Send("PING x\r\n")
	c.Expect(":netline PONG netline x\r\n")
}

func TestTopic(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")

	alice.Send("TOPIC #go\r\n")
	alice.Expect(":netline 331 alice #go :No topic is set\r\n")

	alice.Send("TOPIC #go :Gophers only\r\n")
	alice.Expect(":alice!alice@127.0.0.1 TOPIC #go :Gophers only\r\n")

	// non-members can read the topic but not set it
	bob.Send("TOPIC #go\r\n")
	bob.Expect(":netline 332 bob #go :Gophers only\r\n")
	bob.ExpectPrefix(":netline 333 bob #go alice ")

	bob.Send("TOPIC #go :mine\r\n")
	bob.Expect(":netline 442 bob #go :You're not on that channel\r\n")

	bob.Send("TOPIC #nope\r\n")
	bob.Expect(":netline 403 bob #nope :No such channel\r\n")

	// joining shows the topic
	bob.Send("JOIN #go\r\n")
	bob.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")
	bob.Expect(":netline 332 bob #go :Gophers only\r\n")
	bob.ExpectPrefix(":netline 333 bob #go alice ")
	bob.ExpectPrefix(":netline 353 ")
	bob.ExpectPrefix(":netline 366 ")
	alice.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")

	// an empty topic clears it
	alice.Send("TOPIC #go :\r\n")
	alice.Expect(":alice!alice@127.0.0.1 TOPIC #go :\r\n")
	bob.Expect(":alice!alice@127.0.0.1 TOPIC #go :\r\n")
}

func TestTopicTooLong(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := connect(t, addr, "alice")
	join(c, "alice", "#go")

	c.Send("TOPIC #go :" + strings.Repeat("a", 400) + "\r\n")
	c.Expect(":alice!alice@127.0.0.1 TOPIC #go " +
		strings.Repeat("a", 390) + "\r\n")
}
