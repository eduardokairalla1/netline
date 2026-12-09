package server

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/eduardokairalla1/netline/internal/irc"
)

func TestReadLine(t *testing.T) {
	input := "NICK edu\r\n" +
		"bare lf\n" +
		"\r\n" +
		strings.Repeat("a", irc.MaxMessageLength) + "\r\n" +
		"PING x\r\n" +
		"no newline at EOF"

	want := []struct {
		line string
		err  error
	}{
		{line: "NICK edu"},
		{line: "bare lf"},
		{line: ""},
		{err: errLineTooLong},
		{line: "PING x"},
		{err: io.EOF},
	}

	reader := newLineReader(strings.NewReader(input))
	for i, w := range want {
		line, err := readLine(reader)
		if !errors.Is(err, w.err) {
			t.Fatalf("line %d: error = %v, want %v", i, err, w.err)
		}
		if line != w.line {
			t.Fatalf("line %d: got %q, want %q", i, line, w.line)
		}
	}
}
