package command

import (
	"slices"
	"strings"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// handleMotd handles MOTD.
func (s *session) handleMotd(irc.Message) {
	s.sendMotd()
}

// sendMotd sends the message of the day (375, 372, 376) or 422.
func (s *session) sendMotd() {
	motd := strings.TrimRight(s.h.cfg.Server.MOTD, "\n")
	if motd == "" {
		s.reply(irc.ErrNoMotd, "MOTD File is missing")
		return
	}

	// room left for text in ":server 372 nick :- ...\r\n"
	name := s.h.cfg.Server.Name
	head := ":" + name + " " + irc.RplMotd + " " + s.nickOrStar() + " :- "
	room := irc.MaxMessageLength - len("\r\n") - len(head)

	msgs := []irc.Message{
		s.numeric(irc.RplMotdStart, "- "+name+" Message of the day - "),
	}
	for line := range strings.SplitSeq(motd, "\n") {
		line = strings.TrimRight(line, "\r")
		msgs = append(msgs, s.numeric(irc.RplMotd, "- "+truncate(line, room)))
	}
	msgs = append(msgs, s.numeric(irc.RplEndOfMotd, "End of /MOTD command."))

	s.client.SendBatch(slices.Values(msgs))
}
