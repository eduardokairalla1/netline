package server

import "github.com/eduardokairalla1/netline/internal/irc"

// Handler handles the IRC protocol for new connections.
type Handler interface {
	// connect is called for each new client and returns its session.
	Connect(c *Client) Session
}

// Session handles the messages of one client.
type Session interface {
	// handle is called for each valid message, from the client's reader.
	Handle(msg irc.Message)

	// closed is called once, after the client disconnects, with the reason.
	Closed(reason string)
}
