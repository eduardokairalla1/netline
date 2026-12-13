// Package command implements the IRC commands.
package command

import (
	"time"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/irc"
	"github.com/eduardokairalla1/netline/internal/server"
	"github.com/eduardokairalla1/netline/internal/state"
)

// Handler implements server.Handler with the IRC commands.
type Handler struct {
	cfg     config.Config
	state   *state.State
	created time.Time
}

// New returns a handler for the IRC commands.
func New(cfg config.Config, st *state.State) *Handler {
	return &Handler{cfg: cfg, state: st, created: time.Now()}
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

	// allowed before registration
	beforeRegistration bool
}

// commands maps each command name to its handler.
var commands = map[string]command{
	"CAP": {
		handle:             (*session).handleCap,
		minParams:          1,
		beforeRegistration: true,
	},
	"NICK": {
		handle:             (*session).handleNick,
		beforeRegistration: true,
	},
	"USER": {
		handle:             (*session).handleUser,
		minParams:          4,
		beforeRegistration: true,
	},
	"PING": {
		handle:             (*session).handlePing,
		beforeRegistration: true,
	},
	"PONG": {
		handle:             (*session).handlePong,
		beforeRegistration: true,
	},
	"QUIT": {
		handle:             (*session).handleQuit,
		beforeRegistration: true,
	},
	"JOIN": {
		handle:    (*session).handleJoin,
		minParams: 1,
	},
	"PART": {
		handle:    (*session).handlePart,
		minParams: 1,
	},
	"NAMES": {
		handle: (*session).handleNames,
	},
	"TOPIC": {
		handle:    (*session).handleTopic,
		minParams: 1,
	},
	"PRIVMSG": {
		handle: (*session).handlePrivmsg,
	},
	"NOTICE": {
		handle: (*session).handleNotice,
	},
	"MOTD": {
		handle: (*session).handleMotd,
	},
	"WHO": {
		handle: (*session).handleWho,
	},
	"WHOIS": {
		handle: (*session).handleWhois,
	},
	"LIST": {
		handle: (*session).handleList,
	},
}
