package state_test

import (
	"errors"
	"testing"

	"github.com/eduardokairalla1/netline/internal/state"
)

// newNamedUser returns a registered user with a nickname.
func newNamedUser(t *testing.T, st *state.State, nick string) *state.User {
	t.Helper()

	u := newUser()
	if err := st.ClaimNick(u, nick); err != nil {
		t.Fatalf("ClaimNick(%q): %v", nick, err)
	}
	st.Register(u)
	return u
}

// nicks returns the users' nicknames.
func nicks(users []*state.User) []string {
	out := make([]string, len(users))
	for i, u := range users {
		out[i] = u.Nick()
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestJoin(t *testing.T) {
	st := state.New()
	bob := newNamedUser(t, st, "bob")
	alice := newNamedUser(t, st, "alice")

	ch, joined := st.Join(bob, "#Go")
	if !joined || ch.Name() != "#Go" {
		t.Fatalf("Join = %q, %v; want #Go, true", ch.Name(), joined)
	}

	// names are case-insensitive and keep the first spelling
	if ch2, joined := st.Join(alice, "#go"); !joined || ch2 != ch {
		t.Fatal("second join did not reuse the channel")
	}

	// joining twice does nothing
	if _, joined := st.Join(alice, "#GO"); joined {
		t.Error("joined twice")
	}

	if got := nicks(ch.Members()); !equal(got, []string{"alice", "bob"}) {
		t.Errorf("Members = %v, want [alice bob]", got)
	}
	if !ch.Has(alice) || st.Channel("#GO") != ch {
		t.Error("Has or Channel failed")
	}
}

func TestPart(t *testing.T) {
	st := state.New()
	alice := newNamedUser(t, st, "alice")
	bob := newNamedUser(t, st, "bob")
	st.Join(alice, "#go")
	st.Join(bob, "#go")

	// members are returned with the leaving user
	_, members, err := st.Part(alice, "#GO")
	if err != nil || !equal(nicks(members), []string{"alice", "bob"}) {
		t.Fatalf("Part = %v, %v; want [alice bob], nil", nicks(members), err)
	}

	if _, _, err := st.Part(
		alice,
		"#go",
	); !errors.Is(
		err,
		state.ErrNotOnChannel,
	) {
		t.Errorf("Part again: err = %v, want ErrNotOnChannel", err)
	}

	// the last member leaving deletes the channel
	if _, _, err := st.Part(bob, "#go"); err != nil {
		t.Fatalf("Part: %v", err)
	}
	if st.Channel("#go") != nil {
		t.Error("empty channel was not deleted")
	}
	if _, _, err := st.Part(
		bob,
		"#go",
	); !errors.Is(
		err,
		state.ErrNoSuchChannel,
	) {
		t.Errorf("Part: err = %v, want ErrNoSuchChannel", err)
	}
}

func TestTopic(t *testing.T) {
	st := state.New()
	alice := newNamedUser(t, st, "alice")
	bob := newNamedUser(t, st, "bob")
	ch, _ := st.Join(alice, "#go")

	if ch.Topic().Text != "" {
		t.Error("new channel has a topic")
	}
	if err := ch.SetTopic(bob, "x"); !errors.Is(err, state.ErrNotOnChannel) {
		t.Errorf("SetTopic by non-member: err = %v", err)
	}
	if err := ch.SetTopic(alice, "gophers"); err != nil {
		t.Fatalf("SetTopic: %v", err)
	}

	topic := ch.Topic()
	if topic.Text != "gophers" || topic.SetBy != "alice" ||
		topic.SetAt.IsZero() {
		t.Errorf("Topic = %+v", topic)
	}
}

func TestPeers(t *testing.T) {
	st := state.New()
	alice := newNamedUser(t, st, "alice")
	bob := newNamedUser(t, st, "bob")
	carol := newNamedUser(t, st, "carol")
	newNamedUser(t, st, "dave") // shares no channel

	st.Join(alice, "#a")
	st.Join(alice, "#b")
	st.Join(bob, "#a")
	st.Join(bob, "#b") // counted once
	st.Join(carol, "#b")

	got := map[string]bool{}
	for _, u := range st.Peers(alice) {
		got[u.Nick()] = true
	}
	if len(got) != 2 || !got["bob"] || !got["carol"] {
		t.Errorf("Peers = %v, want bob and carol", got)
	}
}

func TestRemoveUserLeavesChannels(t *testing.T) {
	st := state.New()
	alice := newNamedUser(t, st, "alice")
	bob := newNamedUser(t, st, "bob")
	st.Join(alice, "#solo")
	st.Join(alice, "#go")
	st.Join(bob, "#go")

	peers := st.RemoveUser(alice)
	if !equal(nicks(peers), []string{"bob"}) {
		t.Errorf("RemoveUser peers = %v, want [bob]", nicks(peers))
	}
	if st.Channel("#solo") != nil {
		t.Error("empty channel was not deleted")
	}
	if ch := st.Channel("#go"); ch == nil || ch.Has(alice) {
		t.Error("alice is still on #go")
	}
}

func TestUserLookup(t *testing.T) {
	st := state.New()
	alice := newNamedUser(t, st, "alice")

	if st.User("ALICE") != alice || st.User("bob") != nil {
		t.Error("User lookup failed")
	}

	// users are hidden until they register
	pending := newUser()
	if err := st.ClaimNick(pending, "pending"); err != nil {
		t.Fatalf("ClaimNick: %v", err)
	}
	if st.User("pending") != nil {
		t.Error("unregistered user is visible")
	}
}

func TestChannels(t *testing.T) {
	st := state.New()
	alice := newNamedUser(t, st, "alice")
	bob := newNamedUser(t, st, "bob")
	st.Join(alice, "#b")
	st.Join(alice, "#A")
	st.Join(bob, "#c")
	st.Join(bob, "#b")

	names := func(channels []*state.Channel) []string {
		out := make([]string, len(channels))
		for i, ch := range channels {
			out[i] = ch.Name()
		}
		return out
	}

	if got := names(st.Channels()); !equal(got, []string{"#A", "#b", "#c"}) {
		t.Errorf("Channels = %v", got)
	}
	if got := names(st.ChannelsOf(alice)); !equal(got, []string{"#A", "#b"}) {
		t.Errorf("ChannelsOf = %v", got)
	}
	if got := st.Channel("#b").Count(); got != 2 {
		t.Errorf("Count = %d, want 2", got)
	}
}
