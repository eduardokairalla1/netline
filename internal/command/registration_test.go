package command_test

import (
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
	"github.com/eduardokairalla1/netline/internal/version"
)

func TestRegistration(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("NICK edu\r\nUSER edu 0 * :Eduardo\r\n")
	c.Expect(":netline 001 edu " +
		":Welcome to the Netline IRC Network edu!edu@127.0.0.1\r\n")
	c.ExpectPrefix(":netline 002 edu :Your host is netline")
	c.ExpectPrefix(":netline 003 edu :This server was created ")
	c.Expect(":netline 004 edu netline " + version.String() + " i nt\r\n")
	c.Expect(":netline 005 edu CASEMAPPING=ascii CHANNELLEN=50 " +
		"CHANTYPES=# NICKLEN=30 SAFELIST TOPICLEN=390 USERLEN=10 " +
		":are supported by this server\r\n")
	c.Expect(":netline 422 edu :MOTD File is missing\r\n")
}

func TestRegistrationUserBeforeNick(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("USER edu 0 * :Eduardo\r\nNICK edu\r\n")
	c.ExpectPrefix(":netline 001 edu ")
}

func TestNickErrors(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: "no nickname",
			line: "NICK\r\n",
			want: ":netline 431 * :No nickname given\r\n",
		},
		{
			name: "erroneous nickname",
			line: "NICK 1edu\r\n",
			want: ":netline 432 * 1edu :Erroneous nickname\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, _ := startServer(t, config.Default())
			c := servertest.Dial(t, addr)

			c.Send(tt.line)
			c.Expect(tt.want)
		})
	}
}

func TestNickInUse(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	first := servertest.Dial(t, addr)
	register(first, "edu")

	second := servertest.Dial(t, addr)

	// nicknames are case-insensitive
	second.Send("NICK EDU\r\n")
	second.Expect(":netline 433 * EDU :Nickname is already in use\r\n")
}

func TestNickReleasedOnDisconnect(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	first := servertest.Dial(t, addr)
	register(first, "edu")

	first.Send("QUIT\r\n")
	first.ExpectPrefix("ERROR ")
	first.ExpectEOF()

	second := servertest.Dial(t, addr)
	register(second, "edu")
}

func TestNickChangeAfterRegistration(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)
	register(c, "edu")

	c.Send("NICK eduardo\r\n")
	c.Expect(":edu!edu@127.0.0.1 NICK eduardo\r\n")

	// the old nickname is free again
	other := servertest.Dial(t, addr)
	register(other, "edu")
}

func TestUserErrors(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: "not enough parameters",
			line: "USER edu 0 *\r\n",
			want: ":netline 461 * USER :Not enough parameters\r\n",
		},
		{
			name: "invalid username",
			line: "USER e@du 0 * :Eduardo\r\n",
			want: ":netline 468 * :Your username is invalid\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, _ := startServer(t, config.Default())
			c := servertest.Dial(t, addr)

			c.Send(tt.line)
			c.Expect(tt.want)
		})
	}
}

func TestUserAfterRegistration(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)
	register(c, "edu")

	c.Send("USER edu 0 * :Eduardo\r\n")
	c.Expect(":netline 462 edu :You may not reregister\r\n")
}

func TestCommandsBeforeRegistration(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("PRIVMSG #go :hi\r\n")
	c.Expect(":netline 451 * :You have not registered\r\n")
}

func TestUnknownCommand(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)
	register(c, "edu")

	c.Send("FOO bar\r\n")
	c.Expect(":netline 421 edu FOO :Unknown command\r\n")
}

func TestCapNegotiation(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("CAP LS 302\r\n")
	c.Expect(":netline CAP * LS :\r\n")

	c.Send("CAP REQ :multi-prefix sasl\r\n")
	c.Expect(":netline CAP * NAK :multi-prefix sasl\r\n")

	// registration waits for CAP END: PING is answered, no welcome yet
	c.Send("NICK edu\r\nUSER edu 0 * :Eduardo\r\nPING x\r\n")
	c.Expect(":netline PONG netline x\r\n")

	c.Send("CAP END\r\n")
	c.ExpectPrefix(":netline 001 edu ")
}

func TestCapInvalidSubcommand(t *testing.T) {
	addr, _ := startServer(t, config.Default())
	c := servertest.Dial(t, addr)

	c.Send("CAP FOO\r\n")
	c.Expect(":netline 410 * FOO :Invalid CAP command\r\n")
}
