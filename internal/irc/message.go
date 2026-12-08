// Package irc implements the IRC message format (RFC 1459 / RFC 2812).
package irc

import "strings"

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
