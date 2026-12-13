package server

import (
	"errors"
	"io"
	"net"
)

// define common errors for the server
var (
	errLineTooLong   = errors.New("line too long")
	errSendQueueFull = errors.New("send queue full")
)

// isClosedErr returns true if err indicates that the connection is closed.
func isClosedErr(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed)
}
