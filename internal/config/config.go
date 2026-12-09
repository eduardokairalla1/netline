// Package config loads the Netline server configuration.
package config

// Config is the server configuration. Use Load or Default.
type Config struct {
	Server Server `yaml:"server"`
	Limits Limits `yaml:"limits"`
}

// Server holds the server identity and address.
type Server struct {
	Name   string `yaml:"name"`
	Listen string `yaml:"listen"`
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
		Limits: Limits{
			SendQueue: 64,
		},
	}
}
