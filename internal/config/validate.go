package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// ErrInvalid is wrapped by every validation error.
var ErrInvalid = errors.New("invalid config")

// Validate reports the first invalid setting in cfg.
func (cfg Config) Validate() error {
	if cfg.Server.Name == "" ||
		strings.ContainsAny(cfg.Server.Name, " \r\n\x00") {
		return fmt.Errorf("%w: server.name must be a non-empty word: %q",
			ErrInvalid, cfg.Server.Name)
	}
	if cfg.Server.Listen == "" {
		return fmt.Errorf("%w: server.listen must not be empty", ErrInvalid)
	}

	durations := []struct {
		name  string
		value time.Duration
	}{
		{"timeouts.registration", cfg.Timeouts.Registration},
		{"timeouts.ping_interval", cfg.Timeouts.PingInterval},
		{"timeouts.ping_timeout", cfg.Timeouts.PingTimeout},
		{"timeouts.write", cfg.Timeouts.Write},
	}
	for _, d := range durations {
		if d.value <= 0 {
			return fmt.Errorf("%w: %s must be positive", ErrInvalid, d.name)
		}
	}

	// send queue must be at least irc.MaxMessageLength bytes to avoid
	if cfg.Limits.SendQueue < irc.MaxMessageLength {
		return fmt.Errorf("%w: limits.send_queue must be at least %d bytes",
			ErrInvalid, irc.MaxMessageLength)
	}

	return nil
}
