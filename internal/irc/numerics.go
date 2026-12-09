package irc

// Numeric replies. Err* are error replies sent to clients, not Go errors.
const (
	ErrUnknownCommand = "421"
	ErrNeedMoreParams = "461"
)
