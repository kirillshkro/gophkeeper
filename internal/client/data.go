package client

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
)

// CreateData creates data (sends to the server).
//
// CreateData sends the item to the server. When the item has no owner, the
// owner of the session is set. After a successful creation the item is saved
// to the local storage (a failure of the local save is logged, not returned:
// the item already exists on the server). It returns an error wrapped with
// ErrAuthFailed when the client is not authenticated, with ErrConflict when
// the item already exists and with ErrServer when the response is malformed
// or the request is invalid.
func (c *client) CreateData(item data.Item) error {
	if item == nil {
		return fmt.Errorf("%w: item is nil", ErrServer)
	}
	if err := c.requireSession(); err != nil {
		return err
	}
	if item.OwnerID() == "" {
		setOwnerID(item, c.ownerID)
	}
	req := protocol.DataRequest{
		Action:  protocol.ActionCreate,
		OwnerID: c.ownerID,
		Item:    item,
	}
	if err := protocol.ValidateData(&req); err != nil {
		return fmt.Errorf("%w: %w", ErrServer, err)
	}

	code, body, err := c.doRequest(http.MethodPost, "/data", &req)
	if err != nil {
		return err
	}
	switch code {
	case http.StatusCreated:
		var resp protocol.DataResponse
		if err := protocol.Unmarshal(body, &resp); err != nil {
			return fmt.Errorf("%w: %w", ErrServer, err)
		}
		return c.saveLocal(resp.Item)
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", ErrConflict, statusMessage(body))
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w: %s", ErrAuthFailed, statusMessage(body))
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", ErrServer, statusMessage(body))
	default:
		return fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// GetData returns data by ID (fetches from the server).
//
// GetData returns the item with the given ID from the server. It returns an
// error wrapped with ErrAuthFailed when the client is not authenticated and
// with ErrNotFound when the item is not stored on the server.
func (c *client) GetData(id string) (data.Item, error) {
	if err := c.requireSession(); err != nil {
		return nil, err
	}
	code, body, err := c.doRequest(http.MethodGet, "/data/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	switch code {
	case http.StatusOK:
		var resp protocol.DataResponse
		if err := protocol.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrServer, err)
		}
		if resp.Item == nil {
			return nil, ErrNotFound
		}
		return resp.Item, nil
	case http.StatusNotFound:
		return nil, ErrNotFound
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("%w: %s", ErrAuthFailed, statusMessage(body))
	default:
		return nil, fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// UpdateData updates data (sends to the server).
//
// UpdateData sends the item to the server to update the item with the given
// ID. The item must have the same identifier as id and must carry the
// version the server currently stores: the server compares the versions
// (optimistic concurrency control) and bumps the version on success. The base
// version in the request is the version of the item minus one. Note that the
// server cannot update an item with the version 1 (the request would carry
// the base version 0 and is rejected with ErrServer in that case): such an
// item must be updated through the synchronization instead. It returns an
// error wrapped with ErrAuthFailed when the client is not authenticated, with
// ErrConflict when the item ID does not match or the server rejects the
// update, and with ErrNotFound when the item is not stored on the server.
func (c *client) UpdateData(id string, item data.Item) error {
	if err := c.requireSession(); err != nil {
		return err
	}
	if item == nil {
		return fmt.Errorf("%w: item is nil", ErrServer)
	}
	if item.ID() != id {
		return fmt.Errorf("%w: item id %q does not match %q", ErrConflict, item.ID(), id)
	}
	if item.OwnerID() == "" {
		setOwnerID(item, c.ownerID)
	}
	req := protocol.DataRequest{
		Action:  protocol.ActionUpdate,
		ID:      id,
		OwnerID: c.ownerID,
		Version: item.Version() - 1,
		Item:    item,
	}
	if err := protocol.ValidateData(&req); err != nil {
		return fmt.Errorf("%w: %w", ErrServer, err)
	}

	code, body, err := c.doRequest(http.MethodPut, "/data/"+url.PathEscape(id), &req)
	if err != nil {
		return err
	}
	switch code {
	case http.StatusOK:
		return nil
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", ErrConflict, statusMessage(body))
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w: %s", ErrAuthFailed, statusMessage(body))
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", ErrServer, statusMessage(body))
	default:
		return fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// DeleteData deletes data (sends to the server).
//
// DeleteData deletes the item with the given ID from the server and, when
// the deletion succeeds, removes it from the local storage (a failure of the
// local delete is logged, not returned). It returns an error wrapped with
// ErrAuthFailed when the client is not authenticated and with ErrNotFound
// when the item is not stored on the server.
func (c *client) DeleteData(id string) error {
	if err := c.requireSession(); err != nil {
		return err
	}
	code, body, err := c.doRequest(http.MethodDelete, "/data/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	switch code {
	case http.StatusNoContent:
		if c.storage != nil {
			if err := c.storage.Delete(id); err != nil && !errors.Is(err, storage.ErrNotFound) {
				c.log.Warn("local storage delete failed", "id", id, "err", err)
			}
		}
		return nil
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w: %s", ErrAuthFailed, statusMessage(body))
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", ErrConflict, statusMessage(body))
	default:
		return fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// List returns all the data of the owner (fetches from the server).
//
// List returns the items of the owner from the server. It returns an error
// wrapped with ErrAuthFailed when the client is not authenticated.
func (c *client) List() ([]data.Item, error) {
	if err := c.requireSession(); err != nil {
		return nil, err
	}
	code, body, err := c.doRequest(http.MethodGet, "/data", nil)
	if err != nil {
		return nil, err
	}
	switch code {
	case http.StatusOK:
		var resp []protocol.DataResponse
		if err := protocol.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrServer, err)
		}
		items := make([]data.Item, 0, len(resp))
		for _, r := range resp {
			if r.Item != nil {
				items = append(items, r.Item)
			}
		}
		return items, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("%w: %s", ErrAuthFailed, statusMessage(body))
	default:
		return nil, fmt.Errorf("%w: status %d", ErrServer, code)
	}
}

// requireSession returns an error wrapped with ErrAuthFailed when the client
// is not authenticated.
func (c *client) requireSession() error {
	if c.token == "" {
		return fmt.Errorf("%w: no active session", ErrAuthFailed)
	}
	return nil
}

// saveLocal stores the item in the local storage so that the next
// synchronization sees it. A failure is logged, not returned: the item
// already exists on the server.
func (c *client) saveLocal(item data.Item) error {
	if c.storage == nil || item == nil {
		return nil
	}
	if err := c.storage.Save(item); err != nil {
		c.log.Warn("local storage save failed", "id", item.ID(), "err", err)
	}
	return nil
}

// setOwnerID sets the owner ID of the item to ownerID (the owner of the
// session). It uses a type switch over the concrete item types.
func setOwnerID(item data.Item, ownerID string) {
	switch v := item.(type) {
	case *data.Text:
		v.SetOwnerID(ownerID)
	case *data.Binary:
		v.SetOwnerID(ownerID)
	case *data.Credential:
		v.SetOwnerID(ownerID)
	case *data.Card:
		v.SetOwnerID(ownerID)
	}
}
