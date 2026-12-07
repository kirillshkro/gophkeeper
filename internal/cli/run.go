// This file contains the CLI entry point: the dispatch of the subcommands.
package cli

import (
	"fmt"

	"github.com/kirillshkro/gophkeeper/internal/client"
)

// Run is the CLI entry point: it runs the requested subcommand.
//
// Run returns an error wrapped with ErrUsage when the command is unknown or
// an argument is missing, ErrNoArgs when no subcommand is given and
// ErrHelp when the help is requested. The version flag always shows the
// version, even when a command is given.
func Run(c client.Client, opts *Options) error {
	if opts.Version {
		return CmdVersion()
	}
	if opts.Help {
		printHelp()
		return ErrHelp
	}
	if opts.Command == "" {
		printHelp()
		return ErrNoArgs
	}
	switch opts.Command {
	case "register":
		return CmdRegister(c, opts)
	case "login":
		return CmdLogin(c, opts)
	case "add", "create":
		return CmdAdd(c, opts)
	case "get", "show":
		return CmdGet(c, opts)
	case "edit":
		return CmdEdit(c, opts)
	case "delete":
		return CmdDelete(c, opts)
	case "sync":
		return CmdSync(c)
	case "version":
		return CmdVersion()
	default:
		return fmt.Errorf("%w: unknown command %q", ErrUsage, opts.Command)
	}
}
