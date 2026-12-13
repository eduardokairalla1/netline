# Netline

An open-source IRC server designed for distributed networks.

## What is IRC?

IRC (Internet Relay Chat) is a text chat protocol from 1988. Users connect
to a server with an IRC client, join channels such as `#golang`, and talk to
everyone in the channel or to one user in private.

Servers connect to each other to form a network. The network is a spanning
tree: there is exactly one path between any two servers, and each message
follows it hop by hop until it reaches every user who should get it.

```
     ( alice )    ( bob )                                 ( carol )
          \         /                                         |
           \       /                                          |
         [ Server 1 ] ---------- [ Server 2 ] ---------- [ Server 3 ]
              |                     /     \                   |
              |                    /       \                  |
         [ Server 4 ]         ( dave )   ( erin )        [ Server 5 ]
            /    \                                            |
           /      \                                           |
     ( frank )  ( grace )                                 ( heidi )

     [ Server ]  an IRC server         ( nick )  a connected client
```

When alice writes to `#golang`, where carol also is, the message goes
`Server 1 → Server 2 → Server 3 → carol`. The protocol is plain text, one
message per line:

```
alice → Server 1:  PRIVMSG #golang :hello!
Server 3 → carol:  :alice!alice@host PRIVMSG #golang :hello!
```

Full protocol specification: https://www.rfc-editor.org/rfc/rfc1459.html

## Getting started

Requirements: [Go 1.27](https://go.dev/dl/) and `make`.

```sh
git clone https://github.com/eduardokairalla1/netline.git
cd netline
make run
```

The server listens on `127.0.0.1:6667`. Connect with any IRC client, for
example [irssi](https://irssi.org/):

```
/connect 127.0.0.1 6667
/join #netline
```

To build the binary only, run `make build`. It is written to `bin/netline`.

## Configuration

Netline reads a YAML file. Copy the example and edit it:

```sh
cp netline.example.yaml netline.yaml
make run CONFIG=netline.yaml
```

Every option is documented in [`netline.example.yaml`](netline.example.yaml):
server name and address, message of the day, timeouts and the send queue
limit. Options left out keep their default value.

Command-line flags:

| Flag | Description |
|---|---|
| `-config <path>` | Load the configuration from a YAML file |
| `-addr <host:port>` | Listen address, overrides `server.listen` |
| `-version` | Print the version and exit |

`make run` always passes `-addr`, set with `ADDR` (default
`127.0.0.1:6667`): `make run ADDR=0.0.0.0:6667`.

## Development

```sh
make test    # tests with the race detector
make lint    # golangci-lint
make check   # lint + test
```

Licensed under the [MIT License](LICENSE).
