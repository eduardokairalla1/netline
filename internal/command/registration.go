package command

import (
	"errors"
	"strconv"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/state"
	"github.com/eduardokairalla1/netline/internal/version"
)

// handleNick handles NICK <nickname>.
func (s *session) handleNick(msg irc.Message) {
	if len(msg.Params) == 0 || msg.Params[0] == "" {
		s.reply(irc.ErrNoNicknameGiven, "No nickname given")
		return
	}

	nick := msg.Params[0]
	if !irc.IsValidNick(nick) {
		s.reply(irc.ErrErroneousNickname, nick, "Erroneous nickname")
		return
	}

	oldPrefix := s.user.Prefix()
	if err := s.h.state.ClaimNick(s.user, nick); err != nil {
		if errors.Is(err, state.ErrNickInUse) {
			s.reply(
				irc.ErrNicknameInUse, nick, "Nickname is already in use",
			)
		}
		return
	}

	// registered: confirm the change
	if s.registered {
		s.user.Send(irc.Message{
			Prefix:  oldPrefix,
			Command: "NICK",
			Params:  []string{nick},
		})
		return
	}

	s.tryRegister()
}

// handleUser handles USER <username> <mode> <unused> :<realname>.
func (s *session) handleUser(msg irc.Message) {
	if s.registered || s.user.Username != "" {
		s.reply(irc.ErrAlreadyRegistered, "You may not reregister")
		return
	}

	user := msg.Params[0]
	if !irc.IsValidUser(user) {
		s.reply(irc.ErrInvalidUsername, "Your username is invalid")
		return
	}

	s.user.Username = user
	s.user.Realname = msg.Params[3]

	s.tryRegister()
}

// tryRegister registers the client once it has sent NICK and USER.
func (s *session) tryRegister() {
	if s.registered || s.user.Nick() == "" || s.user.Username == "" {
		return
	}

	s.registered = true
	s.welcome()
}

// welcome sends the registration replies (001-005, 422).
func (s *session) welcome() {
	name, ver := s.h.cfg.Server.Name, version.String()

	s.reply(irc.RplWelcome,
		"Welcome to the Netline IRC Network "+s.user.Prefix())
	s.reply(irc.RplYourHost, "Your host is "+name+", running version "+ver)
	s.reply(irc.RplCreated,
		"This server was created "+s.h.created.Format(time.RFC1123))

	// modes i, n and t are advertised but not implemented yet
	s.reply(irc.RplMyInfo, name, ver, "i", "nt")

	s.reply(irc.RplISupport,
		"CASEMAPPING=ascii",
		"CHANTYPES=#",
		"NICKLEN="+strconv.Itoa(irc.MaxNickLength),
		"USERLEN="+strconv.Itoa(irc.MaxUserLength),
		"are supported by this server")

	// MOTD is not implemented yet
	s.reply(irc.ErrNoMotd, "MOTD File is missing")
}
