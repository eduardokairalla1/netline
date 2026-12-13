package command

import (
	"slices"

	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/state"
)

// handleWho handles WHO <channel|nick>.
func (s *session) handleWho(msg irc.Message) {
	mask := "*"
	if len(msg.Params) > 0 && msg.Params[0] != "" {
		mask = msg.Params[0]
	}

	// build the reply messages
	var msgs []irc.Message

	// it's a channel: send all members
	if ch := s.h.state.Channel(mask); ch != nil {
		for _, m := range ch.Members() {
			msgs = append(msgs, s.whoReply(ch.Name(), m))
		}

		// it's not a channel: try a nick
	} else if u := s.h.state.User(mask); u != nil {
		msgs = append(msgs, s.whoReply("*", u))
	}
	msgs = append(msgs, s.numeric(irc.RplEndOfWho, mask, "End of /WHO list"))

	s.client.SendBatch(slices.Values(msgs))
}

// whoReply returns the 352 reply for u.
func (s *session) whoReply(channel string, u *state.User) irc.Message {
	return s.numeric(irc.RplWhoReply,
		channel, u.Username, u.Host(), s.h.cfg.Server.Name, u.Nick(),
		"H", "0 "+u.Realname)
}
