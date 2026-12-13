// Package state holds the shared server state: users, nicks and channels.
package state

import (
	"sync"
	"time"
)

// State is the shared server state.
//
// Lock order: State.mu, then Channel.mu, then User.mu.
type State struct {
	mu       sync.Mutex
	nicks    map[string]*User    // folded nick -> user
	channels map[string]*Channel // folded name -> channel
}

// New returns an empty state.
func New() *State {
	return &State{
		nicks:    make(map[string]*User),
		channels: make(map[string]*Channel),
	}
}

// Register makes u visible to other users. Set Username and Realname
// before calling it: they must not change afterwards.
func (s *State) Register(u *User) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u.registered = true
	u.signOn = time.Now()
}

// RemoveUser releases u's nickname and channels. It returns the users who
// shared a channel with u.
func (s *State) RemoveUser(u *User) []*User {
	s.mu.Lock()
	defer s.mu.Unlock()

	peers := s.peers(u)
	for ch := range u.channels {
		s.leave(u, ch)
	}
	s.releaseNick(u)

	return peers
}
