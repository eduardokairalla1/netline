package server

import (
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// keepalive enforces the registration timeout and pings idle clients.
func (s *Server) keepalive(c *Client) {
	// start the registration timer
	timer := time.NewTimer(s.cfg.Timeouts.Registration)
	defer timer.Stop()

	waitingPong := false

	for {
		select {
		case <-c.done:
			return

		// the client sent a message
		case <-c.activity:
			// activity does not extend registration
			if !c.registered.Load() {
				continue
			}
			waitingPong = false
			timer.Reset(s.cfg.Timeouts.PingInterval)

		case <-timer.C:
			switch {
			case !c.registered.Load():
				c.Disconnect("Registration timed out")
				return

			case !waitingPong:
				waitingPong = true
				c.Send(irc.Message{
					Prefix:  s.cfg.Server.Name,
					Command: "PING",
					Params:  []string{s.cfg.Server.Name},
				})
				timer.Reset(s.cfg.Timeouts.PingTimeout)

			default:
				c.Disconnect("Ping timeout")
				return
			}
		}
	}
}

// touch signals activity to the keepalive without blocking.
func (c *Client) touch() {
	select {
	case c.activity <- struct{}{}:
	default:
	}
}
