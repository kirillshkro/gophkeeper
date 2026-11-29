// Tests for the in-memory storage adapter (tests-specs section 3.2
// "Memory adapter").
//
// Every error is checked through errors.Is against the format sentinels.
package memory

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"sync"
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

// MemorySuite is a testify suite for the memory adapter.
type MemorySuite struct {
	suite.Suite
	storage *Memory
}

// SetupTest creates a fresh in-memory storage.
func (s *MemorySuite) SetupTest() {
	s.storage = New(testKey, testOwnerID, slog.Default())
}

// TestStorage_Memory runs the memory adapter suite.
func TestStorage_Memory(t *testing.T) {
	suite.Run(t, &MemorySuite{})
}

// TestCRUDAndList checks the full CRUD cycle: save, get, update (version
// increment), list and delete.
func (s *MemorySuite) TestCRUDAndList() {
	item := newTestCredential(s.T(), "login", "secret-password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	if _, err := s.storage.Get(item.ID()); err != nil {
		s.T().Fatalf("Get: %v", err)
	}

	updated := newTestCredential(s.T(), "login", "new-password", testOwnerID)
	updated.(*data.Credential).SetID(item.ID())
	if err := s.storage.Update(item.ID(), updated); err != nil {
		s.T().Fatalf("Update: %v", err)
	}
	got, err := s.storage.Get(item.ID())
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

// TestDuplicateSave checks that saving an item with an existing ID returns
// ErrConflict.
func (s *MemorySuite) TestDuplicateSave() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	another := newTestCredential(s.T(), "login2", "password2", testOwnerID)
	another.(*data.Credential).SetID(item.ID())
	if err := s.storage.Save(another); !errors.Is(err, format.ErrConflict) {
		s.T().Fatalf("Save: err = %v, want ErrConflict", err)
	}
}

// TestMetadataPreserved checks that the metadata is stored and read back.
func (s *MemorySuite) TestMetadataPreserved() {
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
// another owner are rejected on save and update.
func (s *MemorySuite) TestOwnerScoping() {
	other := newTestCredential(s.T(), "login", "password", testOtherID)
	if err := s.storage.Save(other); !errors.Is(err, format.ErrNotOwner) {
		s.T().Fatalf("Save: err = %v, want ErrNotOwner", err)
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
func (s *MemorySuite) TestVersionConflict() {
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

// TestUpdateNotFound checks that updating a missing ID returns ErrNotFound
// and deleting a missing ID returns ErrNotFound.
func (s *MemorySuite) TestUpdateNotFound() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Update(item.ID(), item); !errors.Is(err, format.ErrNotFound) {
		s.T().Fatalf("Update: err = %v, want ErrNotFound", err)
	}
	if err := s.storage.Delete(item.ID()); !errors.Is(err, format.ErrNotFound) {
		s.T().Fatalf("Delete: err = %v, want ErrNotFound", err)
	}
}

// TestBinaryRoundTrip checks that a binary blob survives a save/get round.
func (s *MemorySuite) TestBinaryRoundTrip() {
	blob := []byte{0x00, 0x01, 0x02, 0xff, 0xfe}
	item, err := data.NewBinary(blob, data.Metadata{})
	if err != nil {
		s.T().Fatalf("data.NewBinary: %v", err)
	}
	item.(*data.Binary).SetOwnerID(testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	got, err := s.storage.Get(item.ID())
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

// TestConcurrentAccess checks that parallel saves and reads are race-free.
func (s *MemorySuite) TestConcurrentAccess() {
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
