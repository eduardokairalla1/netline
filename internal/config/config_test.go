package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/eduardokairalla1/netline/internal/config"
)

// writeConfig writes content to a temporary file and returns its path.
func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "netline.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	return path
}

func TestDefaultIsValid(t *testing.T) {
	if err := config.Default().Validate(); err != nil {
		t.Fatalf("Default().Validate() = %v", err)
	}
}

func TestLoad(t *testing.T) {
	path := writeConfig(t, `
server:
  name: irc.example.com
  listen: "127.0.0.1:7000"
  motd: |
    Hello
    World
timeouts:
  registration: 30s
  ping_interval: 5m
  ping_timeout: 1m30s
  write: 10s
limits:
  send_queue: 4096
`)

	got, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := config.Config{
		Server: config.Server{
			Name:   "irc.example.com",
			Listen: "127.0.0.1:7000",
			MOTD:   "Hello\nWorld\n",
		},
		Timeouts: config.Timeouts{
			Registration: 30 * time.Second,
			PingInterval: 5 * time.Minute,
			PingTimeout:  90 * time.Second,
			Write:        10 * time.Second,
		},
		Limits: config.Limits{SendQueue: 4096},
	}
	if got != want {
		t.Fatalf("Load =\n%+v\nwant\n%+v", got, want)
	}
}

func TestLoadKeepsDefaults(t *testing.T) {
	path := writeConfig(t, "server:\n  name: irc.example.com\n")

	got, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := config.Default()
	want.Server.Name = "irc.example.com"
	if got != want {
		t.Fatalf("Load =\n%+v\nwant\n%+v", got, want)
	}
}

func TestLoadWithoutPath(t *testing.T) {
	got, err := config.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != config.Default() {
		t.Fatalf("Load(\"\") = %+v, want defaults", got)
	}
}

func TestLoadEmptyFile(t *testing.T) {
	got, err := config.Load(writeConfig(t, ""))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != config.Default() {
		t.Fatalf("Load = %+v, want defaults", got)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "unknown setting",
			content: "server:\n  port: 6667\n",
			want:    "field port not found",
		},
		{
			name:    "invalid duration",
			content: "timeouts:\n  write: soon\n",
			want:    "soon",
		},
		{
			name:    "wrong type",
			content: "limits:\n  send_queue: lots\n",
			want:    "lots",
		},
		{
			name:    "malformed yaml",
			content: "server: [",
			want:    "yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Load(writeConfig(t, tt.content))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := config.Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load error = %v, want os.ErrNotExist", err)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*config.Config)
	}{
		{"empty name", func(c *config.Config) { c.Server.Name = "" }},
		{
			"name with space",
			func(c *config.Config) { c.Server.Name = "net line" },
		},
		{"empty listen", func(c *config.Config) { c.Server.Listen = "" }},
		{
			"zero registration",
			func(c *config.Config) { c.Timeouts.Registration = 0 },
		},
		{"negative ping interval", func(c *config.Config) {
			c.Timeouts.PingInterval = -time.Second
		}},
		{
			"zero ping timeout",
			func(c *config.Config) { c.Timeouts.PingTimeout = 0 },
		},
		{"zero write", func(c *config.Config) { c.Timeouts.Write = 0 }},
		{"zero send queue", func(c *config.Config) { c.Limits.SendQueue = 0 }},
		{
			"send queue smaller than a message",
			func(c *config.Config) { c.Limits.SendQueue = 511 },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Default()
			tt.modify(&cfg)

			if err := cfg.Validate(); !errors.Is(err, config.ErrInvalid) {
				t.Fatalf("Validate() = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestLoadValidates(t *testing.T) {
	_, err := config.Load(writeConfig(t, "limits:\n  send_queue: 0\n"))
	if !errors.Is(err, config.ErrInvalid) {
		t.Fatalf("Load error = %v, want ErrInvalid", err)
	}
}

// The example file documents the defaults, so it must match them.
func TestExampleFileMatchesDefaults(t *testing.T) {
	got, err := config.Load("../../netline.example.yaml")
	if err != nil {
		t.Fatalf("Load example: %v", err)
	}
	if got != config.Default() {
		t.Fatalf("example config =\n%+v\nwant defaults\n%+v",
			got, config.Default())
	}
}
