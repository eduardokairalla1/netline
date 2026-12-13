package state_test

import (
	"testing"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/state"
)

func TestUser(t *testing.T) {
	c := &conn{}
	u := state.NewUser(c, "10.0.0.1")
	u.Username = "edu"

	st := state.New()
	if err := st.ClaimNick(u, "edu"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}

	if got := u.Prefix(); got != "edu!edu@10.0.0.1" {
		t.Fatalf("Prefix() = %q", got)
	}
	if got := u.Host(); got != "10.0.0.1" {
		t.Fatalf("Host() = %q", got)
	}

	u.Send(irc.Message{Command: "PING", Params: []string{"x"}})
	if len(c.sent) != 1 || c.sent[0].Command != "PING" {
		t.Fatalf("Send did not reach the conn: %v", c.sent)
	}
}

func TestIdle(t *testing.T) {
	st := state.New()
	u := newUser()
	st.Register(u)

	if u.SignOn().IsZero() || u.Idle() < 0 {
		t.Fatal("sign-on time not set")
	}

	time.Sleep(20 * time.Millisecond)
	before := u.Idle()
	u.MarkMessage()
	if after := u.Idle(); after >= before {
		t.Errorf("Idle after a message = %v, want < %v", after, before)
	}
}
