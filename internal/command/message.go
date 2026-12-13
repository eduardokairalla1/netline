package command

import (
	"strings"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// handlePrivmsg handles PRIVMSG <target>{,<target>} :<text>.
func (s *session) handlePrivmsg(msg irc.Message) {
	switch {
	case len(msg.Params) == 0:
		s.reply(irc.ErrNoRecipient, "No recipient given (PRIVMSG)")
	case len(msg.Params) == 1 || msg.Params[1] == "":
		s.reply(irc.ErrNoTextToSend, "No text to send")
	default:
		s.user.MarkMessage()
		s.deliver(msg, true)
	}
}

// handleNotice handles NOTICE. Errors are never replied to a NOTICE.
func (s *session) handleNotice(msg irc.Message) {
	if len(msg.Params) < 2 || msg.Params[1] == "" {
		return
	}
	s.user.MarkMessage()
	s.deliver(msg, false)
}

// deliver sends msg's text to each target: a channel or a nickname.
func (s *session) deliver(msg irc.Message, replyErrors bool) {
	text := msg.Params[1]

	for target := range strings.SplitSeq(msg.Params[0], ",") {
		errNumeric, errText := s.deliverTo(msg.Command, target, text)
		if errNumeric != "" && replyErrors {
			s.reply(errNumeric, target, errText)
		}
	}
}

// deliverTo sends text to one target. It returns an error reply, if any.
func (s *session) deliverTo(
	command, target, text string,
) (errNumeric, errText string) {
	// channel: send to every member but the sender
	if strings.HasPrefix(target, "#") {
		ch := s.h.state.Channel(target)
		if ch == nil {
			return irc.ErrNoSuchNick, "No such nick/channel"
		}
		if !ch.Has(s.user) {
			return irc.ErrCannotSendToChan, "Cannot send to channel"
		}

		out := s.from(command, ch.Name(), text)
		for _, m := range ch.Members() {
			if m != s.user {
				m.Send(out)
			}
		}
		return "", ""
	}

	// nickname
	u := s.h.state.User(target)
	if u == nil {
		return irc.ErrNoSuchNick, "No such nick/channel"
	}
	u.Send(s.from(command, u.Nick(), text))
	return "", ""
}
