package sync

// Error sentinels of the sync package.
//
// The sentinels are returned (wrapped) by the SyncUp and SyncDown methods and
// detected with errors.Is. The transport implementations must return these
// sentinels for the known failure modes (see the Transport interface).

import (
	"errors"
	"fmt"
)

// ErrConflict is returned when the client and the server disagree about an
// item version: the server rejected the client's change because its version
// is not the latest (optimistic concurrency control). The local data is not
// modified; the client must run SyncDown to catch up with the server.
var ErrConflict = errors.New("sync conflict")

// ErrSyncFailed is returned when the synchronization cannot be completed and
// the cause is not one of the known sentinels (ErrConflict, ErrStaleVersion,
// ErrNetwork): a storage error, an unknown action, a malformed response, or
// an authorization failure.
var ErrSyncFailed = errors.New("sync failed")

// ErrStaleVersion is returned when the client's base version is older than
// the server's: the server rejected the client's change as stale. The local
// data is not modified; the client must run SyncDown to catch up with the
// server.
var ErrStaleVersion = errors.New("stale version")

// ErrNetwork is returned when the client cannot reach the server: the network
// is down, the request timed out, or the transport (TLS, HTTP) failed.
var ErrNetwork = errors.New("sync network error")

// mapError converts a transport or storage failure into the error vocabulary
// of the sync package. The known sentinels (ErrConflict, ErrStaleVersion,
// ErrNetwork) are returned as-is; any other error is wrapped in ErrSyncFailed.
func mapError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrConflict), errors.Is(err, ErrStaleVersion), errors.Is(err, ErrNetwork):
		return err
	default:
		return fmt.Errorf("%w: %s", ErrSyncFailed, err)
	}
}
