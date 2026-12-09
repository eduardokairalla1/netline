package server

import (
	"errors"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// Client is a single connection to the server.
type Client struct {
	conn   net.Conn
	remote string
	host   string
	out    chan string

	writeTimeout time.Duration

	done      chan struct{}
	closeOnce sync.Once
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
	}
}

// Host returns the client's IP address.
func (c *Client) Host() string {
	return c.host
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

	// close the client and its connection
	c.Close()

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
