package irc_test

import (
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/irc"
)

func TestIsValidNick(t *testing.T) {
	tests := []struct {
		nick string
		want bool
	}{
		{nick: "edu", want: true},
		{nick: "Edu42", want: true},
		{nick: "edu-k", want: true},
		{nick: "[edu]", want: true},
		{nick: "_edu_", want: true},
		{nick: "`^{|}\\", want: true},
		{nick: strings.Repeat("a", irc.MaxNickLength), want: true},
		{nick: "", want: false},
		{nick: "1edu", want: false},
		{nick: "-edu", want: false},
		{nick: "ed u", want: false},
		{nick: "edu!", want: false},
		{nick: "edu@host", want: false},
		{nick: "#edu", want: false},
		{nick: ":edu", want: false},
		{nick: "édu", want: false},
		{nick: strings.Repeat("a", irc.MaxNickLength+1), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.nick, func(t *testing.T) {
			if got := irc.IsValidNick(tt.nick); got != tt.want {
				t.Fatalf("IsValidNick(%q) = %v, want %v", tt.nick, got, tt.want)
			}
		})
	}
}

func TestIsValidUser(t *testing.T) {
	tests := []struct {
		user string
		want bool
	}{
		{user: "edu", want: true},
		{user: "~edu", want: true},
		{user: strings.Repeat("a", irc.MaxUserLength), want: true},
		{user: "", want: false},
		{user: "edu!x", want: false},
		{user: "edu@host", want: false},
		{user: "ed u", want: false},
		{user: "edu\r\n", want: false},
		{user: strings.Repeat("a", irc.MaxUserLength+1), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.user, func(t *testing.T) {
			if got := irc.IsValidUser(tt.user); got != tt.want {
				t.Fatalf("IsValidUser(%q) = %v, want %v", tt.user, got, tt.want)
			}
		})
	}
}

func TestFoldNick(t *testing.T) {
	if irc.FoldNick("EdU") != irc.FoldNick("eDu") {
		t.Fatalf("FoldNick is not case-insensitive")
	}
	if irc.FoldNick("[edu]") == irc.FoldNick("{edu}") {
		t.Fatalf("ascii casemapping must not fold [] to {}")
	}
}
