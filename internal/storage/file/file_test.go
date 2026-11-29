// Tests for the file storage adapter (tests-specs section 3.3 "File
// adapter").
//
// The adapter is exercised on a file in t.TempDir() in both formats (JSON
// and binary). The unexported write field is replaced to simulate write
// failures and verify the atomicity of the writes. Every error is checked
// through errors.Is against the format sentinels.
package file

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
)

// testOwnerID is the owner identifier used by every fixture of this file.
const testOwnerID = "owner"

// testOtherID is the identifier of the other owner used by the scoping tests.
const testOtherID = "other"

// testKey is the master key used by every fixture of this file.
var testKey = make([]byte, security.MasterKeyLen)

// newTestCredential builds a credential item owned by ownerID.
func newTestCredential(t *testing.T, login, password string, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewCredential(login, password)
	if err != nil {
		t.Fatalf("data.NewCredential: %v", err)
	}
	item.(*data.Credential).SetOwnerID(ownerID)
	return item
}

// newTestText builds a text item owned by ownerID with the given content and
// metadata.
func newTestText(t *testing.T, content string, meta data.Metadata, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewText(content, meta)
	if err != nil {
		t.Fatalf("data.NewText: %v", err)
	}
	item.(*data.Text).SetOwnerID(ownerID)
	return item
}

// FileSuite is a testify suite for the file adapter: every test runs on a
// fresh file provisioned by SetupTest.
type FileSuite struct {
	suite.Suite
	storage *File
	path    string
}

// SetupTest creates a fresh file storage in a temp directory (JSON format).
func (s *FileSuite) SetupTest() {
	s.path = filepath.Join(s.T().TempDir(), "gophkeeper.json")
	storage, err := New(s.path, format.FormatJSON, testKey, testOwnerID, slog.Default())
	if err != nil {
		s.T().Fatalf("file.New: %v", err)
	}
	s.storage = storage
}

// TestStorage_File runs the file adapter suite.
func TestStorage_File(t *testing.T) {
	suite.Run(t, &FileSuite{})
}

// TestCRUDAndList checks the full CRUD cycle: save, get, update (version
// increment), list and delete.
func (s *FileSuite) TestCRUDAndList() {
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

	updated := newTestCredential(s.T(), "login", "new-password", testOwnerID)
	updated.(*data.Credential).SetID(item.ID())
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

// TestBinaryFormat checks the binary format: a blob round-trips identically
// in a storage created with FormatBinary.
func (s *FileSuite) TestBinaryFormat() {
	binPath := filepath.Join(s.T().TempDir(), "gophkeeper.bin")
	storage, err := New(binPath, format.FormatBinary, testKey, testOwnerID, slog.Default())
	if err != nil {
		s.T().Fatalf("file.New: %v", err)
	}
	blob := []byte{0x00, 0x01, 0x02, 0xff, 0xfe}
	item, err := data.NewBinary(blob, data.Metadata{})
	if err != nil {
		s.T().Fatalf("data.NewBinary: %v", err)
	}
	item.(*data.Binary).SetOwnerID(testOwnerID)
	if err := storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	got, err := storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	b, ok := got.(*data.Binary)
	if !ok {
		s.T().Fatalf("Get: unexpected item type %T", got)
	}
	if !bytes.Equal(b.Data, blob) {
		s.T().Fatalf("Get: blob mismatch (got %x, want %x)", b.Data, blob)
	}
}

// TestFileCreated checks that the file is created on the first save and that
// an absent file yields an empty storage.
func (s *FileSuite) TestFileCreated() {
	if _, err := s.storage.Get("missing"); !errors.Is(err, format.ErrNotFound) {
		s.T().Fatalf("Get on absent file: err = %v, want ErrNotFound", err)
	}
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(s.path); err != nil {
		s.T().Fatalf("Stat: %v", err)
	}
}

// TestFileContainsNoPlaintext checks that the file content is encrypted: the
// password and content never appear in clear.
func (s *FileSuite) TestFileContainsNoPlaintext() {
	const secret = "super-secret-password-42"
	item := newTestCredential(s.T(), "login", secret, testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		s.T().Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(data), secret) {
		s.T().Fatalf("payload stored in plaintext in the file")
	}
}

// TestCorruptFile checks that a bit-flip in the file returns ErrCorruptData
// on the next read.
func (s *FileSuite) TestCorruptFile() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		s.T().Fatalf("ReadFile: %v", err)
	}
	data[5] ^= 0xff // bit-flip in the middle of the file
	if err := os.WriteFile(s.path, data, 0o600); err != nil {
		s.T().Fatalf("WriteFile: %v", err)
	}
	if _, err := s.storage.Get(item.ID()); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
}

// TestMetadataPreserved checks that the metadata is stored and read back.
func (s *FileSuite) TestMetadataPreserved() {
	meta := data.Metadata{Website: "example.com", Extra: map[string]string{"note": "notes"}}
	item := newTestText(s.T(), "content", meta, testOwnerID)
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
}

// TestOwnerScoping checks that the storage is scoped to the owner: items of
// another owner are rejected on save and update, and List of another owner
// returns ErrNotFound.
func (s *FileSuite) TestOwnerScoping() {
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
	alien.(*data.Credential).SetID(item.ID())
	if err := s.storage.Update(item.ID(), alien); !errors.Is(err, format.ErrNotOwner) {
		s.T().Fatalf("Update: err = %v, want ErrNotOwner", err)
	}
}

// TestVersionConflict checks that updating with a stale version returns
// ErrConflict.
func (s *FileSuite) TestVersionConflict() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	stale := newTestCredential(s.T(), "login", "new", testOwnerID)
	stale.(*data.Credential).SetID(item.ID())
	stale.(*data.Credential).SetVersion(item.Version() - 1)
	if err := s.storage.Update(item.ID(), stale); !errors.Is(err, format.ErrConflict) {
		s.T().Fatalf("Update: err = %v, want ErrConflict", err)
	}
}

// TestAtomicWrite checks that a failed write leaves the storage unmodified:
// a full-disk error returns ErrStorageFull, a generic error is returned as
// is, and in both cases the previous content is readable.
func (s *FileSuite) TestAtomicWrite() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}

	// Simulate a full disk: the write fails with ENOSPC.
	s.storage.write = func(path string, data []byte) error { return syscall.ENOSPC }
	other := newTestCredential(s.T(), "login2", "password2", testOwnerID)
	if err := s.storage.Save(other); !errors.Is(err, format.ErrStorageFull) {
		s.T().Fatalf("Save: err = %v, want ErrStorageFull", err)
	}

	// Simulate a generic write failure.
	s.storage.write = func(path string, data []byte) error { return errors.New("simulated write failure") }
	another := newTestCredential(s.T(), "login3", "password3", testOwnerID)
	if err := s.storage.Save(another); err == nil {
		s.T().Fatal("Save: expected an error, got nil")
	}

	// Restore the default write: the previous content is intact.
	s.storage.write = defaultWrite
	got, err := s.storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	if got.ID() != item.ID() || got.Version() != item.Version() {
		s.T().Fatalf("Get: item changed (id=%s version=%d)", got.ID(), got.Version())
	}
	items, err := s.storage.List(testOwnerID)
	if err != nil {
		s.T().Fatalf("List: %v", err)
	}
	if len(items) != 1 || items[0].ID() != item.ID() {
		s.T().Fatalf("List: got %d items, want 1", len(items))
	}
}

// TestConcurrentAccess checks that parallel saves and reads are race-free.
func (s *FileSuite) TestConcurrentAccess() {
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
