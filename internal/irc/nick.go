package irc

import "strings"

const (
	// MaxNickLength is the maximum length of a nickname in bytes.
	MaxNickLength = 30

	// MaxUserLength is the maximum length of a username in bytes.
	MaxUserLength = 10
)

// IsValidNick reports whether nick is a valid nickname (RFC 2812).
func IsValidNick(nick string) bool {
	if nick == "" || len(nick) > MaxNickLength {
		return false
	}
	if !isLetter(nick[0]) && !isSpecial(nick[0]) {
		return false
	}

	for i := 1; i < len(nick); i++ {
		c := nick[i]
		if !isLetter(c) && !isDigit(c) && !isSpecial(c) && c != '-' {
			return false
		}
	}

	return true
}

// IsValidUser reports whether user is a valid username.
func IsValidUser(user string) bool {
	return user != "" && len(user) <= MaxUserLength &&
		!strings.ContainsAny(user, "!@ "+forbiddenChars)
}

// FoldNick returns nick in lower case, for comparisons (ascii casemapping).
func FoldNick(nick string) string {
	return strings.ToLower(nick)
}
