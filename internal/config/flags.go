package config

import (
	"flag"
	"fmt"
	"strconv"
	"time"
)

// flagValues returns the values of the flags that were explicitly set on
// flags. Flags that were not set are not included in the map.
func flagValues(flags *flag.FlagSet) map[string]string {
	values := make(map[string]string)
	flags.Visit(func(f *flag.Flag) {
		values[f.Name] = f.Value.String()
	})
	return values
}

// MergeServerFlags overlays explicitly set CLI flags onto cfg.
//
// Only flags that were actually changed override the current values, so the
// resulting priority is: flags > environment variables > file.
//
// Supported flags (the same names as the INI keys):
//
//	listen_addr       — listen address
//	token_ttl          — token TTL (duration string)
//	rate_limit_max     — rate limit max
//	rate_limit_window  — rate limit window (duration string)
//	data_limit         — data limit in bytes
//	storage_type       — storage type
//	storage_path       — storage path
//	storage_format     — storage format
//	tls_cert           — TLS certificate path
//	tls_key            — TLS key path
//
// It returns ErrConfigInvalid when a value is present but cannot be parsed.
func MergeServerFlags(cfg *ServerConfig, flags *flag.FlagSet) error {
	values := flagValues(flags)
	if v, ok := values["listen_addr"]; ok {
		cfg.ListenAddr = v
	}
	if v, ok := values["token_ttl"]; ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("%w: invalid token_ttl %q", ErrConfigInvalid, v)
		}
		cfg.TokenTTL = d
	}
	if v, ok := values["rate_limit_max"]; ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("%w: invalid rate_limit_max %q", ErrConfigInvalid, v)
		}
		cfg.RateLimitMax = n
	}
	if v, ok := values["rate_limit_window"]; ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("%w: invalid rate_limit_window %q", ErrConfigInvalid, v)
		}
		cfg.RateLimitWindow = d
	}
	if v, ok := values["data_limit"]; ok {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("%w: invalid data_limit %q", ErrConfigInvalid, v)
		}
		cfg.DataLimit = n
	}
	if v, ok := values["storage_type"]; ok {
		cfg.StorageType = StorageType(v)
	}
	if v, ok := values["storage_path"]; ok {
		cfg.StoragePath = v
	}
	if v, ok := values["storage_format"]; ok {
		cfg.Format = Format(v)
	}
	if v, ok := values["tls_cert"]; ok {
		cfg.TLSCert = v
	}
	if v, ok := values["tls_key"]; ok {
		cfg.TLSKey = v
	}
	return nil
}

// MergeClientFlags overlays explicitly set CLI flags onto cfg.
//
// Only flags that were actually changed override the current values, so the
// resulting priority is: flags > environment variables > file.
//
// Supported flags (the same names as the INI keys):
//
//	server_addr      — address of the remote server
//	storage_type     — storage type
//	storage_path     — storage path
//	storage_format   — storage format
//	token            — authentication token
//	sync_interval    — sync interval (duration string)
//	http_timeout     — HTTP timeout (duration string)
//
// It returns ErrConfigInvalid when a value is present but cannot be parsed.
func MergeClientFlags(cfg *ClientConfig, flags *flag.FlagSet) error {
	values := flagValues(flags)
	if v, ok := values["server_addr"]; ok {
		cfg.ServerAddr = v
	}
	if v, ok := values["storage_type"]; ok {
		cfg.StorageType = StorageType(v)
	}
	if v, ok := values["storage_path"]; ok {
		cfg.StoragePath = v
	}
	if v, ok := values["storage_format"]; ok {
		cfg.Format = Format(v)
	}
	if v, ok := values["token"]; ok {
		cfg.Token = v
	}
	if v, ok := values["sync_interval"]; ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("%w: invalid sync_interval %q", ErrConfigInvalid, v)
		}
		cfg.SyncInterval = d
	}
	if v, ok := values["http_timeout"]; ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("%w: invalid http_timeout %q", ErrConfigInvalid, v)
		}
		cfg.HTTPTimeout = d
	}
	return nil
}
