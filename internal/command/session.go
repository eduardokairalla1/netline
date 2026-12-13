package command

import (
	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/server"
	"github.com/eduardokairalla1/netline/internal/state"
)

// session is the protocol state of one client.
type session struct {
	h              *Handler
	client         *server.Client
	user           *state.User
	capNegotiating bool
	registered     bool
}

// Handle handles a single message from the client.
func (s *session) Handle(msg irc.Message) {
	cmd, ok := commands[msg.Command]

	switch {
	// not registered yet
	case !s.registered && (!ok || !cmd.beforeRegistration):
		s.reply(irc.ErrNotRegistered, "You have not registered")

	// unknown command
	case !ok:
		s.reply(irc.ErrUnknownCommand, msg.Command, "Unknown command")

	// not enough parameters
	case len(msg.Params) < cmd.minParams:
		s.reply(irc.ErrNeedMoreParams, msg.Command, "Not enough parameters")

	default:
		cmd.handle(s, msg)
	}
}

// Closed releases the user's state and tells its peers it quit.
func (s *session) Closed(reason string) {
	quit := s.from("QUIT", reason)
	s.sendTo(s.h.state.RemoveUser(s.user), quit)
}

// reply sends a numeric reply.
func (s *session) reply(code string, params ...string) {
	s.user.Send(s.numeric(code, params...))
}

// numeric returns a numeric reply, with the user's nick as first param.
func (s *session) numeric(code string, params ...string) irc.Message {
	return irc.Message{
		Prefix:  s.h.cfg.Server.Name,
		Command: code,
		Params:  append([]string{s.nickOrStar()}, params...),
	}
}

// from returns a message sent by the user.
func (s *session) from(command string, params ...string) irc.Message {
	return irc.Message{
		Prefix:  s.user.Prefix(),
		Command: command,
		Params:  params,
	}
}

// sendTo sends msg to each user.
func (s *session) sendTo(users []*state.User, msg irc.Message) {
	for _, u := range users {
		u.Send(msg)
	}
}

// nickOrStar returns the nickname, or "*" before NICK.
func (s *session) nickOrStar() string {
	if nick := s.user.Nick(); nick != "" {
		return nick
	}
	return "*"
}
