package command

import (
	"slices"
	"strconv"
	"strings"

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

// handleWhois handles WHOIS [<server>] <nick>{,<nick>}.
func (s *session) handleWhois(msg irc.Message) {
	if len(msg.Params) == 0 || msg.Params[0] == "" {
		s.reply(irc.ErrNoNicknameGiven, "No nickname given")
		return
	}

	// the nicks are the last param
	for nick := range strings.SplitSeq(msg.Params[len(msg.Params)-1], ",") {
		if u := s.h.state.User(nick); u != nil {
			s.sendWhois(u)
		} else {
			s.reply(irc.ErrNoSuchNick, nick, "No such nick/channel")
		}
		s.reply(irc.RplEndOfWhois, nick, "End of /WHOIS list")
	}
}

// sendWhois sends 311, 319, 312 and 317 for u.
func (s *session) sendWhois(u *state.User) {
	nick := u.Nick()
	s.reply(irc.RplWhoisUser, nick, u.Username, u.Host(), "*", u.Realname)

	var names []string
	for _, ch := range s.h.state.ChannelsOf(u) {
		names = append(names, ch.Name())
	}
	msgs := s.splitReply(irc.RplWhoisChannels, []string{nick}, names)
	for _, msg := range msgs {
		s.user.Send(msg)
	}

	s.reply(irc.RplWhoisServer, nick, s.h.cfg.Server.Name, "Netline IRC server")
	s.reply(irc.RplWhoisIdle, nick,
		strconv.Itoa(int(u.Idle().Seconds())),
		strconv.FormatInt(u.SignOn().Unix(), 10),
		"seconds idle, signon time")
}

// handleList handles LIST [<channel>{,<channel>}].
func (s *session) handleList(msg irc.Message) {
	var channels []*state.Channel
	if len(msg.Params) > 0 && msg.Params[0] != "" {
		for name := range strings.SplitSeq(msg.Params[0], ",") {
			if ch := s.h.state.Channel(name); ch != nil {
				channels = append(channels, ch)
			}
		}
	} else {
		channels = s.h.state.Channels()
	}

	// built as the client reads: large networks would overflow the queue
	s.client.SendBatch(func(yield func(irc.Message) bool) {
		if !yield(s.numeric(irc.RplListStart, "Channel", "Users  Name")) {
			return
		}

		// send each channel's info, one line per channel
		for _, ch := range channels {
			count := strconv.Itoa(ch.Count())
			if !yield(
				s.numeric(irc.RplList, ch.Name(), count, ch.Topic().Text),
			) {
				return
			}
		}
		yield(s.numeric(irc.RplListEnd, "End of /LIST"))
	})
}
