package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// iniSection stores key-value pairs parsed from an INI section.
type iniSection struct {
	name  string
	items map[string]string
}

type IniFile map[string]*iniSection

// parseINI reads the file at path and returns a map of section name to
// key-value pairs. It returns ErrConfigMissing when the file does not exist
// and ErrConfigInvalid for malformed sections.
func parseINI(path string) (IniFile, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %w", ErrConfigMissing, err)
		}
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer func() { _ = f.Close() }()

	sections := make(IniFile)
	var current *iniSection

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments.
		if line == "" || line[0] == ';' || line[0] == '#' {
			continue
		}

		// Section header.
		if line[0] == '[' {
			close := strings.LastIndex(line, "]")
			if close < 1 {
				return nil, fmt.Errorf("%w: malformed section header", ErrConfigInvalid)
			}
			name := strings.TrimSpace(line[1:close])
			current = &iniSection{name: name, items: make(map[string]string)}
			sections[name] = current
			continue
		}

		// Key-value pair.
		if current == nil {
			return nil, fmt.Errorf("%w: key outside section", ErrConfigInvalid)
		}
		idx := strings.Index(line, "=")
		if idx < 1 {
			return nil, fmt.Errorf("%w: malformed line", ErrConfigInvalid)
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		current.items[key] = val
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	return sections, nil
}

// getStr returns the string value for key in section, or def when absent.
func getStr(s *iniSection, key, def string) string {
	if s == nil {
		return def
	}
	if v, ok := s.items[key]; ok {
		return v
	}
	return def
}

// getDuration returns the duration for key in section, or def when absent.
// It parses human-readable durations like "5m" or "1h".
func getDuration(s *iniSection, key string, def time.Duration) time.Duration {
	if s == nil {
		return def
	}
	if v, ok := s.items[key]; ok {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return def
}

// getInt returns the integer for key in section, or def when absent.
func getInt(s *iniSection, key string, def int) int {
	if s == nil {
		return def
	}
	if v, ok := s.items[key]; ok {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return def
}

// getInt64 returns the int64 for key in section, or def when absent.
func getInt64(s *iniSection, key string, def int64) int64 {
	if s == nil {
		return def
	}
	if v, ok := s.items[key]; ok {
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			return n
		}
	}
	return def
}

// LoadServerConfig reads the INI file at path and returns a ServerConfig.
//
// Expected sections:
//
//	[server] — listen address, token TTL, rate limit, data limit.
//	[storage] — type, path, format.
//	[tls] — certificate and key paths.
//
// Missing sections or keys are filled with defaults.
func LoadServerConfig(path string) (ServerConfig, error) {
	sections, err := parseINI(path)
	if err != nil {
		return ServerConfig{}, err
	}

	srv := getSection(sections, "server")
	sto := getSection(sections, "storage")
	tls := getSection(sections, "tls")

	cfg := ServerConfig{
		ListenAddr:      getStr(srv, "listen_addr", ":8080"),
		TokenTTL:        getDuration(srv, "token_ttl", 24*time.Hour),
		RateLimitMax:    getInt(srv, "rate_limit_max", 100),
		RateLimitWindow: getDuration(srv, "rate_limit_window", time.Minute),
		DataLimit:       getInt64(srv, "data_limit", 1<<20), // 1 MB default
		StorageType:     StorageType(getStr(sto, "type", string(StorageMemory))),
		StoragePath:     getStr(sto, "path", ""),
		Format:          Format(getStr(sto, "format", string(FormatJSON))),
		TLSCert:         getStr(tls, "cert", ""),
		TLSKey:          getStr(tls, "key", ""),
	}
	return cfg, nil
}

// LoadClientConfig reads the INI file at path and returns a ClientConfig.
//
// Expected sections:
//
//	[client] — server address, sync interval, HTTP timeout.
//	[storage] — type, path, format.
//	[auth] — authentication token.
//
// Missing sections or keys are filled with defaults.
func LoadClientConfig(path string) (ClientConfig, error) {
	sections, err := parseINI(path)
	if err != nil {
		return ClientConfig{}, err
	}

	cli := getSection(sections, "client")
	sto := getSection(sections, "storage")
	auth := getSection(sections, "auth")

	cfg := ClientConfig{
		ServerAddr:   getStr(cli, "server_addr", "http://localhost:8080"),
		StorageType:  StorageType(getStr(sto, "type", string(StorageMemory))),
		StoragePath:  getStr(sto, "path", ""),
		Format:       Format(getStr(sto, "format", string(FormatJSON))),
		Token:        getStr(auth, "token", ""),
		SyncInterval: getDuration(cli, "sync_interval", 5*time.Minute),
		HTTPTimeout:  getDuration(cli, "http_timeout", 30*time.Second),
	}
	return cfg, nil
}

// getSection returns the section with the given name or nil when absent.
func getSection(sections IniFile, name string) *iniSection {
	if sections == nil {
		return nil
	}
	return sections[name]
}
