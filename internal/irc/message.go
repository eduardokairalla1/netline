// Package irc implements the IRC message format (RFC 1459 / RFC 2812).
package irc

import "strings"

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

// needsTrailing reports whether the last param needs a ':' prefix.
func needsTrailing(param string) bool {
	return param == "" || strings.Contains(param, " ") ||
		strings.HasPrefix(param, ":")
}
