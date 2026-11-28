package storage

import (
	"fmt"

	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// Config describes the storage to create.
type Config struct {
	// Type is the storage type: sql, file or memory.
	Type string
	// OwnerID is the identifier of the storage owner; the storage is scoped
	// to this owner.
	OwnerID string
	// Key is the master key used to encrypt the item payloads.
	Key []byte
	// Path is the path of the storage: the database file (sql), the file
	// (file) or an empty string (memory).
	Path string
	// Format is the serialization format of the file storage. It is ignored
	// by the sql and memory storages.
	Format format.Format
}

// Validate checks the config. It returns ErrConfigInvalid when the storage
// type, the format or the key is invalid.
func (c *Config) Validate() error {
	if c == nil {
		return format.ErrConfigInvalid
	}
	if c.Type == "" {
		return fmt.Errorf("%w: storage type is empty", format.ErrConfigInvalid)
	}
	if c.OwnerID == "" {
		return fmt.Errorf("%w: owner id is empty", format.ErrConfigInvalid)
	}
	if len(c.Key) != security.MasterKeyLen {
		return fmt.Errorf("%w: invalid key length", format.ErrConfigInvalid)
	}
	if c.Format != "" && !c.Format.IsKnown() {
		return c.Format.Validate()
	}
	return nil
}
