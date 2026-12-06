package client

import (
	"errors"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// TestRegister verifies the registration: success, conflict, denial and
// network failure.
func (s *ClientSuite) TestRegister() {
	srv := newServerTest(s.T())

	// success: the token is returned and the session is initialized.
	c := srv.newTestClient("")
	token, err := c.Register(&protocol.RegisterRequest{Login: "alice", Password: "secret"})
	s.NoError(err)
	s.Equal(testOwnerID, token.OwnerID)
	s.NotEmpty(token.Signature)
	s.Equal(srv.tokenWire(), c.token)

	// conflict: the login is already taken.
	srv = newServerTest(s.T())
	srv.registerStatus = http.StatusConflict
	c = srv.newTestClient("")
	_, err = c.Register(&protocol.RegisterRequest{Login: "alice", Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, ErrConflict))

	// denial: the server denies the registration.
	srv = newServerTest(s.T())
	srv.registerStatus = http.StatusUnauthorized
	c = srv.newTestClient("")
	_, err = c.Register(&protocol.RegisterRequest{Login: "alice", Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))

	// unexpected status: the error is wrapped with ErrServer.
	srv = newServerTest(s.T())
	srv.registerStatus = http.StatusInternalServerError
	c = srv.newTestClient("")
	_, err = c.Register(&protocol.RegisterRequest{Login: "alice", Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, ErrServer))

	// invalid request: the request is not sent to the server.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	_, err = c.Register(nil)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))
	s.Empty(srv.recorded)

	// network failure: the error is wrapped with ErrNetwork.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	srv.ts.Close()
	_, err = c.Register(&protocol.RegisterRequest{Login: "alice", Password: "secret"})
	s.Error(err)
	s.True(errors.Is(err, ErrNetwork))
}

// TestLogin verifies the login: success, invalid credentials, rate limit,
// invalid request and network failure.
func (s *ClientSuite) TestLogin() {
	srv := newServerTest(s.T())

	// success: the token is returned and the session is initialized.
	c := srv.newTestClient("")
	token, err := c.Login("alice", "secret")
	s.NoError(err)
	s.Equal(testOwnerID, token.OwnerID)
	s.Equal(srv.tokenWire(), c.token)

	// invalid credentials: the server answers 401.
	srv = newServerTest(s.T())
	srv.loginStatus = http.StatusUnauthorized
	c = srv.newTestClient("")
	_, err = c.Login("alice", "wrong")
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))

	// rate limit: the server answers 429.
	srv = newServerTest(s.T())
	srv.loginStatus = http.StatusTooManyRequests
	c = srv.newTestClient("")
	_, err = c.Login("alice", "secret")
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))

	// invalid request: the login is empty and the error is local.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	_, err = c.Login("", "secret")
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
	s.Empty(srv.recorded)

	// network failure: the error is wrapped with ErrNetwork.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	srv.ts.Close()
	_, err = c.Login("alice", "secret")
	s.Error(err)
	s.True(errors.Is(err, ErrNetwork))
}

// TestLogout verifies that the session is terminated: the data methods
// return an error wrapped with ErrAuthFailed after Logout.
func (s *ClientSuite) TestLogout() {
	srv := newServerTest(s.T())
	c := srv.newTestClient(srv.tokenWire())
	_, err := c.Login("alice", "secret")
	s.Require().NoError(err)

	s.Require().NoError(c.Logout())
	s.Empty(c.token)
	s.Empty(c.ownerID)
	s.Nil(c.storage)
	s.Nil(c.syncClient)

	_, err = c.GetData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
}