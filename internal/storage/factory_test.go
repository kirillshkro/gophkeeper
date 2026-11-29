// Package storage — tests for the NewStorage factory.
package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// envDefault returns the value of the environment variable name or def when it
// is unset or empty.
func envDefault(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// TestNewStorage checks that the factory creates each adapter and that an
// unknown storage type fails with ErrUnknownStorageType.
func TestNewStorage(t *testing.T) {
	t.Helper()
	dir := t.TempDir()

	t.Run("sql", func(t *testing.T) {
		password := os.Getenv("SQL_PASSWORD")
		if password == "" {
			t.Skip("SQL_PASSWORD is not set; skipping SQL storage (needs PostgreSQL)")
		}
		dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			envDefault("SQL_USER", "postgres"), password,
			envDefault("SQL_HOST", "127.0.0.1"), envDefault("SQL_PORT", "5432"),
			envDefault("SQL_DB", "gophkeeper"))
		cfg := validConfig()
		cfg.Path = dsn
		s, err := NewStorage(cfg)
		if err != nil {
			t.Fatalf("NewStorage() = %v, want nil", err)
		}
		if s == nil {
			t.Fatalf("NewStorage(): nil storage")
		}
	})

	t.Run("file", func(t *testing.T) {
		cfg := validConfig()
		cfg.Type = "file"
		cfg.Path = filepath.Join(dir, "items.json")
		s, err := NewStorage(cfg)
		if err != nil {
			t.Fatalf("NewStorage() = %v, want nil", err)
		}
		if s == nil {
			t.Fatalf("NewStorage(): nil storage")
		}
	})

	t.Run("memory", func(t *testing.T) {
		cfg := validConfig()
		cfg.Type = "memory"
		cfg.Path = ""
		s, err := NewStorage(cfg)
		if err != nil {
			t.Fatalf("NewStorage() = %v, want nil", err)
		}
		if s == nil {
			t.Fatalf("NewStorage(): nil storage")
		}
	})

	t.Run("unknown type", func(t *testing.T) {
		cfg := validConfig()
		cfg.Type = "bogus"
		_, err := NewStorage(cfg)
		if !errors.Is(err, format.ErrUnknownStorageType) {
			t.Fatalf("NewStorage() = %v, want ErrUnknownStorageType", err)
		}
	})

	t.Run("invalid config", func(t *testing.T) {
		cfg := validConfig()
		cfg.Type = ""
		_, err := NewStorage(cfg)
		if !errors.Is(err, format.ErrConfigInvalid) {
			t.Fatalf("NewStorage() = %v, want ErrConfigInvalid", err)
		}
	})
}
