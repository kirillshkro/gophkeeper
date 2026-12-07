// This file contains the remaining subcommands (sync, version).
package cli

import (
	"log/slog"

	"github.com/kirillshkro/gophkeeper/internal/client"
	"github.com/kirillshkro/gophkeeper/internal/version"
)

// CmdSync synchronizes the data with the server (sync up + sync down).
//
// CmdSync returns the error of the client: it is wrapped with one of the
// client error sentinels (ErrAuthFailed, ErrConflict, ErrStaleVersion,
// ErrNetwork, ErrServer).
func CmdSync(c client.Client) error {
	return c.Sync()
}

// CmdVersion prints the version and the build date of the binary.
func CmdVersion() error {
	slog.Info("version",
		"version", version.Version(),
		"build_date", version.BuildDate(),
		"commit", version.BuildCommit())
	return nil
}
