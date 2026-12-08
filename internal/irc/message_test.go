package irc_test

import (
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
