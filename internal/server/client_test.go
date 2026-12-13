package server

import (
	"bufio"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// testSendQueue is the send queue size of test clients, in bytes.
const testSendQueue = 1024

// newPipeClient returns a client without running goroutines, and the
// other end of its connection.
func newPipeClient(t *testing.T) (*Client, net.Conn) {
	t.Helper()

	server, client := net.Pipe()
	t.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})

	return newClient(server, testSendQueue, time.Second), client
}

// queued returns the lines in c's send queue.
func queued(c *Client) []string {
	c.out.mu.Lock()
	defer c.out.mu.Unlock()

	var lines []string
	for _, it := range c.out.items {
		lines = append(lines, it.line)
	}
	return lines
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
	c, _ := newPipeClient(t)

	c.Send(irc.Message{Command: "PING", Params: []string{"netline"}})

	if got := queued(c); !slices.Equal(got, []string{"PING netline\r\n"}) {
		t.Fatalf("queued %q, want [PING netline]", got)
	}
}

func TestSendDropsInvalidMessage(t *testing.T) {
	c, _ := newPipeClient(t)

	c.Send(irc.Message{
		Command: "PRIVMSG",
		Params:  []string{"#go", "hi\r\nQUIT"},
	})

	if len(queued(c)) != 0 {
		t.Fatalf("invalid message was queued")
	}
	if isClosed(c) {
		t.Fatalf("client closed after an invalid message")
	}
}

func TestSendClosesSlowClient(t *testing.T) {
	c, _ := newPipeClient(t)

	// 100-byte lines: ten fit in the queue, the eleventh does not
	msg := irc.Message{Command: "PRIVMSG", Params: []string{
		"bob", strings.Repeat("a", 100-len("PRIVMSG bob \r\n")),
	}}

	for range testSendQueue / 100 {
		c.Send(msg)
	}
	if isClosed(c) {
		t.Fatalf("client closed before the queue was full")
	}

	c.Send(msg)
	if !isClosed(c) {
		t.Fatalf("client not closed after the queue overflowed")
	}

	if got := c.closeReason(); got != "SendQ exceeded" {
		t.Errorf("reason = %q, want SendQ exceeded", got)
	}

	// sending to a closed client is a no-op
	c.Send(msg)
}

func TestSendQueueFreesWrittenBytes(t *testing.T) {
	c, peer := newPipeClient(t)
	go c.writeLoop()
	reader := bufio.NewReader(peer)

	// far more than the queue holds, but read as it is sent
	msg := irc.Message{
		Command: "PING",
		Params:  []string{strings.Repeat("x", 90)},
	}
	for range 10 * testSendQueue / 100 {
		c.Send(msg)
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatalf("read: %v", err)
		}
	}
	if isClosed(c) {
		t.Fatal("client closed although it kept up")
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	c, _ := newPipeClient(t)

	c.Close()
	c.Close()

	if !isClosed(c) {
		t.Fatalf("client not closed")
	}
}
