package server

import (
	"net"
	"testing"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// testSendQueue is the send queue size of test clients.
const testSendQueue = 8

// newPipeClient returns a client without running goroutines.
func newPipeClient(t *testing.T) *Client {
	t.Helper()

	server, client := net.Pipe()
	t.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})

	return newClient(server, testSendQueue, time.Second)
}

func isClosed(c *Client) bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

func TestSendQueuesValidMessage(t *testing.T) {
	c := newPipeClient(t)

	c.Send(irc.Message{Command: "PING", Params: []string{"netline"}})

	if got, want := <-c.out, "PING netline\r\n"; got != want {
		t.Fatalf("queued %q, want %q", got, want)
	}
}

func TestSendDropsInvalidMessage(t *testing.T) {
	c := newPipeClient(t)

	c.Send(irc.Message{
		Command: "PRIVMSG",
		Params:  []string{"#go", "hi\r\nQUIT"},
	})

	if len(c.out) != 0 {
		t.Fatalf("invalid message was queued")
	}
	if isClosed(c) {
		t.Fatalf("client closed after an invalid message")
	}
}

func TestSendClosesSlowClient(t *testing.T) {
	c := newPipeClient(t)
	msg := irc.Message{Command: "PING", Params: []string{"netline"}}

	for range testSendQueue {
		c.Send(msg)
	}
	if isClosed(c) {
		t.Fatalf("client closed before the queue was full")
	}

	c.Send(msg)
	if !isClosed(c) {
		t.Fatalf("client not closed after the queue overflowed")
	}

	// sending to a closed client is a no-op
	c.Send(msg)
}

func TestCloseIsIdempotent(t *testing.T) {
	c := newPipeClient(t)

	c.Close()
	c.Close()

	if !isClosed(c) {
		t.Fatalf("client not closed")
	}
}
