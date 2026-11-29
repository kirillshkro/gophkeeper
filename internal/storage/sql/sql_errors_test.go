// Tests for the SQL storage adapter: error paths and corrupted data
// (tests-specs sections 3.3 "GORM Gen / SQLite" and 3.5 "Logging and
// security").
//
// The adapter is exercised against a SQLite database file in t.TempDir():
// an in-memory database would be shared across the connections of the GORM
// pool and is not deterministic between tests, so a temp file gives clean
// isolation. Every error is checked through errors.Is against the format
// sentinels.
package sql

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
	"github.com/kirillshkro/gophkeeper/internal/storage/sql/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestNewInvalidDSN checks that New returns an error when the database file
// cannot be created.
func (s *SQLSuite) TestNewInvalidDSN() {
	_, err := New(filepath.Join(s.T().TempDir(), "no-such-dir", "db.sqlite"), testKey, testOwnerID, slog.Default())
	if err == nil {
		s.T().Fatal("New: expected an error, got nil")
	}
}

// TestNewAutoMigrateFailure checks that New returns an error when the
// migration cannot be applied (the database file is read-only).
func (s *SQLSuite) TestNewAutoMigrateFailure() {
	dir := s.T().TempDir()
	path := filepath.Join(dir, "gophkeeper.db")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		s.T().Fatalf("WriteFile: %v", err)
	}
	if err := os.Chmod(path, 0o400); err != nil {
		s.T().Fatalf("Chmod: %v", err)
	}
	if _, err := New(path, testKey, testOwnerID, slog.Default()); err == nil {
		s.T().Fatal("New: expected an error, got nil")
	}
}

// TestWriteFailure checks that write failures are returned to the caller:
// the storage is rebound to a read-only database connection, so reads keep
// working while every write fails.
func (s *SQLSuite) TestWriteFailure() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	dbRO, err := gorm.Open(sqlite.Open("file:"+s.dbPath+"?mode=ro"), &gorm.Config{})
	if err != nil {
		s.T().Fatalf("gorm.Open: %v", err)
	}
	s.storage.q = Use(dbRO)
	another := newTestCredential(s.T(), "login2", "password2", testOwnerID)
	if err := s.storage.Save(another); err == nil {
		s.T().Fatal("Save: expected an error, got nil")
	}
	updated := newTestCredential(s.T(), "login", "other", testOwnerID)
	setID(updated, item.ID())
	if err := s.storage.Update(item.ID(), updated); err == nil {
		s.T().Fatal("Update: expected an error, got nil")
	}
	if err := s.storage.Delete(item.ID()); err == nil {
		s.T().Fatal("Delete: expected an error, got nil")
	}
}

// TestCorruptDatabase checks that a corrupted database (truncated file)
// returns errors, not panics, on every read operation.
func (s *SQLSuite) TestCorruptDatabase() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	if err := os.Truncate(s.dbPath, 0); err != nil {
		s.T().Fatalf("Truncate: %v", err)
	}
	if _, err := s.storage.Get(item.ID()); err == nil {
		s.T().Fatal("Get: expected an error, got nil")
	}
	if _, err := s.storage.List(testOwnerID); err == nil {
		s.T().Fatal("List: expected an error, got nil")
	}
	updated := newTestCredential(s.T(), "login", "other", testOwnerID)
	setID(updated, item.ID())
	if err := s.storage.Update(item.ID(), updated); err == nil {
		s.T().Fatal("Update: expected an error, got nil")
	}
	if err := s.storage.Delete(item.ID()); err == nil {
		s.T().Fatal("Delete: expected an error, got nil")
	}
	another := newTestCredential(s.T(), "login2", "password2", testOwnerID)
	if err := s.storage.Save(another); err == nil {
		s.T().Fatal("Save: expected an error, got nil")
	}
}

// TestConcurrentUpdates checks that concurrent updates of the same item
// leave exactly one winner: every other update fails with ErrConflict and
// the stored version is incremented by one.
func (s *SQLSuite) TestConcurrentUpdates() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	const n = 5
	var wg sync.WaitGroup
	var conflicts int
	var mu sync.Mutex
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			updated := newTestCredential(s.T(), "login", "updated", testOwnerID)
			setID(updated, item.ID())
			if err := s.storage.Update(item.ID(), updated); err != nil {
				if !errors.Is(err, format.ErrConflict) {
					s.T().Errorf("Update: err = %v, want ErrConflict", err)
					return
				}
				mu.Lock()
				conflicts++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if conflicts != n-1 {
		s.T().Fatalf("concurrent updates: %d conflicts, want %d", conflicts, n-1)
	}
	got, err := s.storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	if got.Version() != item.Version()+1 {
		s.T().Fatalf("Get: version = %d, want %d", got.Version(), item.Version()+1)
	}
}

// openTestDB opens the SQLite database at path for raw row manipulation.
func openTestDB(t *testing.T, path string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm.Open: %v", err)
	}
	return db
}

// insertRow inserts a raw row into the items table.
func insertRow(t *testing.T, path string, row *model.Item) {
	t.Helper()
	db := openTestDB(t, path)
	if err := db.Table("items").Save(row).Error; err != nil {
		t.Fatalf("insert row: %v", err)
	}
}

// TestCorruptTypeRow checks that a row with an unknown type is reported as
// corrupted data on Get and List.
func (s *SQLSuite) TestCorruptTypeRow() {
	payload, err := security.Encrypt([]byte(`{"login":"a","password":"b"}`), testKey)
	if err != nil {
		s.T().Fatalf("Encrypt: %v", err)
	}
	insertRow(s.T(), s.dbPath, &model.Item{
		ID: "corrupt-type", OwnerID: testOwnerID, Type: "unknown", Version: 1, Payload: payload,
		Metadata: "{}",
	})
	if _, err := s.storage.Get("corrupt-type"); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
	if _, err := s.storage.List(testOwnerID); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("List: err = %v, want ErrCorruptData", err)
	}
}

// TestCorruptMetadataRow checks that a row with invalid metadata JSON is
// reported as corrupted data on Get.
func (s *SQLSuite) TestCorruptMetadataRow() {
	payload, err := security.Encrypt([]byte(`{"login":"a","password":"b"}`), testKey)
	if err != nil {
		s.T().Fatalf("Encrypt: %v", err)
	}
	insertRow(s.T(), s.dbPath, &model.Item{
		ID: "corrupt-metadata", OwnerID: testOwnerID, Type: "credential", Version: 1, Payload: payload,
		Metadata: "{invalid",
	})
	if _, err := s.storage.Get("corrupt-metadata"); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
}

// TestCorruptPayloadRow checks that a row whose payload does not match the
// item type is reported as corrupted data on Get.
func (s *SQLSuite) TestCorruptPayloadRow() {
	payload, err := security.Encrypt([]byte(`{"data":"!!!not-base64!!!"}`), testKey)
	if err != nil {
		s.T().Fatalf("Encrypt: %v", err)
	}
	insertRow(s.T(), s.dbPath, &model.Item{
		ID: "corrupt-payload", OwnerID: testOwnerID, Type: "binary", Version: 1, Payload: payload,
		Metadata: "{}",
	})
	if _, err := s.storage.Get("corrupt-payload"); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
}
