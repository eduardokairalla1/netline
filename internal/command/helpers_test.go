package command_test

import (
	"testing"

	"github.com/eduardokairalla1/netline/internal/command"
	"github.com/eduardokairalla1/netline/internal/config"
	"github.com/eduardokairalla1/netline/internal/server/servertest"
	"github.com/eduardokairalla1/netline/internal/state"
)

// startServer runs a server with the IRC commands on a random port.
func startServer(
	t *testing.T, cfg config.Config,
) (addr string, shutdown func()) {
	t.Helper()
	return servertest.Start(t, cfg, command.New(cfg, state.New()))
}
