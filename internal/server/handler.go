package server

import (
	"fmt"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// handleMessage handles a single message from a client.
func (s *Server) handleMessage(c *Client, msg irc.Message) {
	// send an ack back to the client
	c.Send(irc.Message{
		Prefix:  s.cfg.Server.Name,
		Command: "NOTICE",
		Params: []string{
			"*",
			fmt.Sprintf("ACK: %s %q", msg.Command, msg.Params),
		},
	})
}
