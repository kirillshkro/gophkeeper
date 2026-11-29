// Tests for the SQL storage adapter (tests-specs sections 3.3 "GORM Gen /
// SQLite" and 3.4 "Data integrity").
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
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// SQLSuite is a testify suite for the SQL adapter: every test runs on a
// fresh database provisioned by SetupTest.
type SQLSuite struct {
	suite.Suite
	storage *SQL
	dbPath  string
}

// SetupTest creates a fresh SQLite database and storage in a temp directory.
func (s *SQLSuite) SetupTest() {
	dir := s.T().TempDir()
	s.dbPath = filepath.Join(dir, "gophkeeper.db")
	storage, err := New(s.dbPath, testKey, testOwnerID, slog.Default())
	if err != nil {
		s.T().Fatalf("sql.New: %v", err)
	}
	s.storage = storage
}

// TestStorage_SQL runs the SQL adapter suite.
func TestStorage_SQL(t *testing.T) {
	suite.Run(t, &SQLSuite{})
}

// TestCRUDAndList checks the full CRUD cycle: save, get, update (version
// increment), list and delete.
func (s *SQLSuite) TestCRUDAndList() {
	item := newTestCredential(s.T(), "login", "secret-password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}

	got, err := s.storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	if got.ID() != item.ID() || got.OwnerID() != item.OwnerID() || got.Version() != item.Version() {
		s.T().Fatalf("Get: item mismatch (id=%s owner=%s version=%d)", got.ID(), got.OwnerID(), got.Version())
	}
	cred, ok := got.(*data.Credential)
	if !ok {
		s.T().Fatalf("Get: unexpected item type %T", got)
	}
	if cred.Login != "login" || cred.Password != "secret-password" {
		s.T().Fatalf("Get: payload mismatch (login=%q password=%q)", cred.Login, cred.Password)
	}

	// Update with the current version increments the version.
	updated := newTestCredential(s.T(), "login", "new-password", testOwnerID)
	setID(updated, item.ID())
	if err := s.storage.Update(item.ID(), updated); err != nil {
		s.T().Fatalf("Update: %v", err)
	}
	got, err = s.storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get after update: %v", err)
	}
	if got.Version() != item.Version()+1 {
		s.T().Fatalf("Get: version = %d, want %d", got.Version(), item.Version()+1)
	}

	// List returns only the owner's items.
	items, err := s.storage.List(testOwnerID)
	if err != nil {
		s.T().Fatalf("List: %v", err)
	}
	if len(items) != 1 || items[0].ID() != item.ID() {
		s.T().Fatalf("List: got %d items, want 1", len(items))
	}

	if err := s.storage.Delete(item.ID()); err != nil {
		s.T().Fatalf("Delete: %v", err)
	}
	if _, err := s.storage.Get(item.ID()); !errors.Is(err, format.ErrNotFound) {
		s.T().Fatalf("Get after delete: err = %v, want ErrNotFound", err)
	}
}

// TestPayloadNotInPlaintext checks that the sensitive data is encrypted in
// the database file: the password never appears in clear.
func (s *SQLSuite) TestPayloadNotInPlaintext() {
	const secret = "super-secret-password-42"
	item := newTestCredential(s.T(), "login", secret, testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(s.dbPath)
	if err != nil {
		s.T().Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(data), secret) {
		s.T().Fatalf("payload stored in plaintext in the database file")
	}
}

// TestCorruptPayload checks that a corrupted payload returns ErrCorruptData.
func (s *SQLSuite) TestCorruptPayload() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	if _, err := s.storage.q.Item.itemDo.Where(s.storage.q.Item.ID.Eq(item.ID())).
		UpdateColumn(s.storage.q.Item.Payload, 00112233); err != nil {
		s.T().Fatalf("corrupt payload: %v", err)
	}

	if _, err := s.storage.Get(item.ID()); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
}
