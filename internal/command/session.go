package command

import (
	"slices"
	"strings"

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

// splitReply returns numeric replies with params followed by items, split
// over as many lines as needed to fit the message length.
func (s *session) splitReply(
	code string, params, items []string,
) []irc.Message {
	head := ":" + s.h.cfg.Server.Name + " " + code + " " + s.nickOrStar() +
		" " + strings.Join(params, " ") + " :"
	room := irc.MaxMessageLength - len("\r\n") - len(head)

	var msgs []irc.Message
	for _, line := range chunk(items, room) {
		msgs = append(
			msgs,
			s.numeric(code, append(slices.Clone(params), line)...),
		)
	}
	return msgs
}

// nickOrStar returns the nickname, or "*" before NICK.
func (s *session) nickOrStar() string {
	if nick := s.user.Nick(); nick != "" {
		return nick
	}
	return "*"
}
