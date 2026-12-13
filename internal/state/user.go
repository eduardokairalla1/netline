package state

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// Conn is where a user's messages are sent.
type Conn interface {
	Send(msg irc.Message)
}

// User is a connected user.
type User struct {
	conn Conn
	host string

	mu   sync.RWMutex
	nick string

	channels   map[*Channel]struct{}
	registered bool
	signOn     time.Time

	// last PRIVMSG or NOTICE, in Unix nanoseconds
	lastMessage atomic.Int64

	Username string
	Realname string
}

// NewUser returns a user with no nickname yet.
func NewUser(conn Conn, host string) *User {
	return &User{
		conn:     conn,
		host:     host,
		channels: make(map[*Channel]struct{}),
	}
}

// Nick returns the nickname, or "" before NICK.
func (u *User) Nick() string {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.nick
}

// setNick sets the nickname.
func (u *User) setNick(nick string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.nick = nick
}

// Host returns the user's hostname.
func (u *User) Host() string {
	return u.host
}

// Prefix returns nick!user@host.
func (u *User) Prefix() string {
	return u.Nick() + "!" + u.Username + "@" + u.host
}

// Send sends msg to the user.
func (u *User) Send(msg irc.Message) {
	u.conn.Send(msg)
}

// SignOn returns when the user registered.
func (u *User) SignOn() time.Time {
	return u.signOn
}

// MarkMessage records that the user sent a message, for the idle time.
func (u *User) MarkMessage() {
	u.lastMessage.Store(time.Now().UnixNano())
}

// Idle returns the time since the user's last message, or since sign-on.
func (u *User) Idle() time.Duration {
	last := u.signOn
	if ns := u.lastMessage.Load(); ns != 0 {
		last = time.Unix(0, ns)
	}
	return time.Since(last)
}
