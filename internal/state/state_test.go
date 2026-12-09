package state_test

import (
	"testing"

	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/state"
)

// conn records sent messages.
type conn struct{ sent []irc.Message }

func (c *conn) Send(msg irc.Message) { c.sent = append(c.sent, msg) }

func newUser() *state.User {
	return state.NewUser(&conn{}, "127.0.0.1")
}

func TestRemoveUserReleasesNick(t *testing.T) {
	st := state.New()
	alice, bob := newUser(), newUser()

	if err := st.ClaimNick(alice, "alice"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}
	st.RemoveUser(alice)

	if err := st.ClaimNick(bob, "alice"); err != nil {
		t.Fatalf("nick not released: %v", err)
	}

	// removing a user without a nick is a no-op
	st.RemoveUser(newUser())
}
