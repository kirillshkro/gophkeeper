// Package file implements the file-based storage adapter.
//
// The adapter stores the items in a single file, encrypted with the master
// key: the sensitive data (passwords, card numbers, binary blobs) never
// reaches the file in clear. The file format is selected by the user
// (FormatJSON or FormatBinary). Writes are atomic: the new content is
// written to a temporary file and renamed over the old one, so a failed
// write leaves the storage unmodified.
package file

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// File is a file-based implementation of the storage.Storage interface.
//
// It is safe for concurrent use.
type File struct {
	mu      sync.RWMutex
	path    string
	format  format.Format
	key     []byte
	ownerID string
	log     *slog.Logger
	// write replaces the default atomic file write; it is set by tests to
	// simulate write failures.
	write func(path string, data []byte) error
}

// New returns a file storage at path in the given format, encrypting the
// items with key and scoped to ownerID. The directory of path is created
// when it does not exist; an error is returned when the path is not
// writable or the format is unknown.
func New(path string, f format.Format, key []byte, ownerID string, log *slog.Logger) (*File, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		// check that the directory is writable: create and remove a
		// temporary file in it.
		tmp, err := os.CreateTemp(dir, ".gophkeeper-")
		if err != nil {
			return nil, err
		}
		tmp.Close()
		os.Remove(tmp.Name())
	}
	return &File{
		path:    path,
		format:  f,
		key:     key,
		ownerID: ownerID,
		log:     log,
		write:   defaultWrite,
	}, nil
}

// Save implements the storage.Storage interface.
func (f *File) Save(item data.Item) error {
	if err := format.ValidateItem(item, f.ownerID); err != nil {
		f.log.Error("save failed", "err", err)
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	items, err := f.load()
	if err != nil {
		f.log.Error("save failed", "err", err)
		return err
	}
	if _, ok := items[item.ID()]; ok {
		f.log.Error("save failed", "err", format.ErrConflict)
		return format.ErrConflict
	}
	encrypted, err := format.EncryptItem(f.key, item)
	if err != nil {
		f.log.Error("save failed", "err", err)
		return err
	}
	items[item.ID()] = encrypted
	if err := f.writeItems(items); err != nil {
		f.log.Error("save failed", "err", err)
		return err
	}
	f.log.Info("item saved", "id", item.ID(), "type", item.Type().String())
	return nil
}

// Get implements the storage.Storage interface.
func (f *File) Get(id string) (data.Item, error) {
	f.mu.RLock()
	items, err := f.load()
	f.mu.RUnlock()
	if err != nil {
		f.log.Error("get failed", "err", err)
		return nil, err
	}
	encrypted, ok := items[id]
	if !ok {
		return nil, format.ErrNotFound
	}
	item, err := format.DecryptItem(f.key, encrypted)
	if err != nil {
		f.log.Error("get failed", "err", err)
		return nil, err
	}
	return item, nil
}

// Update implements the storage.Storage interface.
func (f *File) Update(id string, item data.Item) error {
	if err := format.ValidateItem(item, f.ownerID); err != nil {
		f.log.Error("update failed", "err", err)
		return err
	}
	if item.ID() != id {
		f.log.Error("update failed", "err", format.ErrConflict)
		return format.ErrConflict
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	items, err := f.load()
	if err != nil {
		f.log.Error("update failed", "err", err)
		return err
	}
	encrypted, ok := items[id]
	if !ok {
		f.log.Error("update failed", "err", format.ErrNotFound)
		return format.ErrNotFound
	}
	stored, err := format.DecryptItem(f.key, encrypted)
	if err != nil {
		return err
	}
	if item.Version() != stored.Version() {
		f.log.Error("update failed", "err", format.ErrConflict)
		return format.ErrConflict
	}
	// The item is stored with the next version: the caller's item is
	// updated with the new version and timestamp.
	core := format.CoreOf(item)
	if core == nil {
		return format.ErrCorruptData
	}
	core.Bump()
	items[id], err = format.EncryptItem(f.key, item)
	if err != nil {
		f.log.Error("update failed", "err", err)
		return err
	}
	if err := f.writeItems(items); err != nil {
		f.log.Error("update failed", "err", err)
		return err
	}
	f.log.Info("item updated", "id", item.ID(), "version", item.Version())
	return nil
}

// Delete implements the storage.Storage interface.
func (f *File) Delete(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	items, err := f.load()
	if err != nil {
		f.log.Error("delete failed", "err", err)
		return err
	}
	if _, ok := items[id]; !ok {
		f.log.Error("delete failed", "err", format.ErrNotFound)
		return format.ErrNotFound
	}
	delete(items, id)
	if err := f.writeItems(items); err != nil {
		f.log.Error("delete failed", "err", err)
		return err
	}
	f.log.Info("item deleted", "id", id)
	return nil
}

// List implements the storage.Storage interface.
func (f *File) List(ownerID string) ([]data.Item, error) {
	if ownerID != f.ownerID {
		return nil, format.ErrNotFound
	}
	f.mu.RLock()
	items, err := f.load()
	f.mu.RUnlock()
	if err != nil {
		f.log.Error("list failed", "err", err)
		return nil, err
	}
	out := make([]data.Item, 0, len(items))
	for _, encrypted := range items {
		item, err := format.DecryptItem(f.key, encrypted)
		if err != nil {
			f.log.Error("list failed", "err", err)
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

// load returns the stored items (id -> encrypted item) without locking; the
// caller must hold f.mu. A missing file yields an empty map.
func (f *File) load() (map[string][]byte, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string][]byte), nil
		}
		return nil, err
	}
	return parseFile(f.format, data)
}

// writeItems serializes items and writes them to the file atomically. The
// caller must hold f.mu.
func (f *File) writeItems(items map[string][]byte) error {
	data, err := serializeFile(f.format, items)
	if err != nil {
		return err
	}
	if err := f.write(f.path, data); err != nil {
		if isNoSpace(err) {
			return fmt.Errorf("%w: %w", format.ErrStorageFull, err)
		}
		return err
	}
	return nil
}

// isNoSpace reports whether err is an ENOSPC error (disk full).
func isNoSpace(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && errno == syscall.ENOSPC
}

// defaultWrite writes data to path atomically: the content is written to a
// temporary file in the same directory and renamed over path. The temporary
// file is removed when the write fails.
func defaultWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".gophkeeper-")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			os.Remove(tmpName)
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmpName, path); err != nil {
		return err
	}
	return nil
}
