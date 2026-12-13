package command_test

import (
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
)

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
