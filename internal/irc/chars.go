package irc

import "strings"

// isDigit returns true if the byte is a digit (0-9).
func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// isLetter returns true if the byte is a letter (a-z or A-Z).
func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// isSpecial returns true for the nickname specials: [ ] \ ` _ ^ { | }
func isSpecial(c byte) bool {
	return strings.IndexByte("[]\\`_^{|}", c) >= 0
}
