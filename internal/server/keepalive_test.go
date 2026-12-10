package server_test

import (
	"testing"
	"time"

	"github.com/eduardokairalla1/netline/internal/config"
)

func TestRegistrationTimeout(t *testing.T) {
	cfg := config.Default()
	cfg.Timeouts.Registration = 100 * time.Millisecond
	c, _ := start(t, cfg)

	// activity does not extend the registration deadline
	c.Send("PING x\r\n")
	c.Expect("PING x\r\n")

	c.Expect("ERROR :Closing Link: 127.0.0.1 (Registration timed out)\r\n")
	c.ExpectEOF()
}

func TestPingTimeout(t *testing.T) {
	cfg := config.Default()
	cfg.Timeouts.PingInterval = 100 * time.Millisecond
	cfg.Timeouts.PingTimeout = 100 * time.Millisecond
	c, _ := start(t, cfg)

	c.Send("REGISTER\r\n")

	// answering the PING keeps the client connected
	c.Expect(":netline PING netline\r\n")
	c.Send("PONG netline\r\n")
	c.Expect("PONG netline\r\n") // echoed
	c.Expect(":netline PING netline\r\n")

	// not answering disconnects it
	c.Expect("ERROR :Closing Link: 127.0.0.1 (Ping timeout)\r\n")
	c.ExpectEOF()
}
