package irc_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// Cases from https://github.com/ircdocs/parser-tests (CC0).

// longPrefix + longText is exactly irc.MaxMessageLength bytes with CRLF.
const longPrefix = "PRIVMSG #go :"

var longText = strings.Repeat(
	"a", irc.MaxMessageLength-len(longPrefix+"\r\n"),
)

// TestParse tests the Parse function with various inputs and expected outputs.
func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  irc.Message
	}{
		{
			name:  "simple",
			input: "foo bar baz asdf",
			want: irc.Message{
				Command: "FOO",
				Params:  []string{"bar", "baz", "asdf"},
			},
		},
		{
			name:  "with prefix",
			input: ":coolguy foo bar baz asdf",
			want: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"bar", "baz", "asdf"},
			},
		},
		{
			name:  "trailing param",
			input: "foo bar baz :asdf quux",
			want: irc.Message{
				Command: "FOO",
				Params:  []string{"bar", "baz", "asdf quux"},
			},
		},
		{
			name:  "empty trailing param",
			input: "foo bar baz :",
			want: irc.Message{
				Command: "FOO",
				Params:  []string{"bar", "baz", ""},
			},
		},
		{
			name:  "trailing param starting with colon",
			input: "foo bar baz ::asdf",
			want: irc.Message{
				Command: "FOO",
				Params:  []string{"bar", "baz", ":asdf"},
			},
		},
		{
			name:  "prefix and trailing param",
			input: ":coolguy foo bar baz :asdf quux",
			want: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"bar", "baz", "asdf quux"},
			},
		},
		{
			name:  "trailing param keeps surrounding spaces",
			input: ":coolguy foo bar baz :  asdf quux ",
			want: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"bar", "baz", "  asdf quux "},
			},
		},
		{
			name:  "trailing param with another colon",
			input: ":coolguy PRIVMSG bar :lol :) ",
			want: irc.Message{
				Prefix:  "coolguy",
				Command: "PRIVMSG",
				Params:  []string{"bar", "lol :) "},
			},
		},
		{
			name:  "trailing param with only spaces",
			input: ":coolguy foo bar baz :  ",
			want: irc.Message{
				Prefix:  "coolguy",
				Command: "FOO",
				Params:  []string{"bar", "baz", "  "},
			},
		},
		{
			name:  "middle param",
			input: ":src JOIN #chan",
			want: irc.Message{
				Prefix:  "src",
				Command: "JOIN",
				Params:  []string{"#chan"},
			},
		},
		{
			name:  "last param as trailing",
			input: ":src JOIN :#chan",
			want: irc.Message{
				Prefix:  "src",
				Command: "JOIN",
				Params:  []string{"#chan"},
			},
		},
		{
			name:  "no params",
			input: ":src AWAY",
			want:  irc.Message{Prefix: "src", Command: "AWAY"},
		},
		{
			name:  "no params with trailing space",
			input: ":src AWAY ",
			want:  irc.Message{Prefix: "src", Command: "AWAY"},
		},
		{
			name:  "tab is not a separator",
			input: ":cool\tguy foo bar baz",
			want: irc.Message{
				Prefix:  "cool\tguy",
				Command: "FOO",
				Params:  []string{"bar", "baz"},
			},
		},
		{
			name:  "control codes in prefix",
			input: ":coolguy!ag@net\x035w\x03ork.admin PRIVMSG foo :bar baz",
			want: irc.Message{
				Prefix:  "coolguy!ag@net\x035w\x03ork.admin",
				Command: "PRIVMSG",
				Params:  []string{"foo", "bar baz"},
			},
		},
		{
			name:  "command only",
			input: "COMMAND",
			want:  irc.Message{Command: "COMMAND"},
		},
		{
			name: "numeric with double space",
			input: ":gravel.mozilla.org 432  #momo " +
				":Erroneous Nickname: Illegal characters",
			want: irc.Message{
				Prefix:  "gravel.mozilla.org",
				Command: "432",
				Params: []string{
					"#momo",
					"Erroneous Nickname: Illegal characters",
				},
			},
		},
		{
			name:  "trailing space after last param",
			input: ":gravel.mozilla.org MODE #tckk +n ",
			want: irc.Message{
				Prefix:  "gravel.mozilla.org",
				Command: "MODE",
				Params:  []string{"#tckk", "+n"},
			},
		},
		{
			name:  "multiple trailing spaces",
			input: ":services.esper.net MODE #foo-bar +o foobar  ",
			want: irc.Message{
				Prefix:  "services.esper.net",
				Command: "MODE",
				Params:  []string{"#foo-bar", "+o", "foobar"},
			},
		},
		{
			name:  "mode with trailing param",
			input: ":SomeOp MODE #channel +oo SomeUser :AnotherUser",
			want: irc.Message{
				Prefix:  "SomeOp",
				Command: "MODE",
				Params:  []string{"#channel", "+oo", "SomeUser", "AnotherUser"},
			},
		},
		{
			name:  "tags are skipped",
			input: "@a=b;c=32;k;rt=ql7 foo",
			want:  irc.Message{Command: "FOO"},
		},
		{
			name:  "tags are skipped with prefix",
			input: "@c;h=;a=b :quux ab cd",
			want: irc.Message{
				Prefix:  "quux",
				Command: "AB",
				Params:  []string{"cd"},
			},
		},
		{
			name:  "lowercase command is normalized",
			input: "privmsg #go :hi",
			want: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#go", "hi"},
			},
		},
		{
			name:  "CRLF is stripped",
			input: "NICK edu\r\n",
			want:  irc.Message{Command: "NICK", Params: []string{"edu"}},
		},
		{
			name:  "exactly max params",
			input: "CMD 1 2 3 4 5 6 7 8 9 10 11 12 13 14 :15 and more",
			want: irc.Message{
				Command: "CMD",
				Params: []string{
					"1",
					"2",
					"3",
					"4",
					"5",
					"6",
					"7",
					"8",
					"9",
					"10",
					"11",
					"12",
					"13",
					"14",
					"15 and more",
				},
			},
		},
		{
			name:  "max length",
			input: longPrefix + longText,
			want: irc.Message{
				Command: "PRIVMSG",
				Params:  []string{"#go", longText},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := irc.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.input, err)
			}
			assertMessage(t, got, tt.want)

			if err := got.Validate(); err != nil {
				t.Errorf("Validate() on parsed message: %v", err)
			}
		})
	}
}

// TestParseErrors tests the Parse function with various invalid inputs
// and expected errors.
func TestParseErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  error
	}{
		{name: "empty", input: "", want: irc.ErrEmptyMessage},
		{name: "only spaces", input: "   ", want: irc.ErrEmptyMessage},
		{name: "only CRLF", input: "\r\n", want: irc.ErrEmptyMessage},
		{name: "prefix only", input: ":coolguy", want: irc.ErrMissingCommand},
		{
			name:  "prefix with trailing space",
			input: ":coolguy ",
			want:  irc.ErrMissingCommand,
		},
		{name: "tags only", input: "@a=b", want: irc.ErrMissingCommand},
		{
			name:  "command with digit",
			input: "NICK2 edu",
			want:  irc.ErrInvalidCommand,
		},
		{
			name:  "numeric too short",
			input: "01 edu",
			want:  irc.ErrInvalidCommand,
		},
		{
			name:  "numeric too long",
			input: "0001 edu",
			want:  irc.ErrInvalidCommand,
		},
		{
			name:  "command with symbol",
			input: "PRIV-MSG #go hi",
			want:  irc.ErrInvalidCommand,
		},
		{
			name:  "too many params",
			input: "CMD 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16",
			want:  irc.ErrTooManyParams,
		},
		{
			name:  "NUL in param",
			input: "PRIVMSG #go :hi\x00there",
			want:  irc.ErrForbiddenChar,
		},
		{
			name:  "CR in the middle",
			input: "PRIVMSG #go :hi\rQUIT",
			want:  irc.ErrForbiddenChar,
		},
		{
			name:  "LF in the middle",
			input: "PRIVMSG #go :hi\nQUIT",
			want:  irc.ErrForbiddenChar,
		},
		{
			name:  "too long",
			input: longPrefix + longText + "a",
			want:  irc.ErrMessageTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := irc.Parse(tt.input)
			if !errors.Is(err, tt.want) {
				t.Fatalf(
					"Parse(%q) error = %v, want %v",
					tt.input,
					err,
					tt.want,
				)
			}
		})
	}
}

// TestRoundTrip tests that parsing a message and then converting it back
// to a string results in the same message.
func TestRoundTrip(t *testing.T) {
	inputs := []string{
		"FOO bar baz asdf",
		":coolguy FOO bar baz :asdf quux",
		":coolguy PRIVMSG bar :lol :) ",
		":src AWAY :",
		"FOO bar baz ::asdf",
		":netline 001 edu :Welcome to Netline",
		"CMD 1 2 3 4 5 6 7 8 9 10 11 12 13 14 :15 and more",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			first, err := irc.Parse(input)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", input, err)
			}

			second, err := irc.Parse(first.String())
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", first.String(), err)
			}

			assertMessage(t, second, first)
		})
	}
}

// assertMessage compares two irc.Message values and reports any differences.
func assertMessage(t *testing.T, got, want irc.Message) {
	t.Helper()

	if got.Prefix != want.Prefix {
		t.Errorf("Prefix = %q, want %q", got.Prefix, want.Prefix)
	}
	if got.Command != want.Command {
		t.Errorf("Command = %q, want %q", got.Command, want.Command)
	}
	if !slices.Equal(got.Params, want.Params) {
		t.Errorf("Params = %q, want %q", got.Params, want.Params)
	}
}
