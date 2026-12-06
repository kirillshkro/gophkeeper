package client

import (
	"fmt"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage"
	"github.com/kirillshkro/gophkeeper/internal/sync"
)

// Register registers a new user on the server and returns the issued token.
//
// Register sends the registration request to the server, initializes the
// session (the local storage and the synchronization client) when the
// registration succeeds and returns the token. It returns an error wrapped
// with ErrServer when the request is invalid or the response is malformed,
// with ErrConflict when the login is already taken and with ErrAuthFailed
// when the server denies the access.
func (c *client) Register(req *protocol.RegisterRequest) (protocol.Token, error) {
	if err := protocol.ValidateRegister(req); err != nil {
		return protocol.Token{}, fmt.Errorf("%w: %w", ErrServer, err)
	}

	code, body, err := c.doRequest(http.MethodPost, "/register", req)
	if err != nil {
		return protocol.Token{}, err
	}
	switch code {
	case http.StatusCreated:
		var resp protocol.RegisterResponse
		if err := protocol.Unmarshal(body, &resp); err != nil {
			return protocol.Token{}, fmt.Errorf("%w: %w", ErrServer, err)
		}
		if err := c.initSessionFromToken(resp.Token); err != nil {
			return protocol.Token{}, err
		}
		return resp.Token, nil
	case http.StatusConflict:
		return protocol.Token{}, fmt.Errorf("%w: %s", ErrConflict, statusMessage(body))
	case http.StatusUnauthorized, http.StatusForbidden:
		return protocol.Token{}, fmt.Errorf("%w: %s", ErrAuthFailed, statusMessage(body))
	case http.StatusBadRequest:
		return protocol.Token{}, fmt.Errorf("%w: %s", ErrServer, statusMessage(body))
	default:
		return protocol.Token{}, fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// Login logs in on the server and returns the token.
//
// Login sends the login request to the server, initializes the session when
// the login succeeds and returns the token. It returns an error wrapped with
// ErrAuthFailed when the credentials are wrong or the server denies the
// access, and with ErrServer when the response is malformed or the request is
// invalid.
func (c *client) Login(login, password string) (protocol.Token, error) {
	req := &protocol.LoginRequest{Login: login, Password: password}
	if err := protocol.ValidateLogin(req); err != nil {
		return protocol.Token{}, fmt.Errorf("%w: %w", ErrAuthFailed, err)
	}

	code, body, err := c.doRequest(http.MethodPost, "/auth/login", req)
	if err != nil {
		return protocol.Token{}, err
	}
	switch code {
	case http.StatusOK:
		var resp protocol.LoginResponse
		if err := protocol.Unmarshal(body, &resp); err != nil {
			return protocol.Token{}, fmt.Errorf("%w: %w", ErrServer, err)
		}
		if err := c.initSessionFromToken(resp.Token); err != nil {
			return protocol.Token{}, err
		}
		return resp.Token, nil
	case http.StatusUnauthorized:
		return protocol.Token{}, fmt.Errorf("%w: invalid credentials", ErrAuthFailed)
	case http.StatusTooManyRequests:
		return protocol.Token{}, fmt.Errorf("%w: too many attempts", ErrAuthFailed)
	case http.StatusBadRequest:
		return protocol.Token{}, fmt.Errorf("%w: %s", ErrServer, statusMessage(body))
	default:
		return protocol.Token{}, fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// Logout terminates the session: the token, the owner, the local storage and
// the synchronization client are dropped. After Logout the client is not
// authenticated and the data methods return an error wrapped with
// ErrAuthFailed.
func (c *client) Logout() error {
	c.token = ""
	c.ownerID = ""
	c.storage = nil
	c.syncClient = nil
	return nil
}

// initSession initializes the session from the wire form of the bearer token
// of the configuration. It returns an error wrapped with ErrAuthFailed when
// the token is invalid, and with ErrServer when the local storage cannot be
// initialized.
func (c *client) initSession(wire string) error {
	token, err := auth.UnmarshalToken(wire)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrAuthFailed, err)
	}
	c.token = wire
	c.ownerID = token.OwnerID
	return c.initStorage()
}

// initSessionFromToken stores the token of the issued session and initializes
// the local storage and the synchronization client. It returns an error
// wrapped with ErrAuthFailed when the token has no owner, and with ErrServer
// when the local storage cannot be initialized.
func (c *client) initSessionFromToken(token protocol.Token) error {
	if token.OwnerID == "" {
		return fmt.Errorf("%w: token without owner id", ErrAuthFailed)
	}
	wire, err := protocol.Marshal(token)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrAuthFailed, err)
	}
	c.token = string(wire)
	c.ownerID = token.OwnerID
	return c.initStorage()
}

// initStorage creates the local storage and the synchronization client for
// the owner of the session. It returns an error wrapped with ErrServer when
// the master key cannot be generated, the storage cannot be created or the
// synchronization client cannot be initialized.
func (c *client) initStorage() error {
	key, err := security.GenerateMasterKey()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrServer, err)
	}
	st, err := storage.NewStorage(&storage.Config{
		Type:    string(c.cfg.StorageType),
		OwnerID: c.ownerID,
		Key:     key,
		Path:    c.cfg.StoragePath,
		Format:  c.cfg.Format,
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrServer, err)
	}
	c.storage = st
	c.syncClient, err = sync.NewClient(c.ownerID, c.ownerID,
		sync.WithStorage(st),
		sync.WithTransport(c),
		sync.WithAuthz(&tokenAuthz{token: c.token}),
		sync.WithLogger(c.log),
	)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrServer, err)
	}
	return nil
}
