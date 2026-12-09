package config_test

import (
	"errors"
	"testing"

	"github.com/eduardokairalla1/netline/internal/config"
)

func TestDefaultIsValid(t *testing.T) {
	if err := config.Default().Validate(); err != nil {
		t.Fatalf("Default().Validate() = %v", err)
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
		{"zero send queue", func(c *config.Config) { c.Limits.SendQueue = 0 }},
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
