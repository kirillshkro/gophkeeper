package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/kirillshkro/gophkeeper/internal/cli"
	"github.com/kirillshkro/gophkeeper/internal/client"
	"github.com/kirillshkro/gophkeeper/internal/config"
)

// ErrConfigLoadFailed is returned when the client configuration cannot be
// loaded: the configuration file is missing or invalid, or a command line
// flag or environment variable cannot be parsed.
var ErrConfigLoadFailed = errors.New("config load failed")

// ErrClientInitFailed is returned when the client core cannot be
// initialized: the configuration is invalid or the session cannot be
// established (an invalid or expired token).
var ErrClientInitFailed = errors.New("client init failed")

// ErrCLIStartFailed is returned when the CLI fails: the command is unknown or
// malformed, or a subcommand fails.
var ErrCLIStartFailed = errors.New("cli start failed")

// main is the entry point of the GophKeeper CLI client.
//
// It loads the client configuration, initializes the client core and runs the
// CLI subcommand. The process exits with a non-zero status when the client
// fails to start or a subcommand fails. The help request exits with status 0.
func main() {
	if err := run(); err != nil {
		if errors.Is(err, cli.ErrHelp) {
			return
		}
		slog.Error("client stopped", "error", err)
		os.Exit(1)
	}
}

// run loads the client configuration, initializes the client core and runs
// the CLI subcommand.
//
// run returns an error wrapped with ErrConfigLoadFailed when the
// configuration cannot be loaded, with ErrClientInitFailed when the client
// cannot be initialized and with ErrCLIStartFailed when the CLI fails.
func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	opts := parseFlags()
	c, err := newClient(cfg, opts)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrClientInitFailed, err)
	}
	if err := cli.Run(c, opts); err != nil {
		return fmt.Errorf("%w: %w", ErrCLIStartFailed, err)
	}
	return nil
}

// newClient creates the client core for the given configuration.
//
// The token is dropped for the commands that do not need an existing session
// (register and login): a stale token must not prevent a new registration or
// a login. It returns an error wrapped with one of the client error
// sentinels otherwise.
func newClient(cfg *config.ClientConfig, opts *cli.Options) (client.Client, error) {
	c := *cfg
	if opts.Command == "register" || opts.Command == "login" {
		c.Token = ""
	}
	return client.NewClient(&c)
}

// loadConfig loads the client configuration.
//
// The priority of the configuration sources is: command line flags >
// environment variables > INI file > defaults. It returns an error wrapped
// with ErrConfigLoadFailed when the configuration file is missing or
// invalid, or when a flag value cannot be parsed.
func loadConfig() (*config.ClientConfig, error) {
	return loadConfigWithArgs(os.Args[1:])
}

// loadConfigWithArgs is loadConfig with an explicit list of command line
// arguments; it is used by the tests.
func loadConfigWithArgs(args []string) (*config.ClientConfig, error) {
	fs := newFlagSet()
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
	}

	cfg := config.DefaultClientConfig()
	if path := fs.Lookup("config").Value.String(); path != "" {
		fileCfg, err := config.LoadClientConfig(path)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
		}
		cfg = fileCfg
	}
	if err := config.MergeClientEnv(&cfg); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
	}
	if err := config.MergeClientFlags(&cfg, fs); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfigLoadFailed, err)
	}
	return &cfg, nil
}

// newFlagSet returns the flag set with every client flag registered.
//
// The flag names match the INI keys (see the config package).
func newFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("gophkeeper-client", flag.ContinueOnError)
	fs.String("config", "", "path to the client configuration file (INI)")
	fs.String("server_addr", "", "address of the remote server")
	fs.String("storage_type", "", "storage type (sql, file, memory)")
	fs.String("storage_path", "", "storage path")
	fs.String("storage_format", "", "storage format (json, binary)")
	fs.String("token", "", "authentication token")
	fs.String("sync_interval", "", "sync interval (duration)")
	fs.String("http_timeout", "", "HTTP timeout (duration)")
	return fs
}

// parseFlags parses the command line arguments and returns the CLI options.
//
// It exits with status 2 when the flags cannot be parsed (the same behaviour
// as the flag package).
func parseFlags() *cli.Options {
	fs := cli.NewFlagSet()
	if err := fs.Parse(os.Args[1:]); err != nil {
		slog.Error("invalid flags", "error", err)
		os.Exit(2)
	}
	return cli.ParseFlags(fs)
}
