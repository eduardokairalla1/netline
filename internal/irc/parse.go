package irc

import "strings"

// Parse parses a single line into a Message.
//
// IRCv3 message tags ("@key=value ...") are not supported yet and are skipped.
func Parse(line string) (Message, error) {
	line = strings.TrimRight(line, "\r\n")

	if len(line)+len("\r\n") > MaxMessageLength {
		return Message{}, ErrMessageTooLong
	}
	if strings.Trim(line, " ") == "" {
		return Message{}, ErrEmptyMessage
	}
	if strings.ContainsAny(line, forbiddenChars) {
		return Message{}, ErrForbiddenChar
	}

	if strings.HasPrefix(line, "@") {
		_, line, _ = strings.Cut(line, " ")
	}
	line = strings.TrimLeft(line, " ")

	var msg Message
	if strings.HasPrefix(line, ":") {
		msg.Prefix, line, _ = strings.Cut(line[1:], " ")
		line = strings.TrimLeft(line, " ")
	}

	command, rest, _ := strings.Cut(line, " ")
	if command == "" {
		return Message{}, ErrMissingCommand
	}
	if !isValidCommand(command) {
		return Message{}, ErrInvalidCommand
	}
	msg.Command = strings.ToUpper(command)

	params, err := parseParams(rest)
	if err != nil {
		return Message{}, err
	}
	msg.Params = params

	return msg, nil
}

// parseParams parses the parameters from a message line, returning an error
// if there are too many parameters.
func parseParams(s string) ([]string, error) {
	var params []string

	for {
		s = strings.TrimLeft(s, " ")
		if s == "" {
			return params, nil
		}
		if len(params) == MaxParams {
			return nil, ErrTooManyParams
		}

		if s[0] == ':' {
			return append(params, s[1:]), nil
		}

		var param string
		param, s, _ = strings.Cut(s, " ")
		params = append(params, param)
	}
}

// isValidCommand reports whether s is letters only or three digits.
func isValidCommand(s string) bool {
	if len(s) == 3 && isDigit(s[0]) && isDigit(s[1]) && isDigit(s[2]) {
		return true
	}

	for i := range len(s) {
		if !isLetter(s[i]) {
			return false
		}
	}

	return true
}
