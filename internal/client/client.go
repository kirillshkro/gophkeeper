// Package client implements the core of the GophKeeper client: the
// interaction with the remote server from the client side.
//
// The client authenticates the user on the remote server, reads and writes
// the private data, synchronizes the data with the server and keeps the local
// storage up to date. The client does not contain HTTP handlers (only client
// calls to the server) and does not depend on the CLI (the CLI is the layer
// above).
package client

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/config"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
	"github.com/kirillshkro/gophkeeper/internal/sync"
)

// Client is the core of the GophKeeper client.
//
// A Client performs the client-side operations: authentication, data CRUD
// (on the server) and synchronization. The methods are safe for concurrent
// use (the state is guarded by the http client and the sync client).
type Client interface {
	// Register registers a new user on the server and returns the issued
	// token.
	Register(req *protocol.RegisterRequest) (protocol.Token, error)
	// Login logs in on the server and returns the token.
	Login(login, password string) (protocol.Token, error)
	// CreateData creates data (sends to the server).
	CreateData(item data.Item) error
	// GetData returns data by ID (fetches from the server).
	GetData(id string) (data.Item, error)
	// UpdateData updates data (sends to the server).
	UpdateData(id string, item data.Item) error
	// DeleteData deletes data (sends to the server).
	DeleteData(id string) error
	// List returns all the data of the owner (fetches from the server).
	List() ([]data.Item, error)
	// Sync runs the synchronization (sync up + sync down).
	Sync() error
	// Logout terminates the session.
	Logout() error
}

// client implements Client.
type client struct {
	// cfg is the client configuration.
	cfg *config.ClientConfig
	// http is the HTTP client with the configured timeout.
	http *http.Client
	// log is the structured logger.
	log *slog.Logger

	// token is the wire form of the bearer token (empty when the client is
	// not authenticated). It is never logged.
	token string
	// ownerID is the identifier of the owner from the token.
	ownerID string
	// storage is the local storage of the client (nil when not authenticated).
	storage storage.Storage
	// syncClient is the synchronization client (nil when not authenticated).
	syncClient *sync.Client
}

// NewClient creates a client with the given configuration.
//
// NewClient validates the configuration and, when the configuration carries a
// token, initializes the session: the local storage and the synchronization
// client. It returns an error wrapped with ErrServer when the configuration
// is nil or invalid, with ErrAuthFailed when the token is invalid, and with
// ErrServer when the local storage cannot be initialized.
func NewClient(cfg *config.ClientConfig) (Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("%w: configuration is nil", ErrServer)
	}
	if err := config.ValidateClient(*cfg); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrServer, err)
	}

	c := &client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.HTTPTimeout},
		log:  slog.Default(),
	}
	if cfg.Token != "" {
		if err := c.initSession(cfg.Token); err != nil {
			return nil, err
		}
	}
	return c, nil
}
