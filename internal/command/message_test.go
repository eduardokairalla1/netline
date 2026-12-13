package command_test

import (
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
)

func TestPrivmsgToUser(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")

	alice.Send("PRIVMSG BOB :hi bob\r\n")
	bob.Expect(":alice!alice@127.0.0.1 PRIVMSG bob :hi bob\r\n")

	// CTCP passes through untouched
	alice.Send("PRIVMSG bob :\x01PING 123\x01\r\n")
	bob.Expect(":alice!alice@127.0.0.1 PRIVMSG bob :\x01PING 123\x01\r\n")
}

func TestPrivmsgToChannel(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")
	join(bob, "bob", "#go")
	alice.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")

	// the sender does not get its own message back
	alice.Send("PRIVMSG #GO :hello\r\nPING x\r\n")
	bob.Expect(":alice!alice@127.0.0.1 PRIVMSG #go hello\r\n")
	alice.Expect(":netline PONG netline x\r\n")
}

func TestPrivmsgMultipleTargets(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")

	alice.Send("PRIVMSG bob,nobody :hi\r\n")
	bob.Expect(":alice!alice@127.0.0.1 PRIVMSG bob hi\r\n")
	alice.Expect(":netline 401 alice nobody :No such nick/channel\r\n")
}

func TestPrivmsgErrors(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(bob, "bob", "#go")

	tests := []struct {
		line string
		want string
	}{
		{"PRIVMSG\r\n", ":netline 411 alice :No recipient given (PRIVMSG)\r\n"},
		{"PRIVMSG bob\r\n", ":netline 412 alice :No text to send\r\n"},
		{"PRIVMSG bob :\r\n", ":netline 412 alice :No text to send\r\n"},
		{
			"PRIVMSG nobody :hi\r\n",
			":netline 401 alice nobody :No such nick/channel\r\n",
		},
		{
			"PRIVMSG #nope :hi\r\n",
			":netline 401 alice #nope :No such nick/channel\r\n",
		},
		{
			"PRIVMSG #go :hi\r\n",
			":netline 404 alice #go :Cannot send to channel\r\n",
		},
	}

	for _, tt := range tests {
		alice.Send(tt.line)
		alice.Expect(tt.want)
	}
}

func TestNotice(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")

	alice.Send("NOTICE bob :heads up\r\n")
	bob.Expect(":alice!alice@127.0.0.1 NOTICE bob :heads up\r\n")

	// errors are never replied to a NOTICE
	alice.Send("NOTICE nobody :hi\r\nNOTICE\r\nNOTICE bob\r\nPING x\r\n")
	alice.Expect(":netline PONG netline x\r\n")
}

func TestNickChangeIsBroadcast(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")
	join(bob, "bob", "#go")
	alice.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")

	bob.Send("NICK robert\r\n")
	bob.Expect(":bob!bob@127.0.0.1 NICK robert\r\n")
	alice.Expect(":bob!bob@127.0.0.1 NICK robert\r\n")
}

func TestQuitIsBroadcast(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{"quit", "QUIT :bye\r\n", "Quit: bye"},
		{"quit without reason", "QUIT\r\n", "Client Quit"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, _ := startServer(t, config.Default())
			alice := connect(t, addr, "alice")
			bob := connect(t, addr, "bob")
			join(alice, "alice", "#go")
			join(bob, "bob", "#go")
			alice.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")

			bob.Send(tt.line)
			alice.Expect(":bob!bob@127.0.0.1 QUIT :" + tt.want + "\r\n")

			// bob left the channel
			alice.Send("NAMES #go\r\n")
			alice.Expect(":netline 353 alice = #go alice\r\n")
		})
	}
}

func TestDroppedConnectionIsBroadcast(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	alice := connect(t, addr, "alice")
	bob := connect(t, addr, "bob")
	join(alice, "alice", "#go")
	join(bob, "bob", "#go")
	alice.ExpectPrefix(":bob!bob@127.0.0.1 JOIN #go")

	bob.Close()
	alice.Expect(":bob!bob@127.0.0.1 QUIT :Connection closed\r\n")
}
