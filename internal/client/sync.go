package client

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/sync"
)

// Sync runs the synchronization: it publishes the local changes to the
// server (sync up) and applies the server changes to the local storage (sync
// down). It returns an error wrapped with ErrAuthFailed when the client is
// not authenticated, with ErrConflict when the client and the server disagree
// about an item version or the base version is stale, with ErrNetwork when
// the server cannot be reached and with ErrServer when the synchronization
// cannot be completed.
func (c *client) Sync() error {
	if c.syncClient == nil {
		return fmt.Errorf("%w: no active session", ErrAuthFailed)
	}
	if err := sync.SyncUp(c.syncClient); err != nil {
		return mapSyncError(err)
	}
	if _, err := sync.SyncDown(c.syncClient); err != nil {
		return mapSyncError(err)
	}
	return nil
}

// mapSyncError converts the error vocabulary of the sync package into the
// error vocabulary of the client package.
func mapSyncError(err error) error {
	switch {
	case errors.Is(err, sync.ErrConflict), errors.Is(err, sync.ErrStaleVersion):
		return fmt.Errorf("%w: %w", ErrConflict, err)
	case errors.Is(err, sync.ErrNetwork):
		return fmt.Errorf("%w: %w", ErrNetwork, err)
	case errors.Is(err, sync.ErrSyncFailed):
		return fmt.Errorf("%w: %w", ErrServer, err)
	default:
		return fmt.Errorf("%w: %w", ErrServer, err)
	}
}

// RoundTrip implements the sync.Transport interface: it publishes the
// changes of req to the server and returns the server response. It returns
// the sentinels of the sync package (ErrConflict, ErrNetwork) for the known
// failure modes so that the sync client can react to them.
func (c *client) RoundTrip(req *protocol.SyncRequest) (*protocol.SyncResponse, error) {
	code, body, err := c.doRequest(http.MethodPost, "/sync", req)
	if err != nil {
		// The transport contract of the sync package requires the sentinels
		// of the sync package for the known failure modes.
		if errors.Is(err, ErrNetwork) {
			return nil, fmt.Errorf("%w: %w", sync.ErrNetwork, err)
		}
		return nil, err
	}
	switch code {
	case http.StatusOK:
		var resp protocol.SyncResponse
		if err := protocol.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrServer, err)
		}
		return &resp, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("%w: %s", ErrAuthFailed, statusMessage(body))
	case http.StatusConflict:
		return nil, sync.ErrConflict
	case http.StatusBadRequest:
		return nil, sync.ErrSyncFailed
	default:
		return nil, fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// tokenAuthz implements the sync.Authz interface: it allows the user to
// synchronize the data only when the session is active and the user is the
// owner of the data.
type tokenAuthz struct {
	// token is the wire form of the bearer token (empty when the session
	// is not active). It is never logged.
	token string
}

// CanSync implements the sync.Authz interface.
func (a *tokenAuthz) CanSync(userID, ownerID string) error {
	if a.token == "" {
		return fmt.Errorf("%w: no active session", ErrAuthFailed)
	}
	if userID != ownerID {
		return fmt.Errorf("%w: user %q is not the owner %q", ErrAuthFailed, userID, ownerID)
	}
	return nil
}
