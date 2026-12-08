// Package irc implements the IRC message format (RFC 1459 / RFC 2812).
package irc

import (
	"fmt"
	"strings"
)

const (
	// MaxMessageLength is the max message size in bytes, CRLF included.
	MaxMessageLength = 512

	// MaxParams is the maximum number of parameters in a message.
	MaxParams = 15

	// forbiddenChars are the characters that are not allowed in a message.
	forbiddenChars = "\x00\r\n"
)

// Message is a single IRC message:
//
//	[:prefix] COMMAND [params...] [:trailing]
type Message struct {
	Prefix  string
	Command string
	Params  []string
}

// String returns the message as a line, without CRLF.
func (m Message) String() string {
	var b strings.Builder

	if m.Prefix != "" {
		b.WriteByte(':')
		b.WriteString(m.Prefix)
		b.WriteByte(' ')
	}

	b.WriteString(m.Command)

	for i, param := range m.Params {
		b.WriteByte(' ')
		if i == len(m.Params)-1 && needsTrailing(param) {
			b.WriteByte(':')
		}
		b.WriteString(param)
	}

	return b.String()
}

// Validate reports whether m can be safely sent as a single IRC line.
//
// Messages returned by Parse are always valid. Messages built by hand should
// be validated before being written to a connection.
func (m Message) Validate() error {
	if strings.ContainsAny(m.Prefix, forbiddenChars+" ") {
		return fmt.Errorf("%w: %q", ErrInvalidPrefix, m.Prefix)
	}

	if m.Command == "" {
		return ErrMissingCommand
	}
	if !isValidCommand(m.Command) {
		return fmt.Errorf("%w: %q", ErrInvalidCommand, m.Command)
	}

	if len(m.Params) > MaxParams {
		return ErrTooManyParams
	}
	for i, param := range m.Params {
		if err := validateParam(param, i == len(m.Params)-1); err != nil {
			return fmt.Errorf("param %d: %w", i, err)
		}
	}

	if len(m.String())+len("\r\n") > MaxMessageLength {
		return ErrMessageTooLong
	}

	return nil
}

// validateParam checks if a parameter is valid according to IRC rules.
func validateParam(param string, last bool) error {
	if strings.ContainsAny(param, forbiddenChars) {
		return ErrForbiddenChar
	}
	if !last && needsTrailing(param) {
		return fmt.Errorf("%w: %q", ErrInvalidParam, param)
	}

	return nil
}

// needsTrailing reports whether the last param needs a ':' prefix.
func needsTrailing(param string) bool {
	return param == "" || strings.Contains(param, " ") ||
		strings.HasPrefix(param, ":")
}
