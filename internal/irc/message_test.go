package irc_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// Cases from https://github.com/ircdocs/parser-tests (CC0).

// TestMessageString tests the String method of the irc.Message struct with
// various inputs and expected outputs.
func TestMessageString(t *testing.T) {
	tests := []struct {
		name string
		msg  irc.Message
		want string
	}{
		{
			name: "simple",
			msg: irc.Message{
				Command: "FOO",
				Params:  []string{"bar", "baz", "asdf"},
			},
			want: "FOO bar baz asdf",
		},
		{
			name: "prefix and no params",
			msg:  irc.Message{Prefix: "src", Command: "AWAY"},
			want: ":src AWAY",
		},
		{
			name: "empty trailing param",
			msg: irc.Message{
				Prefix:  "src",
				Command: "AWAY",
				Params:  []string{""},
			},
			want: ":src AWAY :",
		},
		{
			name: "prefix",
			msg: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"bar", "baz", "asdf"},
			},
			want: ":coolguy FOO bar baz asdf",
		},
		{
			name: "trailing param with space",
			msg: irc.Message{
				Command: "FOO",
				Params:  []string{"bar", "baz", "asdf quux"},
			},
			want: "FOO bar baz :asdf quux",
		},
		{
			name: "trailing param starting with colon",
			msg: irc.Message{
				Command: "FOO",
				Params:  []string{"bar", "baz", ":asdf"},
			},
			want: "FOO bar baz ::asdf",
		},
		{
			name: "trailing param with surrounding spaces",
			msg: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"bar", "baz", "  asdf quux "},
			},
			want: ":coolguy FOO bar baz :  asdf quux ",
		},
		{
			name: "trailing param with only spaces",
			msg: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"bar", "baz", "  "},
			},
			want: ":coolguy FOO bar baz :  ",
		},
		{
			name: "param with tab",
			msg: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"b\tar", "baz"},
			},
			want: ":coolguy FOO b\tar baz",
		},
		{
			name: "numeric reply",
			msg: irc.Message{
				Prefix:  "netline",
				Command: "001",
				Params:  []string{"edu", "Welcome to Netline"},
			},
			want: ":netline 001 edu :Welcome to Netline",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.msg.String(); got != tt.want {
				t.Fatalf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		msg  irc.Message
		want error
	}{
		{
			name: "command only",
			msg:  irc.Message{Command: "PING"},
		},
		{
			name: "numeric reply with trailing param",
			msg: irc.Message{
				Prefix:  "netline",
				Command: "001",
				Params:  []string{"edu", "Welcome to Netline"},
			},
		},
		{
			name: "empty last param",
			msg:  irc.Message{Command: "TOPIC", Params: []string{"#go", ""}},
		},
		{
			name: "last param starting with colon",
			msg: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#go", ":)"},
			},
		},
		{
			name: "max params",
			msg: irc.Message{
				Command: "CMD",
				Params: strings.Split(
					"1 2 3 4 5 6 7 8 9 10 11 12 13 14 15",
					" ",
				),
			},
		},
		{
			name: "max length",
			msg: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#go", longText},
			},
		},
		{
			name: "missing command",
			msg:  irc.Message{Params: []string{"edu"}},
			want: irc.ErrMissingCommand,
		},
		{
			name: "invalid command",
			msg:  irc.Message{Command: "NICK2"},
			want: irc.ErrInvalidCommand,
		},
		{
			name: "prefix with space",
			msg:  irc.Message{Prefix: "net line", Command: "PING"},
			want: irc.ErrInvalidPrefix,
		},
		{
			name: "prefix with CRLF",
			msg:  irc.Message{Prefix: "netline\r\nQUIT", Command: "PING"},
			want: irc.ErrInvalidPrefix,
		},
		{
			name: "middle param with space",
			msg: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#a b", "hi"},
			},
			want: irc.ErrInvalidParam,
		},
		{
			name: "empty middle param",
			msg:  irc.Message{Command: "PRIVMSG", Params: []string{"", "hi"}},
			want: irc.ErrInvalidParam,
		},
		{
			name: "middle param starting with colon",
			msg: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{":go", "hi"},
			},
			want: irc.ErrInvalidParam,
		},
		{
			name: "CRLF injection in last param",
			msg: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#go", "hi\r\nQUIT :bye"},
			},
			want: irc.ErrForbiddenChar,
		},
		{
			name: "NUL in param",
			msg: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#go", "a\x00b"},
			},
			want: irc.ErrForbiddenChar,
		},
		{
			name: "too many params",
			msg: irc.Message{
				Command: "CMD",
				Params: strings.Split(
					"1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16", " ",
				),
			},
			want: irc.ErrTooManyParams,
		},
		{
			name: "too long",
			msg: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#go", "hi " + longText},
			},
			want: irc.ErrMessageTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.Validate()
			if !errors.Is(err, tt.want) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.want)
			}
		})
	}
}
