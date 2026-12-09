// Command netline runs the Netline IRC server.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eduardokairalla1/netline/internal/server"
)

// run starts the server and returns the process exit code.
// 0 -> success
// 1 -> error
func run() int {
	addr := flag.String("addr", ":6667", "address to listen on")
	flag.Parse()

	// cancel the context on Ctrl+C (SIGINT) or SIGTERM
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// run the server until the context is canceled
	if err := server.New().ListenAndServe(ctx, *addr); err != nil {
		log.Printf("server error: %v", err)
		return 1
	}

	return 0
}

func main() {
	os.Exit(run())
}
