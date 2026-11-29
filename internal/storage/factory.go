package storage

import (
	"fmt"
	"log/slog"

	"github.com/kirillshkro/gophkeeper/internal/storage/file"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
	"github.com/kirillshkro/gophkeeper/internal/storage/memory"
	"github.com/kirillshkro/gophkeeper/internal/storage/sql"
)

// NewStorage creates the storage described by cfg. It returns the storage
// and nil, or an error: ErrConfigInvalid when the config is invalid,
// ErrUnknownStorageType when the storage type is unknown and an adapter
// error otherwise.
func NewStorage(cfg *Config) (Storage, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	switch cfg.Type {
	case "sql":
		return sql.New(cfg.Path, cfg.Key, cfg.OwnerID, slog.Default())
	case "file":
		return file.New(cfg.Path, cfg.Format, cfg.Key, cfg.OwnerID, slog.Default())
	case "memory":
		return memory.New(cfg.Key, cfg.OwnerID, slog.Default()), nil
	default:
		return nil, fmt.Errorf("%w: %s", format.ErrUnknownStorageType, cfg.Type)
	}
}
