package irc_test

import (
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/irc"
)

func TestIsValidChannel(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"#go", true},
		{"#Go-Lang_2", true},
		{"#" + strings.Repeat("a", irc.MaxChannelLength-1), true},
		{"", false},
		{"#", false},
		{"go", false},
		{"&go", false},
		{"#" + strings.Repeat("a", irc.MaxChannelLength), false},
		{"#a b", false},
		{"#a,b", false},
		{"#a\x07", false},
		{"#a\x00", false},
	}

	for _, tt := range tests {
		if got := irc.IsValidChannel(tt.name); got != tt.want {
			t.Errorf("IsValidChannel(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestFoldChannel(t *testing.T) {
	if got := irc.FoldChannel("#GoLang"); got != "#golang" {
		t.Errorf("FoldChannel = %q, want %q", got, "#golang")
	}
}
