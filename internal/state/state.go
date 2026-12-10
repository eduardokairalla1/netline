// Package state holds the shared server state: users and their nicknames.
package state

import (
	"sync"
)

// State is the shared server state.
type State struct {
	mu    sync.Mutex
	nicks map[string]*User // folded nick -> user
}

// New returns an empty state.
func New() *State {
	return &State{
		nicks: make(map[string]*User),
	}
}

// RemoveUser releases u's nickname.
func (s *State) RemoveUser(u *User) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.releaseNick(u)
}
