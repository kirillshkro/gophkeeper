package sync

import (
	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// Transport is the channel between the client and the server for the
// synchronization protocol.
//
// Transport abstracts the network transport (HTTP, gRPC, ...) so that tests
// can substitute a mock. Implementations must return the sentinels of the
// sync package (ErrConflict, ErrStaleVersion, ErrNetwork) for the known
// failure modes so that the client can react to them.
type Transport interface {
	// RoundTrip publishes the changes of req to the server and returns the
	// server response: the server-side changes after req.BaseVersion and the
	// next base version to use in the following request.
	RoundTrip(req *protocol.SyncRequest) (*protocol.SyncResponse, error)
}
