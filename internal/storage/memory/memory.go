// Package memory implements the in-memory storage adapter.
//
// The adapter stores the items in a map guarded by a read/write mutex and is
// intended for fast tests, quick access and development. It encrypts the
// items with the master key before storing them, so the sensitive data is
// never held in clear in memory.
package memory

import (
	"log/slog"
	"sync"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// Memory is an in-memory implementation of the storage.Storage interface.
//
// It is safe for concurrent use.
type Memory struct {
	mu      sync.RWMutex
	items   map[string][]byte // item ID -> encrypted item
	ownerID string
	key     []byte
	log     *slog.Logger
}

// New returns a fresh in-memory storage scoped to ownerID and encrypting
// the items with key.
func New(key []byte, ownerID string, log *slog.Logger) *Memory {
	return &Memory{
		items:   make(map[string][]byte),
		ownerID: ownerID,
		key:     key,
		log:     log,
	}
}

// Save implements the storage.Storage interface.
func (m *Memory) Save(item data.Item) error {
	if err := format.ValidateItem(item, m.ownerID); err != nil {
		m.log.Error("save failed", "err", err)
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[item.ID()]; ok {
		m.log.Error("save failed", "err", format.ErrConflict)
		return format.ErrConflict
	}
	encrypted, err := format.EncryptItem(m.key, item)
	if err != nil {
		m.log.Error("save failed", "err", err)
		return err
	}
	m.items[item.ID()] = encrypted
	m.log.Info("item saved", "id", item.ID(), "type", item.Type().String())
	return nil
}

// Get implements the storage.Storage interface.
func (m *Memory) Get(id string) (data.Item, error) {
	m.mu.RLock()
	encrypted, ok := m.items[id]
	m.mu.RUnlock()
	if !ok {
		return nil, format.ErrNotFound
	}
	item, err := format.DecryptItem(m.key, encrypted)
	if err != nil {
		m.log.Error("get failed", "err", err)
		return nil, err
	}
	return item, nil
}

// Update implements the storage.Storage interface.
func (m *Memory) Update(id string, item data.Item) error {
	if err := format.ValidateItem(item, m.ownerID); err != nil {
		m.log.Error("update failed", "err", err)
		return err
	}
	if item.ID() != id {
		m.log.Error("update failed", "err", format.ErrConflict)
		return format.ErrConflict
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	encrypted, ok := m.items[id]
	if !ok {
		m.log.Error("update failed", "err", format.ErrNotFound)
		return format.ErrNotFound
	}
	stored, err := format.DecryptItem(m.key, encrypted)
	if err != nil {
		return err
	}
	if item.Version() != stored.Version() {
		m.log.Error("update failed", "err", format.ErrConflict)
		return format.ErrConflict
	}
	// The item is stored with the next version: the caller's item is
	// updated with the new version and timestamp.
	core := format.CoreOf(item)
	if core == nil {
		return format.ErrCorruptData
	}
	core.Bump()
	encrypted, err = format.EncryptItem(m.key, item)
	if err != nil {
		m.log.Error("update failed", "err", err)
		return err
	}
	m.items[id] = encrypted
	m.log.Info("item updated", "id", item.ID(), "version", item.Version())
	return nil
}

// Delete implements the storage.Storage interface.
func (m *Memory) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[id]; !ok {
		m.log.Error("delete failed", "err", format.ErrNotFound)
		return format.ErrNotFound
	}
	// remove the entry so the encrypted data is not retained in memory
	delete(m.items, id)
	m.log.Info("item deleted", "id", id)
	return nil
}

// List implements the storage.Storage interface.
func (m *Memory) List(ownerID string) ([]data.Item, error) {
	if ownerID != m.ownerID {
		return nil, format.ErrNotFound
	}
	m.mu.RLock()
	ids := make([]string, 0, len(m.items))
	for id := range m.items {
		ids = append(ids, id)
	}
	encryptedByID := m.items
	m.mu.RUnlock()
	items := make([]data.Item, 0, len(ids))
	for _, id := range ids {
		item, err := format.DecryptItem(m.key, encryptedByID[id])
		if err != nil {
			m.log.Error("list failed", "err", err)
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
