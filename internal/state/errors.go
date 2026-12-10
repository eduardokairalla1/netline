package state

import "errors"

// define common errors for the state
var (
	ErrNickInUse = errors.New("nickname in use")
)
