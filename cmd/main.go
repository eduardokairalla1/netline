// Command netline runs the Netline IRC server.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server"
)

// run starts the server and returns the process exit code.
// 0 -> success
// 1 -> error
func run() int {
	// parse command-line flags
	configPath := flag.String("config", "", "path to the YAML config file")
	addr := flag.String("addr", "", "address to listen on (overrides config)")
	flag.Parse()

	// load the configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Printf("%v", err)
		return 1
	}

	// -addr flag is set: override the config file's listen address
	if *addr != "" {
		cfg.Server.Listen = *addr
	}

	// cancel the context on Ctrl+C (SIGINT) or SIGTERM
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// run the server until the context is canceled
	if err := server.New(cfg).ListenAndServe(ctx); err != nil {
		log.Printf("server error: %v", err)
		return 1
	}

	return 0
}

func main() {
	os.Exit(run())
}
