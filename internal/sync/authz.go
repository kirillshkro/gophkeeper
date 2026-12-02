package sync

// Authz checks that a user is allowed to synchronize the data of an owner.
//
// Authz abstracts the authorization policy (internal/authz) so that tests can
// substitute a mock. The sync package uses it only to reject the
// synchronization when the user is not the owner of the data.
type Authz interface {
	// CanSync reports whether userID can synchronize the data owned by
	// ownerID. It returns an error (e.g. ErrNotOwner) when the access is
	// denied.
	CanSync(userID, ownerID string) error
}
