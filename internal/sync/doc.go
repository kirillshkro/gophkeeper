// Package sync implements data synchronization for the GophKeeper
// system.
//
// This package provides synchronization of private data between
// the server and multiple authorized client instances of one
// owner.
//
// The Client type is the main API: SyncUp publishes the local changes of
// the owner to the server and applies the server response delta to the
// local storage, while SyncDown fetches the server changes after the last
// synchronized version and applies them to the local storage. The
// synchronization is incremental (only the delta since the last synchronized
// version is transferred), atomic (a failed SyncDown application rolls back
// the local storage to the previous state) and idempotent (repeated calls
// with the same state are no-ops).
//
// Conflicts between two versions of the same item are resolved by
// ResolveConflict: the resolution is deterministic (last write wins by
// UpdatedAt, a tie is broken by the stable key ownerID + itemID), the
// metadata is merged as a union and the result version is the maximum of
// the two versions.
//
// The Transport and Authz interfaces abstract the network transport and the
// authorization policy so that they can be substituted by mocks in tests.
// The known failure modes are returned as the sentinels ErrConflict,
// ErrStaleVersion and ErrNetwork (detected with errors.Is); any other
// failure is wrapped in ErrSyncFailed.
package sync

