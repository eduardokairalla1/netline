# Roadmap — Netline

## Stage 0 — Server foundation
- [x] `main` returns the correct exit code and logs the error
- [x] Port configurable via flag (default `:6667`)
- [x] `Accept` loop handles a closed listener
- [x] Handler reads multiple lines per connection (`bufio.Scanner`, `\r\n`)
- [x] `.gitignore`
- [x] Context canceled on SIGINT/SIGTERM closes the listener

## Stage 1 — Message parser
- [x] `Message` struct (prefix, command, params)
- [x] Parse an IRC line (including the `:trailing` parameter)
- [x] Serialize a `Message` back to text
- [x] 512-byte message limit
- [x] Table-driven parser tests

## Stage 2 — Client
- [x] `Client` struct (conn, outbound queue)
- [x] Writer goroutine with a buffered outbound channel
- [x] `Client.Send` as the only write path (adds CRLF, calls `Validate`)
- [x] Disconnect slow clients when the outbound buffer is full
- [x] Clean disconnect (close conn, stop goroutines)
- [x] Limit incoming lines to 512 bytes in the reader
- [x] On shutdown, close client connections and wait for their goroutines
- [x] Server tests with `net.Pipe` and `127.0.0.1:0`

## Stage 3 — Registration
- [x] Registration state in `Client` (nick, user, registered)
- [x] `NICK`
- [x] `USER`
- [x] Welcome replies (`001`–`004`)
- [x] Registration errors (invalid nick, nick in use, not registered)
- [x] `CAP LS` / `CAP END` (empty capability list, for modern clients)
- [x] `PING` / `PONG`
- [x] `QUIT`
- [x] Registration timeout (drop clients that never finish `NICK`/`USER`)
- [x] `QUIT` and timeouts flush an `ERROR` line before closing
- [x] Idle timeout (keepalive goroutine + server PING)

## Stage 3.5 — Configuration
- [x] `internal/config` package (struct, defaults, validation)
- [x] YAML config file (`-config`), unknown settings are an error
- [x] `-addr` flag overrides the file
- [x] `netline.example.yaml`, tested against the defaults
- [ ] Environment variables (when needed: Docker, secrets)

## Stage 4 — Server state
- [x] Split packages: `server` (transport), `command` (IRC rules),
      `state` (shared state)
- [x] `server.Handler` / `server.Session` interfaces
- [x] `state.State` with domain methods (`ClaimNick`, `RemoveUser`)
- [x] Users by nick, safe for concurrent use (mutex)
- [x] Channel map with domain methods (`Join`, `Part`, `Members`)
- [x] Find a user by nick (for `PRIVMSG`)

## Stage 5 — Messaging and channels
- [x] `PRIVMSG` to a user
- [x] `JOIN` / `PART`
- [x] `PRIVMSG` to a channel
- [x] `NAMES` (split to fit 512 bytes)
- [x] `TOPIC`
- [x] `NOTICE`
- [x] Broadcast `NICK` and `QUIT` (with the disconnect reason) to peers
- [x] Send queue limit in bytes (~100 KB, like ircd SendQ) instead of lines
- [x] Send large replies gradually as the client reads them
      (`Client.SendBatch`, used by `NAMES`; `LIST` will use it too)

## Stage 6 — Queries
- [x] `WHO` (a channel or a nick; no wildcard masks yet)
- [x] `WHOIS` (user, channels, server, idle and sign-on time)
- [x] `LIST` (sent gradually; `SAFELIST` in ISUPPORT)
- [x] `MOTD` (text from the config)
- [x] Unregistered users are invisible to other users

## Stage 7 — Channel management
- [ ] Channel creator becomes operator (`@`); new channels are `+nt`
- [ ] Channel `MODE`: `+t` `+n` `+m` `+i` `+k` `+l`, `+o` `+v`, `+b` (bans)
- [ ] User `MODE`: `+i`
- [ ] `KICK`, `INVITE`
- [ ] Prefixes in `NAMES`/`WHO` (`@`, `+`) and ISUPPORT (`PREFIX`,
      `CHANMODES`)
- [ ] Base channels from the config (always exist, default topic and modes)

## Stage 8 — Robustness
- [ ] Max total connections
- [ ] Max connections per IP
- [ ] Flood control (messages per second per client)
- [ ] Shutdown timeout (force close after a deadline)
- [ ] Structured logging

## Stage 9 — IRCv3
- [ ] Message tags in `Message` (parse, escape, serialize)
- [ ] Separate length limits for tags (8191 bytes) and the rest (512 bytes)
- [ ] `CAP` negotiation (`LS`, `REQ`, `ACK`, `NAK`, `END`)
- [ ] `message-tags`
- [ ] `server-time`
- [ ] `echo-message`
- [ ] Test with real clients (irssi, WeeChat, HexChat)

## Stage 10 — Accounts and authentication
- [ ] Persistent `Store` interface (in-memory + SQLite/Redis)
- [ ] Accounts: register, verify, password hashing (argon2id)
- [ ] `sasl` (PLAIN) login during registration
- [ ] Nick protection: registered nicks require the account
- [ ] Registered channels: owner by account, auto-op, persistent topic,
      modes and bans

## Stage 11 — Security and anonymity
- [ ] TLS on port 6697 (and STS to upgrade plain-text clients)
- [ ] Client certificates: certificate fingerprint login (`SASL EXTERNAL`)
- [ ] Host cloaking: never show a user's real IP to other users
- [ ] Minimal logging: no IPs or message content by default
- [ ] Tor onion service (`.onion` address for the server)
- [ ] Tor users: accept connections from Tor, optionally require SASL to
      limit abuse
- [ ] Review: what the server can and cannot protect (end-to-end message
      encryption needs client support, e.g. OTR)

## Stage 12 — Server linking (distributed network)
- [ ] Server-to-server connections: link config, password handshake
- [ ] Unique IDs for servers (SID) and users (UID), so nicks can change
      without races
- [ ] Burst on link: send users, channels, topics and modes
- [ ] Propagate `NICK`, `JOIN`, `PART`, `QUIT`, `PRIVMSG`, `NOTICE`,
      `TOPIC`, `MODE` and `KICK` along the spanning tree
- [ ] Route messages to remote users through the right link
- [ ] Nick and channel timestamps to resolve collisions
- [ ] Netsplit and netjoin: quit and rejoin users of a lost server
- [ ] Test with three or more linked servers
