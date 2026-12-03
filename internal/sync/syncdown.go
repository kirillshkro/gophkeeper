package sync

import (
	"fmt"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// SyncDown fetches the server changes after the client's last synchronized
// version and applies them to the local storage.
//
// The returned changes are the server delta (in the server order). When the
// delta is empty, SyncDown is a no-op: the server is contacted, no local
// changes are made and nil is returned.
//
// The application is atomic: when one of the writes fails, the local storage
// is restored to its pre-call state (rollback) and an error is returned.
// A transport failure (network, conflict, stale version) leaves the local
// storage unchanged.
func SyncDown(client *Client) ([]Change, error) {
	client.mu.Lock()
	defer client.mu.Unlock()

	if err := client.authz.CanSync(client.userID, client.ownerID); err != nil {
		return nil, fmt.Errorf("%w: owner check failed", err)
	}

	resp, err := client.transport.RoundTrip(&protocol.SyncRequest{
		OwnerID:     client.ownerID,
		BaseVersion: client.baseVersion,
	})
	if err != nil {
		client.log.Error("sync down failed", "owner_id", client.ownerID, "err", err)
		return nil, mapError(err)
	}

	changes := resp.Changes
	if err := client.applyChanges(changes); err != nil {
		return nil, err
	}

	for _, ch := range changes {
		client.lastSynced[ch.Item.ID()] = ch.Item
	}
	client.baseVersion = resp.NextBaseVersion

	client.log.Info("sync down", "owner_id", client.ownerID, "changes", len(changes))
	return changes, nil
}

// applyChangeOp is one planned write to the local storage.
type applyChangeOp struct {
	// id is the item identifier.
	id string
	// item is the target item to store (nil for a pure delete).
	item data.Item
	// prev is the previous local item (nil when the item was not in the
	// local storage).
	prev data.Item
	// deleted reports whether the op removes the item.
	deleted bool
}

// applyChanges applies the server changes to the local storage atomically:
// either all changes are applied or none are (on failure the previous state
// is restored).
//
// The changes are applied in version order (version, then item ID), so that
// a batch containing several versions of the same item converges to the
// latest one.
func (c *Client) applyChanges(changes []Change) error {
	if len(changes) == 0 {
		return nil
	}

	items, err := c.storage.List(c.ownerID)
	if err != nil {
		return fmt.Errorf("%w: list local items: %s", ErrSyncFailed, err)
	}
	state := make(map[string]data.Item, len(items))
	for _, item := range items {
		state[item.ID()] = item
	}

	ops, err := c.planChanges(sortChanges(changes), state)
	if err != nil {
		return err
	}
	for i, op := range ops {
		if err := c.execOp(op); err != nil {
			for j := i - 1; j >= 0; j-- {
				if err := c.undoOp(ops[j]); err != nil {
					return fmt.Errorf("%w: rollback: %s", ErrSyncFailed, err)
				}
			}
			return fmt.Errorf("%w: apply change: %s", ErrSyncFailed, err)
		}
	}
	return nil
}

// planChanges computes the write operations to apply the changes to the
// current local state. The state is a snapshot of the local storage (item ID
// to item) that advances as the plan progresses, so that several changes to
// the same item within one batch are applied in sequence.
func (c *Client) planChanges(changes []Change, state map[string]data.Item) ([]applyChangeOp, error) {
	ops := make([]applyChangeOp, 0, len(changes))
	for _, ch := range changes {
		id := ch.Item.ID()
		prev, ok := state[id]
		var op applyChangeOp
		switch ch.Action {
		case protocol.ActionCreate:
			if !ok {
				op = applyChangeOp{id: id, item: ch.Item}
			} else {
				op = applyChangeOp{id: id, item: ResolveConflict(prev, ch.Item), prev: prev}
			}
		case protocol.ActionUpdate:
			if !ok {
				op = applyChangeOp{id: id, item: ch.Item}
			} else if itemsEqual(prev, ch.Item) {
				// The local copy already matches the server change: skip.
				continue
			} else {
				op = applyChangeOp{id: id, item: ResolveConflict(prev, ch.Item), prev: prev}
			}
		case protocol.ActionDelete:
			if !ok {
				continue // The item is already absent locally: nothing to do.
			}
			op = applyChangeOp{id: id, prev: prev, deleted: true}
		default:
			return nil, fmt.Errorf("%w: unknown action %q for item %s", ErrSyncFailed, ch.Action, id)
		}
		ops = append(ops, op)
		// Advance the simulated state: the next change of the same item
		// sees the result of this one.
		if op.deleted {
			delete(state, id)
		} else {
			state[id] = op.item
		}
	}
	return ops, nil
}

// execOp executes one planned write against the local storage.
func (c *Client) execOp(op applyChangeOp) error {
	if op.deleted {
		if err := c.storage.Delete(op.id); err != nil {
			return err
		}
		return nil
	}
	if op.prev != nil {
		if err := c.storage.Delete(op.id); err != nil {
			return err
		}
	}
	return c.storage.Save(op.item)
}

// undoOp restores the previous state of the item that op modified.
func (c *Client) undoOp(op applyChangeOp) error {
	if op.prev == nil {
		return c.storage.Delete(op.id)
	}
	return c.storage.Save(op.prev)
}
