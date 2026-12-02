package sync

import (
	"fmt"

	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// SyncUp publishes the local changes of the client to the server.
//
// SyncUp computes the delta of the local storage against the last
// synchronized state (items whose version advanced, new items and items
// deleted locally), sends the delta to the server through the transport and
// applies the server response delta to the local storage, so that after a
// successful call the client converges with the server.
//
// When the local storage is unchanged (empty delta) SyncUp is a no-op: the
// server is not contacted and nil is returned. When the server rejects the
// changes (conflict, stale version, network error) the local storage is not
// modified: the caller can retry or run SyncDown to catch up with the server.
//
// SyncUp is idempotent: a second call with the same state is a no-op.
func SyncUp(client *Client) error {
	client.mu.Lock()
	defer client.mu.Unlock()

	if err := client.authz.CanSync(client.userID, client.ownerID); err != nil {
		return fmt.Errorf("%w: owner check failed", err)
	}

	items, err := client.storage.List(client.ownerID)
	if err != nil {
		return fmt.Errorf("%w: list local items: %s", ErrSyncFailed, err)
	}

	changes := client.localChanges(items)
	if len(changes) == 0 {
		client.log.Info("sync up: no changes", "owner_id", client.ownerID)
		return nil
	}

	resp, err := client.transport.RoundTrip(&protocol.SyncRequest{
		OwnerID:     client.ownerID,
		BaseVersion: client.baseVersion,
		Changes:     changes,
	})
	if err != nil {
		client.log.Error("sync up failed", "owner_id", client.ownerID, "err", err)
		return mapError(err)
	}

	if err := client.applyChanges(resp.Changes); err != nil {
		return err
	}

	client.recordSynced(changes, resp)
	client.log.Info("sync up", "owner_id", client.ownerID,
		"changes", len(changes), "server_changes", len(resp.Changes))
	return nil
}
