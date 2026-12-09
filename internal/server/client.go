package server

import (
	"errors"
	"io"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// flushMarker tells the writer to close the client after the lines before it.
const flushMarker = ""

// Client is a single connection to the server.
type Client struct {
	conn   net.Conn
	remote string
	host   string
	out    chan string

	writeTimeout time.Duration

	done      chan struct{}
	closeOnce sync.Once

	// set by closeAfterFlush
	closing atomic.Bool

	// signals the keepalive after each message
	activity chan struct{}

	// set by MarkRegistered
	registered atomic.Bool
}

// newClient returns a new Client for the given connection.
func newClient(
	conn net.Conn,
	sendQueue int,
	writeTimeout time.Duration,
) *Client {
	remote := conn.RemoteAddr().String()

	// use the IP as hostname
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}

	return &Client{
		conn:         conn,
		remote:       remote,
		host:         host,
		out:          make(chan string, sendQueue),
		writeTimeout: writeTimeout,
		done:         make(chan struct{}),
		activity:     make(chan struct{}, 1),
	}
}

// Host returns the client's IP address.
func (c *Client) Host() string {
	return c.host
}

// MarkRegistered switches the keepalive from the registration timeout to
// pings.
func (c *Client) MarkRegistered() {
	c.registered.Store(true)
}

// Send queues a message to be sent to the client.
//
// If the send queue is full, the client is disconnected.
// If the message is invalid, it is dropped.
func (c *Client) Send(msg irc.Message) {
	// closing: drop the message
	if c.closing.Load() {
		return
	}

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

// Disconnect sends ERROR and closes the client once it is written.
func (c *Client) Disconnect(reason string) {
	c.Send(irc.Message{
		Command: "ERROR",
		Params:  []string{"Closing Link: " + c.host + " (" + reason + ")"},
	})
	c.closeAfterFlush()
}

// closeAfterFlush closes the client once the queued lines are written.
func (c *Client) closeAfterFlush() {
	// client is already closing: do nothing
	if !c.closing.CompareAndSwap(false, true) {
		return
	}

	select {

	// client is closed: do nothing
	case <-c.done:

	// queue the flush marker
	case c.out <- flushMarker:

	// send queue is full: close the client immediately
	default:
		c.Close()
	}
}

// serve runs the client until it disconnects, calling handle per message.
func (c *Client) serve(handle func(irc.Message)) {
	writerDone := make(chan struct{})

	// start the writer
	go func() {
		defer close(writerDone)
		c.writeLoop()
	}()

	// start the reader
	c.readLoop(handle)

	// close the client, unless the writer is flushing
	if !c.closing.Load() {
		c.Close()
	}

	// wait for the writer to finish
	<-writerDone
}

// readLoop reads lines until the connection fails or is closed.
func (c *Client) readLoop(handle func(irc.Message)) {
	reader := newLineReader(c.conn)

	for {
		line, err := readLine(reader)

		// line is too long: discard it and continue reading
		if errors.Is(err, errLineTooLong) {
			log.Printf("line too long from %s, discarded", c.remote)
			continue
		}

		// connection closed or read error: stop reading
		if err != nil {
			if !isClosedErr(err) {
				log.Printf("read error (%s): %v", c.remote, err)
			}
			return
		}

		// ignore empty lines
		if line == "" {
			continue
		}

		// parse the line
		msg, err := irc.Parse(line)
		// invalid message: log it and continue reading
		if err != nil {
			log.Printf("invalid message (%s): %v: %q", c.remote, err, line)
			continue
		}

		// handle the message
		handle(msg)
		c.touch()

		// closing: stop reading
		if c.closing.Load() {
			return
		}
	}
}

// writeLoop writes queued lines until the client is closed or a write fails.
func (c *Client) writeLoop() {
	for {
		select {

		// client is closed: stop writing
		case <-c.done:
			return

		// write a line to the connection
		case line := <-c.out:

			// flush done: close the client
			if line == flushMarker {
				c.Close()
				return
			}

			// write a line to the connection
			_ = c.conn.SetWriteDeadline(time.Now().Add(c.writeTimeout))
			if _, err := io.WriteString(c.conn, line); err != nil {
				if !isClosedErr(err) {
					log.Printf("write error (%s): %v", c.remote, err)
				}
				c.Close()
				return
			}
		}
	}
}
