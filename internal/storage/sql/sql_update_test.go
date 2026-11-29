// Tests for the SQL storage adapter: update, delete and metadata scenarios
// (tests-specs sections 3.3 "GORM Gen / SQLite" and 3.4 "Data integrity").
//
// The adapter is exercised against a SQLite database file in t.TempDir():
// an in-memory database would be shared across the connections of the GORM
// pool and is not deterministic between tests, so a temp file gives clean
// isolation. Every error is checked through errors.Is against the format
// sentinels.
package sql

import (
	"bytes"
	"errors"
	"fmt"
	"sync"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// TestSaveConflict checks that saving an item with an existing ID returns
// ErrConflict and leaves the stored item unmodified.
func (s *SQLSuite) TestSaveConflict() {
	first := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(first); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	second := newTestCredential(s.T(), "login", "other", testOwnerID)
	setID(second, first.ID())
	if err := s.storage.Save(second); !errors.Is(err, format.ErrConflict) {
		s.T().Fatalf("Save: err = %v, want ErrConflict", err)
	}
	got, err := s.storage.Get(first.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	cred := got.(*data.Credential)
	if cred.Password != "password" {
		s.T().Fatalf("Save conflict: stored item was modified (password=%q)", cred.Password)
	}
}

// TestUpdateStaleVersion checks that updating with a stale version returns
// ErrConflict.
func (s *SQLSuite) TestUpdateStaleVersion() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	stale := newTestCredential(s.T(), "login", "new", testOwnerID)
	setID(stale, item.ID())
	setVersion(stale, item.Version()-1)
	if err := s.storage.Update(item.ID(), stale); !errors.Is(err, format.ErrConflict) {
		s.T().Fatalf("Update: err = %v, want ErrConflict", err)
	}
}

// TestUpdateNotFound checks that updating an absent item returns ErrNotFound.
func (s *SQLSuite) TestUpdateNotFound() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Update(item.ID(), item); !errors.Is(err, format.ErrNotFound) {
		s.T().Fatalf("Update: err = %v, want ErrNotFound", err)
	}
}

// TestUpdateWrongID checks that updating with a mismatching ID returns
// ErrConflict.
func (s *SQLSuite) TestUpdateWrongID() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	other := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Update(item.ID(), other); !errors.Is(err, format.ErrConflict) {
		s.T().Fatalf("Update: err = %v, want ErrConflict", err)
	}
}

// TestDeleteNotFound checks that deleting an absent item returns
// ErrNotFound.
func (s *SQLSuite) TestDeleteNotFound() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Delete(item.ID()); !errors.Is(err, format.ErrNotFound) {
		s.T().Fatalf("Delete: err = %v, want ErrNotFound", err)
	}
}

// TestOwnerScoping checks that the storage is scoped to the owner: items of
// another owner are rejected on save and update, and List of another owner
// returns ErrNotFound.
func (s *SQLSuite) TestOwnerScoping() {
	other := newTestCredential(s.T(), "login", "password", testOtherID)
	if err := s.storage.Save(other); !errors.Is(err, format.ErrNotOwner) {
		s.T().Fatalf("Save: err = %v, want ErrNotOwner", err)
	}
	if _, err := s.storage.List(testOtherID); !errors.Is(err, format.ErrNotFound) {
		s.T().Fatalf("List: err = %v, want ErrNotFound", err)
	}

	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	alien := newTestCredential(s.T(), "login", "password", testOtherID)
	setID(alien, item.ID())
	if err := s.storage.Update(item.ID(), alien); !errors.Is(err, format.ErrNotOwner) {
		s.T().Fatalf("Update: err = %v, want ErrNotOwner", err)
	}
}

// TestMetadataAndBinaryRoundTrip checks that metadata is preserved and a
// binary blob round-trips identically.
func (s *SQLSuite) TestMetadataAndBinaryRoundTrip() {
	meta := data.Metadata{Website: "example.com", Extra: map[string]string{"note": "notes"}}
	item := newTestText(s.T(), "some content", meta, testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	got, err := s.storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	if got.Metadata().Website != meta.Website || got.Metadata().Extra["note"] != meta.Extra["note"] {
		s.T().Fatalf("Get: metadata mismatch (got %v, want %v)", got.Metadata(), meta)
	}

	blob := []byte{0x00, 0x01, 0x02, 0xff, 0xfe}
	bin := newTestBinary(s.T(), blob, testOwnerID)
	if err := s.storage.Save(bin); err != nil {
		s.T().Fatalf("Save binary: %v", err)
	}
	got, err = s.storage.Get(bin.ID())
	if err != nil {
		s.T().Fatalf("Get binary: %v", err)
	}
	b, ok := got.(*data.Binary)
	if !ok {
		s.T().Fatalf("Get binary: unexpected item type %T", got)
	}
	if !bytes.Equal(b.Data, blob) {
		s.T().Fatalf("Get binary: blob mismatch (got %x, want %x)", b.Data, blob)
	}
}

// TestUpdateMetadataOnly checks that updating metadata does not touch the
// payload.
func (s *SQLSuite) TestUpdateMetadataOnly() {
	item := newTestText(s.T(), "content", data.Metadata{Website: "old"}, testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	updated := newTestText(s.T(), "content", data.Metadata{Website: "new"}, testOwnerID)
	setID(updated, item.ID())
	if err := s.storage.Update(item.ID(), updated); err != nil {
		s.T().Fatalf("Update: %v", err)
	}
	got, err := s.storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	if got.Metadata().Website != "new" {
		s.T().Fatalf("Get: metadata not updated (got %q)", got.Metadata().Website)
	}
	text := got.(*data.Text)
	if text.Content != "content" {
		s.T().Fatalf("Get: payload was touched (got %q)", text.Content)
	}
}

// TestTransactionRollback checks that a failed transaction rolls back all of
// its writes.
func (s *SQLSuite) TestTransactionRollback() {
	a := newTestCredential(s.T(), "a", "pa", testOwnerID)
	b := newTestCredential(s.T(), "b", "pb", testOwnerID)
	err := s.storage.Tx(func(tx *Query) error {
		rowA, err := s.storage.toRow(a)
		if err != nil {
			return err
		}
		if err := tx.Item.itemDo.Create(rowA); err != nil {
			return err
		}
		rowB, err := s.storage.toRow(b)
		if err != nil {
			return err
		}
		if err := tx.Item.itemDo.Create(rowB); err != nil {
			return err
		}
		return fmt.Errorf("simulated failure")
	})
	if err == nil {
		s.T().Fatal("Tx: expected an error, got nil")
	}
	items, err := s.storage.List(testOwnerID)
	if err != nil {
		s.T().Fatalf("List: %v", err)
	}
	if len(items) != 0 {
		s.T().Fatalf("Tx: rollback failed, stored %d items", len(items))
	}
}

// TestConcurrentSaves checks that parallel saves and reads are race-free and
// that every item ends up stored.
func (s *SQLSuite) TestConcurrentSaves() {
	items := make([]data.Item, 10)
	for i := range items {
		items[i] = newTestCredential(s.T(), fmt.Sprintf("login-%d", i), fmt.Sprintf("pass-%d", i), testOwnerID)
	}
	var wg sync.WaitGroup
	for _, item := range items {
		wg.Add(1)
		go func(item data.Item) {
			defer wg.Done()
			if err := s.storage.Save(item); err != nil {
				s.T().Errorf("Save: %v", err)
			}
			if _, err := s.storage.Get(item.ID()); err != nil {
				s.T().Errorf("Get: %v", err)
			}
		}(item)
	}
	wg.Wait()
	got, err := s.storage.List(testOwnerID)
	if err != nil {
		s.T().Fatalf("List: %v", err)
	}
	if len(got) != 10 {
		s.T().Fatalf("List: got %d items, want 10", len(got))
	}
}
