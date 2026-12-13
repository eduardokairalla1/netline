package state

import "errors"

// define common errors for the state
var (
	ErrNickInUse     = errors.New("nickname in use")
	ErrNoSuchChannel = errors.New("no such channel")
	ErrNotOnChannel  = errors.New("not on channel")
)
