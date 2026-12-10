// Package config loads the Netline server configuration.
package config

import (
	"time"
)

// Config is the server configuration. Use Load or Default.
type Config struct {
	Server   Server   `yaml:"server"`
	Timeouts Timeouts `yaml:"timeouts"`
	Limits   Limits   `yaml:"limits"`
}

// Server holds the server identity and address.
type Server struct {
	Name   string `yaml:"name"`
	Listen string `yaml:"listen"`
}

// Timeouts controls how long the server waits for clients.
type Timeouts struct {
	Write time.Duration `yaml:"write"`
}

// Limits bounds what a single client can use.
type Limits struct {
	SendQueue int `yaml:"send_queue"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		Server: Server{
			Name:   "netline",
			Listen: ":6667",
		},
		Timeouts: Timeouts{
			Write: 15 * time.Second,
		},
		Limits: Limits{
			SendQueue: 64,
		},
	}
}
