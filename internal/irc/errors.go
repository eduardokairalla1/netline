package irc

import "errors"

// define common errors for message parsing and validation
var (
	ErrEmptyMessage   = errors.New("irc: empty message")
	ErrMessageTooLong = errors.New("irc: message too long")
	ErrMissingCommand = errors.New("irc: missing command")
	ErrInvalidCommand = errors.New("irc: invalid command")
	ErrTooManyParams  = errors.New("irc: too many params")
	ErrForbiddenChar  = errors.New("irc: forbidden character (NUL, CR or LF)")
	ErrInvalidPrefix  = errors.New("irc: invalid prefix")
	ErrInvalidParam   = errors.New("irc: invalid param")
)
