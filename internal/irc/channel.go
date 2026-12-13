package irc

import "strings"

// MaxChannelLength is the maximum length of a channel name in bytes.
const MaxChannelLength = 50

// IsValidChannel reports whether name is a valid channel name.
func IsValidChannel(name string) bool {
	return len(name) > 1 && len(name) <= MaxChannelLength &&
		name[0] == '#' &&
		!strings.ContainsAny(name, " ,\x07"+forbiddenChars)
}

// FoldChannel returns name in lower case, for comparisons.
func FoldChannel(name string) string {
	return strings.ToLower(name)
}
