// This file defines the CLI options, the flag set and the error sentinels
// of the CLI package.
package cli

import (
	"flag"
	"errors"
	"log/slog"
)

// ErrUsage is returned when the command line is malformed: an unknown
// command, a missing argument or an invalid flag value.
var ErrUsage = errors.New("usage error")

// ErrNoArgs is returned when no subcommand is given.
var ErrNoArgs = errors.New("no subcommand given")

// ErrHelp is returned when the help is requested.
var ErrHelp = errors.New("help requested")

// Options holds the parsed command line options of the CLI.
type Options struct {
	// Command is the subcommand name (the first positional argument).
	Command string
	// Args are the remaining positional arguments.
	Args []string
	// Help requests the help output.
	Help bool
	// Version requests the version output.
	Version bool
	// Login is the account login (register, login).
	Login string
	// Password is the account password (register, login).
	Password string
	// DisplayName is the user display name (register).
	DisplayName string
	// Email is the user e-mail (register).
	Email string
	// ItemType is the type of the item to create (add): text or binary.
	ItemType string
	// Content is the item content (add, edit). For binary items it is the
	// base64-encoded payload.
	Content string
}

// NewFlagSet returns the flag set with every CLI flag registered.
//
// The subcommand is given as the first positional argument, not as a flag.
// The flag names match the option names (see Options).
func NewFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("gophkeeper", flag.ContinueOnError)
	fs.Bool("help", false, "show help and exit")
	fs.Bool("v", false, "show version and exit")
	fs.Bool("version", false, "show version and exit")
	fs.String("login", "", "account login (register, login)")
	fs.String("password", "", "account password (register, login)")
	fs.String("display_name", "", "user display name (register)")
	fs.String("email", "", "user e-mail (register)")
	fs.String("type", "", "item type (add): text or binary")
	fs.String("content", "", "item content (add, edit); base64 for binary")
	return fs
}

// flagBool returns the value of the bool flag with the given name.
// Lookup returns nil for unregistered flags, so the result is false
// if the flag is not registered or is not a bool flag.
func flagBool(flags *flag.FlagSet, name string) bool {
	if f := flags.Lookup(name); f != nil {
		if g, ok := f.Value.(flag.Getter); ok {
			if v, ok := g.Get().(bool); ok {
				return v
			}
		}
	}
	return false
}

// flagString returns the value of the string flag with the given name.
// Lookup returns nil for unregistered flags, so the result is an empty
// string if the flag is not registered or is not a string flag.
func flagString(flags *flag.FlagSet, name string) string {
	if f := flags.Lookup(name); f != nil {
		if g, ok := f.Value.(flag.Getter); ok {
			if v, ok := g.Get().(string); ok {
				return v
			}
		}
	}
	return ""
}

// ParseFlags extracts the CLI options from the parsed flag set.
//
// ParseFlags returns the options: the subcommand (the first positional
// argument), the remaining positional arguments and the flag values.
func ParseFlags(flags *flag.FlagSet) *Options {
	args := flags.Args()
	opts := &Options{
		Help:        flagBool(flags, "help"),
		Version:     flagBool(flags, "v") || flagBool(flags, "version"),
		Login:       flagString(flags, "login"),
		Password:    flagString(flags, "password"),
		DisplayName: flagString(flags, "display_name"),
		Email:       flagString(flags, "email"),
		ItemType:    flagString(flags, "type"),
		Content:     flagString(flags, "content"),
	}
	if len(args) > 0 {
		opts.Command = args[0]
		opts.Args = args[1:]
	}
	return opts
}

// printHelp prints the help output through the default logger.
func printHelp() {
	slog.Info("gophkeeper client usage",
		"commands", []string{"register", "login", "add", "get", "edit", "delete", "sync", "version"},
		"note", "the subcommand is the first positional argument")
}
