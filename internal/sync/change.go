package sync

import (
	"sort"

	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// Change is a single element of the incremental synchronization delta.
//
// This is an alias of protocol.Change: the sync package reuses the protocol
// contract (item, action, version, timestamp) instead of duplicating the
// type. Changes flow in both directions: the client sends them to the server
// (SyncUp) and receives them from the server (SyncDown).
type Change = protocol.Change

// sortChanges sorts changes in a deterministic order: by version, then by
// item ID. The receiver is sorted in place and returned.
func sortChanges(changes []Change) []Change {
	sort.SliceStable(changes, func(i, j int) bool {
		if changes[i].Version != changes[j].Version {
			return changes[i].Version < changes[j].Version
		}
		return changes[i].Item.ID() < changes[j].Item.ID()
	})
	return changes
}

