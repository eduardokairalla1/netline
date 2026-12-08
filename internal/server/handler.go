package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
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

		// send an ack back to the client
		if _, err := fmt.Fprintf(conn, "ACK: %s\r\n", line); err != nil {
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
