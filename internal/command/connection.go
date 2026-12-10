package command

import "github.com/eduardokairalla1/netline/internal/irc"

// handlePing handles PING <token>.
func (s *session) handlePing(msg irc.Message) {
	// no origin is specified: reply with ERR_NOORIGIN
	if len(msg.Params) == 0 || msg.Params[0] == "" {
		s.reply(irc.ErrNoOrigin, "No origin specified")
		return
	}

	// send a PONG with the server name and the token
	s.user.Send(irc.Message{
		Prefix:  s.h.cfg.Server.Name,
		Command: "PONG",
		Params:  []string{s.h.cfg.Server.Name, msg.Params[0]},
	})
}

// handlePong does nothing: any message already counts as activity.
func (s *session) handlePong(irc.Message) {}

// handleQuit handles QUIT [:<reason>].
func (s *session) handleQuit(msg irc.Message) {
	reason := "Client Quit"
	if len(msg.Params) > 0 && msg.Params[0] != "" {
		reason = "Quit: " + msg.Params[0]
	}

	s.client.Disconnect(reason)
}
