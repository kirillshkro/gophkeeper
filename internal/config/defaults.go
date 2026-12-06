package config

import (
	"time"
)

// DefaultServerConfig returns the default server configuration.
//
// The defaults let the server run out of the box: it listens on :8080,
// keeps the items in memory and issues tokens for a day. The values mirror
// the defaults of LoadServerConfig so that a run without a configuration
// file behaves the same as a run with an empty one.
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		ListenAddr:      ":8080",
		StorageType:     StorageMemory,
		StoragePath:     "",
		Format:          FormatJSON,
		TokenTTL:        24 * time.Hour,
		RateLimitMax:    100,
		RateLimitWindow: time.Minute,
		DataLimit:       1 << 20,
	}
}
