package storage

import "github.com/kirillshkro/gophkeeper/internal/data"

// Storage is the storage contract for the user's items.
//
// A Storage is scoped to a single owner: every operation sees only the
// owner's items. Implementations must be safe for concurrent use and
// guarantee the atomicity of writes: a failed write leaves the storage
// unmodified.
//
// The interface is stable: new adapters are added by implementing it
// without changing it itself (Open/Closed).
type Storage interface {
	// Save stores a new item. It returns ErrConflict when an item with the
	// same ID is already stored and ErrNotOwner when the item owner does not
	// match the storage owner.
	Save(item data.Item) error
	// Get returns the item with the given id or ErrNotFound when the item
	// is absent.
	Get(id string) (data.Item, error)
	// Update replaces the item with the given id and increments its version.
	// It returns ErrNotFound when the item is absent, ErrNotOwner when the
	// item owner does not match the storage owner and ErrConflict when the
	// item version is stale.
	Update(id string, item data.Item) error
	// Delete removes the item with the given id. It returns ErrNotFound when
	// the item is absent.
	Delete(id string) error
	// List returns the items of the given owner. It returns ErrNotFound when
	// the owner does not match the storage owner and an empty slice when the
	// owner has no items.
	List(ownerID string) ([]data.Item, error)
}
