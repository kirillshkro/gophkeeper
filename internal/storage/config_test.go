// Package storage — tests for the Config validation.
package storage

import (
	"errors"
	"testing"

	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// validConfig returns a config that passes Validate().
func validConfig() *Config {
	return &Config{
		Type:    "sql",
		OwnerID: "owner",
		Key:     make([]byte, security.MasterKeyLen),
		Path:    "/tmp/db.sqlite",
		Format:  format.FormatJSON,
	}
}

// TestConfig_Validate checks every validation branch of Config.Validate.
func TestConfig_Validate(t *testing.T) {
	t.Helper()
	tests := []struct {
		name      string
		cfg       *Config
		wantError error
	}{
		{"valid", validConfig(), nil},
		{"nil config", nil, format.ErrConfigInvalid},
		{"empty type", func() *Config { c := validConfig(); c.Type = ""; return c }(), format.ErrConfigInvalid},
		{"empty owner", func() *Config { c := validConfig(); c.OwnerID = ""; return c }(), format.ErrConfigInvalid},
		{"bad key length", func() *Config { c := validConfig(); c.Key = []byte{1}; return c }(), format.ErrConfigInvalid},
		{"unknown format", func() *Config { c := validConfig(); c.Format = format.Format("bogus"); return c }(), format.ErrConfigInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantError == nil {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Validate() = %v, want %v", err, tt.wantError)
			}
		})
	}
}
