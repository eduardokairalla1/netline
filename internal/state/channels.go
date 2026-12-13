package state

import (
	"sort"
	"sync"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// Channel is a chat channel.
type Channel struct {
	name    string
	mu      sync.RWMutex
	topic   Topic
	members map[*User]struct{}
}

// Topic is a channel topic and who set it.
type Topic struct {
	Text  string
	SetBy string
	SetAt time.Time
}

// Name returns the channel name, as it was first joined.
func (c *Channel) Name() string {
	return c.name
}

// Topic returns the current topic. Text is "" if there is none.
func (c *Channel) Topic() Topic {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.topic
}

// SetTopic sets the topic. u must be a member.
func (c *Channel) SetTopic(u *User, text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.members[u]; !ok {
		return ErrNotOnChannel
	}

	c.topic = Topic{Text: text, SetBy: u.Nick(), SetAt: time.Now()}
	return nil
}

// Has reports whether u is a member.
func (c *Channel) Has(u *User) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	_, ok := c.members[u]
	return ok
}

// Members returns the members, sorted by nickname.
func (c *Channel) Members() []*User {
	c.mu.RLock()
	members := make([]*User, 0, len(c.members))
	for u := range c.members {
		members = append(members, u)
	}
	c.mu.RUnlock()

	sort.Slice(members, func(i, j int) bool {
		return irc.FoldNick(members[i].Nick()) < irc.FoldNick(members[j].Nick())
	})
	return members
}

// Channel returns the channel with the given name, or nil.
func (s *State) Channel(name string) *Channel {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.channels[irc.FoldChannel(name)]
}

// Channels returns every channel, sorted by name.
func (s *State) Channels() []*Channel {
	s.mu.Lock()
	channels := make([]*Channel, 0, len(s.channels))
	for _, ch := range s.channels {
		channels = append(channels, ch)
	}
	s.mu.Unlock()

	sortChannels(channels)
	return channels
}

// ChannelsOf returns the channels u is on, sorted by name.
func (s *State) ChannelsOf(u *User) []*Channel {
	s.mu.Lock()
	channels := make([]*Channel, 0, len(u.channels))
	for ch := range u.channels {
		channels = append(channels, ch)
	}
	s.mu.Unlock()

	sortChannels(channels)
	return channels
}

// sortChannels sorts channels by folded name.
func sortChannels(channels []*Channel) {
	sort.Slice(channels, func(i, j int) bool {
		return irc.FoldChannel(channels[i].name) <
			irc.FoldChannel(channels[j].name)
	})
}

// Count returns the number of members.
func (c *Channel) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.members)
}

// Join adds u to the channel, creating it if needed. joined is false if u
// was already a member.
func (s *State) Join(u *User, name string) (ch *Channel, joined bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// create the channel on first join
	folded := irc.FoldChannel(name)
	ch, ok := s.channels[folded]
	if !ok {
		ch = &Channel{name: name, members: make(map[*User]struct{})}
		s.channels[folded] = ch
	}

	// already a member: do nothing
	if _, ok := u.channels[ch]; ok {
		return ch, false
	}

	ch.mu.Lock()
	ch.members[u] = struct{}{}
	ch.mu.Unlock()
	u.channels[ch] = struct{}{}

	return ch, true
}

// Part removes u from the channel. It returns the members before u left,
// u included.
func (s *State) Part(u *User, name string) (*Channel, []*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch, ok := s.channels[irc.FoldChannel(name)]
	if !ok {
		return nil, nil, ErrNoSuchChannel
	}
	if _, ok := u.channels[ch]; !ok {
		return nil, nil, ErrNotOnChannel
	}

	members := ch.Members()
	s.leave(u, ch)

	return ch, members, nil
}

// Peers returns the users who share a channel with u, u excluded.
func (s *State) Peers(u *User) []*User {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.peers(u)
}

// peers returns the users who share a channel with u. Caller must hold s.mu.
func (s *State) peers(u *User) []*User {
	seen := map[*User]struct{}{u: {}}
	var peers []*User

	for ch := range u.channels {
		ch.mu.RLock()
		for m := range ch.members {
			if _, ok := seen[m]; !ok {
				seen[m] = struct{}{}
				peers = append(peers, m)
			}
		}
		ch.mu.RUnlock()
	}

	return peers
}

// leave removes u from ch and deletes ch once empty. Caller must hold s.mu.
func (s *State) leave(u *User, ch *Channel) {
	ch.mu.Lock()
	delete(ch.members, u)
	empty := len(ch.members) == 0
	ch.mu.Unlock()

	delete(u.channels, ch)
	if empty {
		delete(s.channels, irc.FoldChannel(ch.name))
	}
}
