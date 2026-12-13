package command

import (
	"strings"
	"testing"
)

func TestChunk(t *testing.T) {
	got := chunk([]string{"aa", "bb", "cc", "dddddd"}, 5)
	want := []string{"aa bb", "cc", "dddddd"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("chunk = %q, want %q", got, want)
	}

	if got := chunk(nil, 5); got != nil {
		t.Errorf("chunk(nil) = %q, want nil", got)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		text string
		size int
		want string
	}{
		{"hello", 10, "hello"},
		{"hello", 3, "hel"},
		{"olá", 3, "ol"}, // "á" is 2 bytes: do not split it
	}

	for _, tt := range tests {
		if got := truncate(tt.text, tt.size); got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q",
				tt.text, tt.size, got, tt.want)
		}
	}
}
