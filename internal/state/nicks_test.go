package state_test

import (
	"errors"
	"testing"

	"github.com/eduardokairalla1/netline/internal/state"
)

func TestClaimNick(t *testing.T) {
	st := state.New()
	alice := newUser()

	if err := st.ClaimNick(alice, "alice"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}
	if got := alice.Nick(); got != "alice" {
		t.Fatalf("Nick() = %q, want alice", got)
	}
}

func TestClaimNickInUse(t *testing.T) {
	st := state.New()
	alice, bob := newUser(), newUser()

	if err := st.ClaimNick(alice, "alice"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}

	// case-insensitive
	err := st.ClaimNick(bob, "ALICE")
	if !errors.Is(err, state.ErrNickInUse) {
		t.Fatalf("ClaimNick = %v, want ErrNickInUse", err)
	}
	if bob.Nick() != "" {
		t.Fatalf("bob got a nick: %q", bob.Nick())
	}
}

func TestClaimNickCaseChange(t *testing.T) {
	st := state.New()
	alice := newUser()

	if err := st.ClaimNick(alice, "alice"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}
	if err := st.ClaimNick(alice, "Alice"); err != nil {
		t.Fatalf("case change: %v", err)
	}
	if got := alice.Nick(); got != "Alice" {
		t.Fatalf("Nick() = %q, want Alice", got)
	}
}

func TestNickChangeReleasesOldNick(t *testing.T) {
	st := state.New()
	alice, bob := newUser(), newUser()

	if err := st.ClaimNick(alice, "alice"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}
	if err := st.ClaimNick(alice, "alice2"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}
	if err := st.ClaimNick(bob, "alice"); err != nil {
		t.Fatalf("old nick not released: %v", err)
	}
}
