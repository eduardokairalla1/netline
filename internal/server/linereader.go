package server

import (
	"bufio"
	"errors"
	"io"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// newLineReader returns a reader whose buffer size limits the line length.
func newLineReader(r io.Reader) *bufio.Reader {
	return bufio.NewReaderSize(r, irc.MaxMessageLength)
}

// readLine reads a line without CRLF. Longer lines return errLineTooLong.
func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		// skip the rest of the line
		for errors.Is(err, bufio.ErrBufferFull) {
			_, err = r.ReadSlice('\n')
		}
		if err != nil {
			return "", err
		}
		return "", errLineTooLong
	}
	if err != nil {
		return "", err
	}

	line = line[:len(line)-1] // drop '\n'
	if n := len(line); n > 0 && line[n-1] == '\r' {
		line = line[:n-1]
	}

	return string(line), nil
}
