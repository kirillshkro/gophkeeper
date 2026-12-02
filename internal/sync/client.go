package sync

import (
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
)

// Client is the synchronization client of a single owner.
//
// A Client publishes the local changes of the owner to the server (SyncUp)
// and applies the server changes to the local storage (SyncDown). After a
// successful synchronization the local data of the client matches the server
// (except for the changes the owner made locally).
//
// All methods of Client are safe for concurrent use: the state (the base
// version and the last synchronized versions) is guarded by a mutex.
type Client struct {
	// mu guards baseVersion and lastSynced.
	mu sync.Mutex

	// ownerID is the identifier of the owner whose data the client
	// synchronizes.
	ownerID string
	// userID is the identifier of the authenticated user.
	userID string
	// baseVersion is the last version the client synchronized successfully
	// (the NextBaseVersion of the server response).
	baseVersion int
	// lastSynced maps the item ID to the item in the state it was last
	// synchronized with the server: it is used to compute the local delta
	// and to carry the marker item of a delete change.
	lastSynced map[string]data.Item
	// storage is the local storage of the client.
	storage storage.Storage
	// transport is the channel to the server.
	transport Transport
	// authz checks that the user may synchronize the owner data.
	authz Authz
	// log is the structured logger.
	log *slog.Logger
}

// Option configures a client returned by NewClient.
type Option func(*Client)

// WithStorage sets the local storage of the client. Required.
func WithStorage(s storage.Storage) Option {
	return func(c *Client) { c.storage = s }
}

// WithTransport sets the channel to the server of the client. Required.
func WithTransport(t Transport) Option {
	return func(c *Client) { c.transport = t }
}

// WithAuthz sets the owner check of the synchronization. Required.
func WithAuthz(a Authz) Option {
	return func(c *Client) { c.authz = a }
}

// WithLogger sets the structured logger used by the client. Default:
// slog.Default().
func WithLogger(l *slog.Logger) Option {
	return func(c *Client) { c.log = l }
}

// NewClient creates a synchronization client of the owner ownerID for the
// user userID. The storage, transport and authz options are required; a
// missing option or an empty identifier yields an error.
func NewClient(ownerID, userID string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(ownerID) == "" {
		return nil, fmt.Errorf("owner id must not be empty")
	}
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("user id must not be empty")
	}
	c := &Client{
		ownerID:    ownerID,
		userID:     userID,
		lastSynced: make(map[string]data.Item),
		log:        slog.Default(),
	}
	for _, o := range opts {
		o(c)
	}
	if c.storage == nil {
		return nil, fmt.Errorf("storage is required")
	}
	if c.transport == nil {
		return nil, fmt.Errorf("transport is required")
	}
	if c.authz == nil {
		return nil, fmt.Errorf("authz is required")
	}
	return c, nil
}

// localChanges computes the delta of the local storage with respect to the
// last synchronized state: the items whose version advanced since the last
// sync (update), the new items (create) and the items deleted locally
// (delete). The result is sorted by item ID for a deterministic send order.
func (c *Client) localChanges(items []data.Item) []Change {
	localByID := make(map[string]data.Item, len(items))
	for _, item := range items {
		localByID[item.ID()] = item
	}

	changes := make([]Change, 0, len(items))
	for _, item := range items {
		prev, ok := c.lastSynced[item.ID()]
		if !ok || item.Version() > prev.Version() {
			action := protocol.ActionCreate
			if ok {
				action = protocol.ActionUpdate
			}
			changes = append(changes, Change{
				Item:      item,
				Action:    action,
				Version:   item.Version(),
				Timestamp: item.UpdatedAt(),
			})
		}
	}
	for id, prev := range c.lastSynced {
		if _, ok := localByID[id]; !ok {
			changes = append(changes, Change{
				Item:      prev,
				Action:    protocol.ActionDelete,
				Version:   prev.Version(),
				Timestamp: time.Now().UTC(),
			})
		}
	}
	sort.Slice(changes, func(i, j int) bool {
		return changes[i].Item.ID() < changes[j].Item.ID()
	})
	return changes
}

// recordSynced updates the synchronization state after a successful round
// trip: the pushed items become the last synchronized state (the server
// accepted the pushed versions) and the applied server changes overwrite it
// with the server versions.
func (c *Client) recordSynced(pushed []Change, resp *protocol.SyncResponse) {
	for _, ch := range pushed {
		c.lastSynced[ch.Item.ID()] = ch.Item
	}
	for _, ch := range resp.Changes {
		c.lastSynced[ch.Item.ID()] = ch.Item
	}
	c.baseVersion = resp.NextBaseVersion
}

