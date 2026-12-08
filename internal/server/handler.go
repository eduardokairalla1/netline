package server

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"

	"github.com/eduardokairalla1/netline/internal/irc"
)

// handleConnection reads lines from the connection and acknowledges
// each line with "ACK: <line>".
func handleConnection(conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr()
	log.Printf("client connected: %s", remote)

	// read lines from the connection
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if line == "" {
			continue
		}

		// parse the line, skipping invalid messages
		msg, err := irc.Parse(line)
		if err != nil {
			log.Printf("invalid message (%s): %v: %q", remote, err, line)
			continue
		}

		// send an ack back to the client
		ack := fmt.Sprintf("ACK: %s %q\r\n", msg.Command, msg.Params)
		if _, err := io.WriteString(conn, ack); err != nil {
			log.Printf("write error (%s): %v", remote, err)
			return
		}
	}

	// check for scanner errors
	if err := scanner.Err(); err != nil {
		log.Printf("read error (%s): %v", remote, err)
	}

	// log the disconnection
	log.Printf("client disconnected: %s", remote)
}
