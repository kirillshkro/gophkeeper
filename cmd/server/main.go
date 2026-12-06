package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/config"
)

// ErrConfigLoadFailed is returned when the server configuration cannot be
// loaded: the configuration file is missing or invalid, or a command line
// flag or environment variable cannot be parsed.
var ErrConfigLoadFailed = errors.New("config load failed")

// ErrServerStartFailed is returned when the server cannot be started: the
// configuration is invalid, the storage cannot be initialized or the HTTP
// server cannot listen on the configured address.
var ErrServerStartFailed = errors.New("server start failed")

// ErrShutdownFailed is returned when the server cannot be shut down
// gracefully: the shutdown timeout is exceeded or the server reports an
// error while stopping.
var ErrShutdownFailed = errors.New("server shutdown failed")

// shutdownTimeout is how long the server waits for in-flight requests to
// complete when shutting down gracefully. It is a variable so that tests
// can shorten it.
var shutdownTimeout = 30 * time.Second

// main is the entry point of the GophKeeper server binary.
//
// It loads the server configuration, runs the HTTP API and keeps it running
// until SIGTERM or SIGINT is received. The process exits with a non-zero
// status when the server fails to start or stops with an error.
func main() {
	if err := runMain(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// runMain loads the server configuration and runs the server until it is
// stopped by a signal. It returns nil on a clean shutdown and an error
// otherwise.
func runMain() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	return run(cfg)
}

// loadConfig loads the server configuration.
//
// The priority of the configuration sources is: command line flags >
// environment variables > INI file > defaults. It returns an error wrapped
// with ErrConfigLoadFailed when the configuration file is missing or
// invalid, or when a flag value cannot be parsed.
func loadConfig() (*config.ServerConfig, error) {
	return loadConfigWithArgs(os.Args[1:])
}

// loadConfigWithArgs is loadConfig with an explicit list of command line
// arguments; it is used by the tests.
func loadConfigWithArgs(args []string) (*config.ServerConfig, error) {
	fs := newFlagSet()
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
	}

	cfg := config.DefaultServerConfig()
	if path := fs.Lookup("config").Value.String(); path != "" {
		fileCfg, err := config.LoadServerConfig(path)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
		}
		cfg = fileCfg
	}
	if err := config.MergeServerEnv(&cfg); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
	}
	if err := config.MergeServerFlags(&cfg, fs); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
	}
	return &cfg, nil
}

// newFlagSet returns the flag set with every server flag registered.
//
// The flag names match the INI keys (see the config package).
func newFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("gophkeeper-server", flag.ContinueOnError)
	fs.String("config", "", "path to the server configuration file (INI)")
	fs.String("listen_addr", "", "network address to listen on")
	fs.String("token_ttl", "", "authentication token lifetime")
	fs.String("rate_limit_max", "", "maximum requests per window")
	fs.String("rate_limit_window", "", "rate limit window duration")
	fs.String("data_limit", "", "maximum size of a single data item in bytes")
	fs.String("storage_type", "", "storage type (sql, file, memory)")
	fs.String("storage_path", "", "storage path (database DSN or file path)")
	fs.String("storage_format", "", "storage format (json, binary)")
	fs.String("tls_cert", "", "path to the TLS certificate")
	fs.String("tls_key", "", "path to the TLS private key")
	return fs
}
