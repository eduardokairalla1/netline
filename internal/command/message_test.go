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
