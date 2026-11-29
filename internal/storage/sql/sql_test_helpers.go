package sql

import (
	"testing"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/security"
)

// testOwnerID is the owner identifier used by every fixture of this file.
const testOwnerID = "owner"

// testOtherID is the identifier of the other owner used by the scoping tests.
const testOtherID = "other"

// testKey is the master key used by every fixture of this file.
var testKey = make([]byte, security.MasterKeyLen)

// setOwner replaces the owner of the item via a type switch.
func setOwner(item data.Item, ownerID string) {
	switch v := item.(type) {
	case *data.Credential:
		v.SetOwnerID(ownerID)
	case *data.Text:
		v.SetOwnerID(ownerID)
	case *data.Binary:
		v.SetOwnerID(ownerID)
	case *data.Card:
		v.SetOwnerID(ownerID)
	}
}

// setID replaces the ID of the item (reconstruction path).
func setID(item data.Item, id string) {
	switch v := item.(type) {
	case *data.Credential:
		v.SetID(id)
	case *data.Text:
		v.SetID(id)
	case *data.Binary:
		v.SetID(id)
	case *data.Card:
		v.SetID(id)
	}
}

// setVersion replaces the version of the item.
func setVersion(item data.Item, version int) {
	switch v := item.(type) {
	case *data.Credential:
		v.SetVersion(version)
	case *data.Text:
		v.SetVersion(version)
	case *data.Binary:
		v.SetVersion(version)
	case *data.Card:
		v.SetVersion(version)
	}
}

// newTestCredential builds a credential item owned by ownerID.
func newTestCredential(t *testing.T, login, password string, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewCredential(login, password)
	if err != nil {
		t.Fatalf("data.NewCredential: %v", err)
	}
	setOwner(item, ownerID)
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
	setOwner(item, ownerID)
	return item
}

// newTestBinary builds a binary item owned by ownerID.
func newTestBinary(t *testing.T, blob []byte, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewBinary(blob, data.Metadata{})
	if err != nil {
		t.Fatalf("data.NewBinary: %v", err)
	}
	setOwner(item, ownerID)
	return item
}
