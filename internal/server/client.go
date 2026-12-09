package server

import (
	"log"
	"net"
	"sync"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// sendQueueSize is how many outbound lines a client can have pending.
const sendQueueSize = 64

// Client is a single connection to the server.
type Client struct {
	conn      net.Conn
	remote    string
	out       chan string
	done      chan struct{}
	closeOnce sync.Once
}

// newClient returns a new Client for the given connection.
func newClient(conn net.Conn) *Client {
	return &Client{
		conn:   conn,
		remote: conn.RemoteAddr().String(),
		out:    make(chan string, sendQueueSize),
		done:   make(chan struct{}),
	}
}

// Send queues a message to be sent to the client.
//
// If the send queue is full, the client is disconnected.
// If the message is invalid, it is dropped.
func (c *Client) Send(msg irc.Message) {
	// validate the message before sending it
	if err := msg.Validate(); err != nil {
		log.Printf("dropping invalid message to %s: %v", c.remote, err)
		return
	}

	select {

	// finalize the client
	case <-c.done:

	// send the message
	case c.out <- msg.String() + "\r\n":

	// send queue is full: disconnect the client
	default:
		log.Printf("send queue full, disconnecting %s", c.remote)
		c.Close()
	}
}

// Close closes the client connection and stops the read and write loops.
func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}
