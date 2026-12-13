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
