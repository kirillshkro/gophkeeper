// Error sentinels of the client package.
//
// The sentinels are returned (wrapped) by the Client methods and detected
// with errors.Is. The caller can distinguish the failure modes: authentication
// errors (re-login needed), missing items, version conflicts, network errors
// and server errors.

package client

import "errors"

// ErrAuthFailed is returned when the client cannot authenticate with the
// server: the token is missing, invalid or expired, the credentials are
// wrong or the server denies the access.
var ErrAuthFailed = errors.New("auth failed")

// ErrNotFound is returned when the requested item is not stored on the server.
var ErrNotFound = errors.New("item not found")

// ErrConflict is returned when the client and the server disagree about an
// item version (optimistic concurrency control) or when the item already
// exists on the server.
var ErrConflict = errors.New("conflict")

// ErrNetwork is returned when the client cannot reach the server: the network
// is down, the request timed out or the transport failed.
var ErrNetwork = errors.New("network error")

// ErrServer is returned when the server answers with an unexpected status
// code, the response is malformed or the request is invalid.
var ErrServer = errors.New("server error")
