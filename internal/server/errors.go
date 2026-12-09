package server

import "errors"

// define common errors for the server
var (
	errLineTooLong = errors.New("line too long")
)
