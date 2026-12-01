package config

import (
	"time"

	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// StorageType represents the type of data storage.
type StorageType string

const (
	// StorageSQL uses a relational database (PostgreSQL).
	StorageSQL StorageType = "sql"
	// StorageFile uses a local file for persistence.
	StorageFile StorageType = "file"
	// StorageMemory uses an in-memory store (volatile).
	StorageMemory StorageType = "memory"
)

// IsKnown reports whether st is a supported storage type.
func (st StorageType) IsKnown() bool {
	switch st {
	case StorageSQL, StorageFile, StorageMemory:
		return true
	default:
		return false
	}
}

// Format is the serialization format for file storage.
//
// It aliases format.Format from the storage package so that the configuration
// validation shares the same format types as the storage factory.
type Format = format.Format

const (
	// FormatJSON stores items in a JSON document.
	FormatJSON = format.FormatJSON
	// FormatBinary stores items in a compact binary format.
	FormatBinary = format.FormatBinary
)

// ServerConfig holds the configuration for the GophKeeper server.
//
// Fields:
//
//	ListenAddr — network address and port the server listens on.
//	Storage    — storage type (sql, file, memory) and its parameters.
//	TLS        — TLS certificate and key paths (empty to disable).
//	TokenTTL   — lifetime of authentication tokens.
//	RateLimit  — maximum requests per window and window duration.
//	DataLimit  — maximum allowed size of a single data item.
type ServerConfig struct {
	// ListenAddr is the address the server listens on, e.g. ":8080".
	ListenAddr string
	// StorageType is the storage backend: sql, file, or memory.
	StorageType StorageType
	// StoragePath is the path to the storage: database DSN, file path,
	// or empty for memory.
	StoragePath string
	// Format is the serialization format for file storage.
	Format Format
	// TLSCert is the path to the TLS certificate file.
	TLSCert string
	// TLSKey is the path to the TLS private key file.
	TLSKey string
	// TokenTTL is the lifetime of authentication tokens.
	TokenTTL time.Duration
	// RateLimitMax is the maximum number of requests per window.
	RateLimitMax int
	// RateLimitWindow is the duration of the rate-limit window.
	RateLimitWindow time.Duration
	// DataLimit is the maximum size in bytes of a single data item.
	DataLimit int64
}

// ClientConfig holds the configuration for the GophKeeper client.
//
// Fields:
//
//	ServerAddr — address of the remote GophKeeper server.
//	Storage    — local storage type (sql, file, memory) and its parameters.
//	Token      — authentication token (loaded from file or flags).
//	Sync       — synchronization interval and HTTP timeout.
type ClientConfig struct {
	// ServerAddr is the URL of the remote GophKeeper server.
	ServerAddr string
	// StorageType is the local storage backend: sql, file, or memory.
	StorageType StorageType
	// StoragePath is the path to the local storage.
	StoragePath string
	// Format is the serialization format for file storage.
	Format Format
	// Token is the authentication token. It must never be logged.
	Token string
	// SyncInterval is the interval between synchronizations.
	SyncInterval time.Duration
	// HTTPTimeout is the timeout for HTTP requests to the server.
	HTTPTimeout time.Duration
}
