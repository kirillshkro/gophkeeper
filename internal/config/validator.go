package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

// Validate checks whether cfg is a well-formed server configuration.
//
// It returns ErrConfigInvalid when:
//   - ListenAddr is empty
//   - StorageType is unknown
//   - TokenTTL is zero or negative
//   - RateLimitMax is non-positive
//   - DataLimit is non-positive
//   - TLS cert/key are set but one is missing
//   - Format is set but unknown (only for file storage)
func ValidateServer(cfg ServerConfig) error {
	if cfg.ListenAddr == "" {
		return fmt.Errorf("%w: listen_addr is empty", ErrConfigInvalid)
	}
	if !cfg.StorageType.IsKnown() {
		return fmt.Errorf("%w: storage type %q", ErrConfigInvalid, cfg.StorageType)
	}
	if cfg.TokenTTL <= 0 {
		return fmt.Errorf("%w: token_ttl must be positive", ErrConfigInvalid)
	}
	if cfg.RateLimitMax <= 0 {
		return fmt.Errorf("%w: rate_limit_max must be positive", ErrConfigInvalid)
	}
	if cfg.DataLimit <= 0 {
		return fmt.Errorf("%w: data_limit must be positive", ErrConfigInvalid)
	}
	if (cfg.TLSCert != "" || cfg.TLSKey != "") &&
		(cfg.TLSCert == "" || cfg.TLSKey == "") {
		return fmt.Errorf("%w: tls cert and key must be both set or both empty", ErrConfigInvalid)
	}
	if cfg.StorageType == StorageFile && !cfg.Format.IsKnown() {
		return fmt.Errorf("%w: format %q is unknown for file storage", ErrConfigInvalid, cfg.Format)
	}
	return nil
}

// Validate checks whether cfg is a well-formed client configuration.
//
// It returns ErrConfigInvalid when:
//   - ServerAddr is empty or not a valid URL
//   - StorageType is unknown
//   - SyncInterval is zero or negative
//   - HTTPTimeout is zero or negative
//   - Format is set but unknown (only for file storage)
func ValidateClient(cfg ClientConfig) error {
	if cfg.ServerAddr == "" {
		return fmt.Errorf("%w: server_addr is empty", ErrConfigInvalid)
	}
	if _, err := url.ParseRequestURI(cfg.ServerAddr); err != nil {
		return fmt.Errorf("%w: server_addr is not a valid URL: %w", ErrConfigInvalid, err)
	}
	if !cfg.StorageType.IsKnown() {
		return fmt.Errorf("%w: storage type %q", ErrConfigInvalid, cfg.StorageType)
	}
	if cfg.SyncInterval <= 0 {
		return fmt.Errorf("%w: sync_interval must be positive", ErrConfigInvalid)
	}
	if cfg.HTTPTimeout <= 0 {
		return fmt.Errorf("%w: http_timeout must be positive", ErrConfigInvalid)
	}
	if cfg.StorageType == StorageFile && !cfg.Format.IsKnown() {
		return fmt.Errorf("%w: format %q is unknown for file storage", ErrConfigInvalid, cfg.Format)
	}
	return nil
}

// MergeServerEnv overlays environment variables onto cfg.
//
// Supported variables (non-empty values override cfg fields):
//
//	GOPHK_SERVER_ADDR    — listen address
//	GOPHK_TOKEN_TTL      — token TTL (duration string)
//	GOPHK_RATE_LIMIT_MAX — rate limit max
//	GOPHK_DATA_LIMIT     — data limit in bytes
//	GOPHK_STORAGE_TYPE   — storage type
//	GOPHK_STORAGE_PATH   — storage path
//	GOPHK_STORAGE_FORMAT — storage format
//	GOPHK_TLS_CERT       — TLS certificate path
//	GOPHK_TLS_KEY        — TLS key path
func MergeServerEnv(cfg *ServerConfig) {
	if v := getenv("GOPHK_SERVER_ADDR"); v != "" {
		cfg.ListenAddr = v
	}
	if v := getenv("GOPHK_TOKEN_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.TokenTTL = d
		}
	}
	if v := getenv("GOPHK_RATE_LIMIT_MAX"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.RateLimitMax = n
		}
	}
	if v := getenv("GOPHK_DATA_LIMIT"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.DataLimit = n
		}
	}
	if v := getenv("GOPHK_STORAGE_TYPE"); v != "" {
		cfg.StorageType = StorageType(v)
	}
	if v := getenv("GOPHK_STORAGE_PATH"); v != "" {
		cfg.StoragePath = v
	}
	if v := getenv("GOPHK_STORAGE_FORMAT"); v != "" {
		cfg.Format = Format(v)
	}
	if v := getenv("GOPHK_TLS_CERT"); v != "" {
		cfg.TLSCert = v
	}
	if v := getenv("GOPHK_TLS_KEY"); v != "" {
		cfg.TLSKey = v
	}
}

// MergeClientEnv overlays environment variables onto cfg.
//
// Supported variables (non-empty values override cfg fields):
//
//	GOPHK_SERVER_ADDR    — server address
//	GOPHK_STORAGE_TYPE   — storage type
//	GOPHK_STORAGE_PATH   — storage path
//	GOPHK_STORAGE_FORMAT — storage format
//	GOPHK_TOKEN          — authentication token
//	GOPHK_SYNC_INTERVAL  — sync interval (duration string)
//	GOPHK_HTTP_TIMEOUT   — HTTP timeout (duration string)
func MergeClientEnv(cfg *ClientConfig) {
	if v := getenv("GOPHK_SERVER_ADDR"); v != "" {
		cfg.ServerAddr = v
	}
	if v := getenv("GOPHK_STORAGE_TYPE"); v != "" {
		cfg.StorageType = StorageType(v)
	}
	if v := getenv("GOPHK_STORAGE_PATH"); v != "" {
		cfg.StoragePath = v
	}
	if v := getenv("GOPHK_STORAGE_FORMAT"); v != "" {
		cfg.Format = Format(v)
	}
	if v := getenv("GOPHK_TOKEN"); v != "" {
		cfg.Token = v
	}
	if v := getenv("GOPHK_SYNC_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.SyncInterval = d
		}
	}
	if v := getenv("GOPHK_HTTP_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.HTTPTimeout = d
		}
	}
}

// getenv returns the value of the environment variable name or "" when
// unset or empty.
func getenv(name string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return ""
}
