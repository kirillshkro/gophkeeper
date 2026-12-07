// This file contains the authentication subcommands (register, login).
package cli

import (
	"fmt"
	"log/slog"

	"github.com/kirillshkro/gophkeeper/internal/client"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// CmdRegister registers a new user on the server.
//
// CmdRegister requires the --login and --password flags. On success it logs
// the registration (the token is never logged). It returns an error wrapped
// with ErrUsage when the login or the password is not given and the error of
// the client otherwise.
func CmdRegister(c client.Client, opts *Options) error {
	if opts.Login == "" || opts.Password == "" {
		return fmt.Errorf("%w: register requires the --login and --password flags", ErrUsage)
	}
	token, err := c.Register(&protocol.RegisterRequest{
		Login:    opts.Login,
		Password: opts.Password,
		Profile:  protocol.Profile{DisplayName: opts.DisplayName, Email: opts.Email},
	})
	if err != nil {
		return err
	}
	slog.Info("registration successful", "login", opts.Login, "owner_id", token.OwnerID)
	return nil
}

// CmdLogin logs in on the server.
//
// CmdLogin requires the --login and --password flags. On success it logs the
// login (the token is never logged). It returns an error wrapped with
// ErrUsage when the login or the password is not given and the error of the
// client otherwise.
func CmdLogin(c client.Client, opts *Options) error {
	if opts.Login == "" || opts.Password == "" {
		return fmt.Errorf("%w: login requires the --login and --password flags", ErrUsage)
	}
	token, err := c.Login(opts.Login, opts.Password)
	if err != nil {
		return err
	}
	slog.Info("login successful", "login", opts.Login, "owner_id", token.OwnerID)
	return nil
}
