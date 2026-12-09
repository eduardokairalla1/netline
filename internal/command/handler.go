// Package command implements the IRC commands.
package command

import (
	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/server"
	"github.com/eduardokairalla1/netline/internal/state"
)

// Handler implements server.Handler with the IRC commands.
type Handler struct {
	cfg   config.Config
	state *state.State
}

// New returns a handler for the IRC commands.
func New(cfg config.Config, st *state.State) *Handler {
	return &Handler{cfg: cfg, state: st}
}

// Connect starts a session for a new client.
func (h *Handler) Connect(c *server.Client) server.Session {
	return &session{
		h:      h,
		client: c,
		user:   state.NewUser(c, c.Host()),
	}
}

// command is a supported IRC command.
type command struct {
	handle func(s *session, msg irc.Message)

	// fewer params get ERR_NEEDMOREPARAMS
	minParams int
}

// commands maps each command name to its handler.
var commands = map[string]command{
	"PING": {handle: (*session).handlePing},
	"PONG": {handle: (*session).handlePong},
}
