package command

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/state"
)

// handleJoin handles JOIN <channel>{,<channel>}.
func (s *session) handleJoin(msg irc.Message) {
	for name := range strings.SplitSeq(msg.Params[0], ",") {
		if !irc.IsValidChannel(name) {
			s.reply(irc.ErrNoSuchChannel, name, "No such channel")
			continue
		}

		ch, joined := s.h.state.Join(s.user, name)
		if !joined {
			continue
		}

		// announce the join to everyone, the user included
		s.sendTo(ch.Members(), s.from("JOIN", ch.Name()))
		if ch.Topic().Text != "" {
			s.sendTopic(ch)
		}
		s.sendNames(ch)
	}
}

// handlePart handles PART <channel>{,<channel>} [:<reason>].
func (s *session) handlePart(msg irc.Message) {
	params := []string{""}
	if len(msg.Params) > 1 && msg.Params[1] != "" {
		params = append(params, msg.Params[1])
	}

	for name := range strings.SplitSeq(msg.Params[0], ",") {
		ch, members, err := s.h.state.Part(s.user, name)
		switch {
		case errors.Is(err, state.ErrNoSuchChannel):
			s.reply(irc.ErrNoSuchChannel, name, "No such channel")
		case errors.Is(err, state.ErrNotOnChannel):
			s.reply(irc.ErrNotOnChannel, name, "You're not on that channel")
		default:
			params[0] = ch.Name()
			s.sendTo(members, s.from("PART", params...))
		}
	}
}

// handleNames handles NAMES [<channel>{,<channel>}].
func (s *session) handleNames(msg irc.Message) {
	// listing every channel is not supported
	if len(msg.Params) == 0 {
		s.reply(irc.RplEndOfNames, "*", "End of /NAMES list")
		return
	}

	for name := range strings.SplitSeq(msg.Params[0], ",") {
		if ch := s.h.state.Channel(name); ch != nil {
			s.sendNames(ch)
			continue
		}
		s.reply(irc.RplEndOfNames, name, "End of /NAMES list")
	}
}

// handleTopic handles TOPIC <channel> [:<topic>].
func (s *session) handleTopic(msg irc.Message) {
	name := msg.Params[0]
	ch := s.h.state.Channel(name)
	if ch == nil {
		s.reply(irc.ErrNoSuchChannel, name, "No such channel")
		return
	}

	// no topic given: show the current one
	if len(msg.Params) == 1 {
		s.sendTopic(ch)
		return
	}

	text := truncate(msg.Params[1], irc.MaxTopicLength)
	if err := ch.SetTopic(s.user, text); err != nil {
		s.reply(irc.ErrNotOnChannel, ch.Name(), "You're not on that channel")
		return
	}

	s.sendTo(ch.Members(), s.from("TOPIC", ch.Name(), text))
}

// sendTopic sends the topic (332, 333) or RPL_NOTOPIC (331).
func (s *session) sendTopic(ch *state.Channel) {
	topic := ch.Topic()
	if topic.Text == "" {
		s.reply(irc.RplNoTopic, ch.Name(), "No topic is set")
		return
	}

	s.reply(irc.RplTopic, ch.Name(), topic.Text)
	s.reply(irc.RplTopicWhoTime, ch.Name(), topic.SetBy,
		strconv.FormatInt(topic.SetAt.Unix(), 10))
}

// sendNames sends the member list (353), split to fit, and 366.
func (s *session) sendNames(ch *state.Channel) {
	members := ch.Members()
	nicks := make([]string, len(members))
	for i, m := range members {
		nicks[i] = m.Nick()
	}

	// room left for nicks in ":server 353 nick = #channel :...\r\n"
	head := ":" + s.h.cfg.Server.Name + " " + irc.RplNamReply + " " +
		s.nickOrStar() + " = " + ch.Name() + " :"
	room := irc.MaxMessageLength - len("\r\n") - len(head)

	// send gradually: big channels would overflow the send queue
	s.client.SendBatch(func(yield func(irc.Message) bool) {
		for _, line := range chunk(nicks, room) {
			if !yield(s.numeric(irc.RplNamReply, "=", ch.Name(), line)) {
				return
			}
		}
		yield(s.numeric(irc.RplEndOfNames, ch.Name(), "End of /NAMES list"))
	})
}

// chunk joins words with spaces into lines of at most size bytes.
func chunk(words []string, size int) []string {
	var lines []string
	line := ""

	for _, w := range words {
		if line != "" && len(line)+1+len(w) > size {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += w
	}

	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// truncate cuts text to at most size bytes, without splitting a character.
func truncate(text string, size int) string {
	if len(text) <= size {
		return text
	}
	for size > 0 && !utf8.RuneStart(text[size]) {
		size--
	}
	return text[:size]
}
