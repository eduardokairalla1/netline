package state

import "github.com/eduardokairalla1/netline/internal/irc"

// ClaimNick sets u's nickname if no other user has it.
func (s *State) ClaimNick(u *User, nick string) error {
	folded := irc.FoldNick(nick)

	s.mu.Lock()
	defer s.mu.Unlock()

	// another user has the nickname: return an error
	if owner, ok := s.nicks[folded]; ok && owner != u {
		return ErrNickInUse
	}

	// release the old nickname, if any, and claim the new one
	s.releaseNick(u)
	s.nicks[folded] = u
	u.setNick(nick)

	return nil
}

// User returns the registered user with the given nickname, or nil.
func (s *State) User(nick string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()

	u := s.nicks[irc.FoldNick(nick)]
	if u == nil || !u.registered {
		return nil
	}
	return u
}

// releaseNick frees u's nickname. Caller must hold s.mu.
func (s *State) releaseNick(u *User) {
	nick := u.Nick()
	if nick == "" {
		return
	}

	folded := irc.FoldNick(nick)
	if s.nicks[folded] == u {
		delete(s.nicks, folded)
	}
}
