// This file contains the tests for the authentication subcommands
// (CmdRegister, CmdLogin).
package cli

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/client"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// TestCmdRegister verifies the register subcommand.
func (s *CLISuite) TestCmdRegister() {
	// missing login.
	err := CmdRegister(nil, &Options{Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// missing password.
	err = CmdRegister(nil, &Options{Login: "alice"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// success: the request is sent to the server.
	srv := newServerTest(s.T())
	err = CmdRegister(srv.newClient(""), &Options{Login: "alice", Password: "secret", DisplayName: "Alice", Email: "alice@example.com"})
	s.NoError(err)
	s.Len(srv.recorded, 1)
	s.Equal("POST", srv.recorded[0].method)
	s.Equal("/register", srv.recorded[0].path)
	var req protocol.RegisterRequest
	s.Require().NoError(json.Unmarshal(srv.recorded[0].body, &req))
	s.Equal("alice", req.Login)
	s.Equal("secret", req.Password)
	s.Equal("Alice", req.Profile.DisplayName)
	s.Equal("alice@example.com", req.Profile.Email)

	// conflict: the login is already taken.
	srv = newServerTest(s.T())
	srv.registerStatus = http.StatusConflict
	err = CmdRegister(srv.newClient(""), &Options{Login: "alice", Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, client.ErrConflict))

	// denial: the server denies the registration.
	srv = newServerTest(s.T())
	srv.registerStatus = http.StatusUnauthorized
	err = CmdRegister(srv.newClient(""), &Options{Login: "alice", Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, client.ErrAuthFailed))
}

// TestCmdLogin verifies the login subcommand.
func (s *CLISuite) TestCmdLogin() {
	// missing login.
	err := CmdLogin(nil, &Options{Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// missing password.
	err = CmdLogin(nil, &Options{Login: "alice"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// success: the request is sent to the server.
	srv := newServerTest(s.T())
	err = CmdLogin(srv.newClient(""), &Options{Login: "alice", Password: "secret"})
	s.NoError(err)
	s.Len(srv.recorded, 1)
	s.Equal("POST", srv.recorded[0].method)
	s.Equal("/auth/login", srv.recorded[0].path)

	// invalid credentials: the server answers 401.
	srv = newServerTest(s.T())
	srv.loginStatus = http.StatusUnauthorized
	err = CmdLogin(srv.newClient(""), &Options{Login: "alice", Password: "wrong"})
	s.Error(err)
	s.True(errors.Is(err, client.ErrAuthFailed))

	// rate limit: the server answers 429.
	srv = newServerTest(s.T())
	srv.loginStatus = http.StatusTooManyRequests
	err = CmdLogin(srv.newClient(""), &Options{Login: "alice", Password: "wrong"})
	s.Error(err)
	s.True(errors.Is(err, client.ErrAuthFailed))
}
