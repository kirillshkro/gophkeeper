// Package format — tests for the item serialization (SerializeItem,
// DeserializeItem, EncryptItem, DecryptItem and ValidateItem).
package format

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/security"
)

// testKey is the master key used by every fixture of this file.
var testKey = make([]byte, security.MasterKeyLen)

// fakeItem is a data.Item that is not one of the concrete types, so the
// type switches of the serializer hit their default branches.
type fakeItem struct{}

func (f *fakeItem) ID() string              { return "id" }
func (f *fakeItem) Type() data.ItemType     { return data.TypeText }
func (f *fakeItem) OwnerID() string         { return "owner" }
func (f *fakeItem) Metadata() data.Metadata { return data.Metadata{} }
func (f *fakeItem) Version() int            { return 1 }
func (f *fakeItem) CreatedAt() time.Time    { return time.Time{} }
func (f *fakeItem) UpdatedAt() time.Time    { return time.Time{} }

// newCredential builds a credential item owned by ownerID.
func newCredential(t *testing.T, login, password, ownerID string) *data.Credential {
	t.Helper()
	item, err := data.NewCredential(login, password)
	if err != nil {
		t.Fatalf("data.NewCredential: %v", err)
	}
	cred := item.(*data.Credential)
	cred.SetOwnerID(ownerID)
	return cred
}

// newText builds a text item owned by ownerID.
func newText(t *testing.T, content, ownerID string) *data.Text {
	t.Helper()
	item, err := data.NewText(content, data.Metadata{})
	if err != nil {
		t.Fatalf("data.NewText: %v", err)
	}
	text := item.(*data.Text)
	text.SetOwnerID(ownerID)
	return text
}

// newBinary builds a binary item owned by ownerID.
func newBinary(t *testing.T, raw []byte, ownerID string) *data.Binary {
	t.Helper()
	item, err := data.NewBinary(raw, data.Metadata{})
	if err != nil {
		t.Fatalf("data.NewBinary: %v", err)
	}
	bin := item.(*data.Binary)
	bin.SetOwnerID(ownerID)
	return bin
}

// newCard builds a card item owned by ownerID.
func newCard(t *testing.T, number, expiry, cvv, holder, ownerID string) *data.Card {
	t.Helper()
	item, err := data.NewCard(number, expiry)
	if err != nil {
		t.Fatalf("data.NewCard: %v", err)
	}
	card := item.(*data.Card)
	if err := card.SetCVV(cvv); err != nil {
		t.Fatalf("data.Card.SetCVV: %v", err)
	}
	if err := card.SetHolder(holder); err != nil {
		t.Fatalf("data.Card.SetHolder: %v", err)
	}
	card.SetOwnerID(ownerID)
	return card
}

// TestSerializeItem checks that every concrete type is serialized into a
// valid JSON document and that an unknown type fails with ErrCorruptData.
func TestSerializeItem(t *testing.T) {
	t.Helper()
	tests := []struct {
		name      string
		item      data.Item
		wantError error
	}{
		{"credential", newCredential(t, "login", "password", "owner"), nil},
		{"text", newText(t, "hello", "owner"), nil},
		{"binary", newBinary(t, []byte{0x01, 0x02, 0x03}, "owner"), nil},
		{"card", newCard(t, "4111111111111111", "12/28", "123", "John Doe", "owner"), nil},
		{"unknown", &fakeItem{}, ErrCorruptData},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := SerializeItem(tt.item)
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("SerializeItem() = %v, want %v", err, tt.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("SerializeItem() = %v, want nil", err)
			}
			if len(b) == 0 {
				t.Fatalf("SerializeItem(): empty output")
			}
			var s serializedItem
			if err := json.Unmarshal(b, &s); err != nil {
				t.Fatalf("SerializeItem(): not valid JSON: %v", err)
			}
			if s.ID != tt.item.ID() || s.OwnerID != tt.item.OwnerID() || s.Type != string(tt.item.Type()) {
				t.Fatalf("SerializeItem(): core fields mismatch (id=%s owner=%s type=%s)", s.ID, s.OwnerID, s.Type)
			}
		})
	}
}

// TestDeserializeItem checks that a serialized document is reconstructed
// correctly and that invalid documents fail with ErrCorruptData.
func TestDeserializeItem(t *testing.T) {
	t.Helper()
	t.Run("roundtrip", func(t *testing.T) {
		original := newCredential(t, "login", "password", "owner")
		b, err := SerializeItem(original)
		if err != nil {
			t.Fatalf("SerializeItem(): %v", err)
		}
		got, err := DeserializeItem(b)
		if err != nil {
			t.Fatalf("DeserializeItem(): %v", err)
		}
		cred, ok := got.(*data.Credential)
		if !ok {
			t.Fatalf("DeserializeItem(): unexpected type %T", got)
		}
		if cred.Login != "login" || cred.Password != "password" || got.OwnerID() != "owner" || got.Version() != 1 {
			t.Fatalf("DeserializeItem(): fields mismatch (login=%q password=%q owner=%s version=%d)", cred.Login, cred.Password, got.OwnerID(), got.Version())
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		if _, err := DeserializeItem([]byte("not-json")); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("DeserializeItem() = %v, want ErrCorruptData", err)
		}
	})

	t.Run("unknown type", func(t *testing.T) {
		// A valid document whose type is not supported.
		doc := `{"id":"id","owner_id":"owner","type":"bogus","version":1}`
		if _, err := DeserializeItem([]byte(doc)); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("DeserializeItem() = %v, want ErrCorruptData", err)
		}
	})

	t.Run("invalid payload", func(t *testing.T) {
		// A valid document whose payload is not valid JSON.
		doc := `{"id":"id","owner_id":"owner","type":"text","version":1,"payload":{"bad`
		if _, err := DeserializeItem([]byte(doc)); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("DeserializeItem() = %v, want ErrCorruptData", err)
		}
	})
}

// TestEncryptItem_DecryptItem checks the encryption roundtrip and that wrong
// keys or corrupted ciphertexts fail with ErrCorruptData.
func TestEncryptItem_DecryptItem(t *testing.T) {
	t.Helper()
	item := newCredential(t, "login", "password", "owner")

	t.Run("roundtrip", func(t *testing.T) {
		ciphertext, err := EncryptItem(testKey, item)
		if err != nil {
			t.Fatalf("EncryptItem(): %v", err)
		}
		got, err := DecryptItem(testKey, ciphertext)
		if err != nil {
			t.Fatalf("DecryptItem(): %v", err)
		}
		cred, ok := got.(*data.Credential)
		if !ok || cred.Login != "login" || cred.Password != "password" {
			t.Fatalf("DecryptItem(): fields mismatch (%T login=%q password=%q)", got, cred.Login, cred.Password)
		}
	})

	t.Run("wrong key", func(t *testing.T) {
		ciphertext, err := EncryptItem(testKey, item)
		if err != nil {
			t.Fatalf("EncryptItem(): %v", err)
		}
		wrongKey := make([]byte, security.MasterKeyLen)
		wrongKey[0] = 0xff
		if _, err := DecryptItem(wrongKey, ciphertext); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("DecryptItem() = %v, want ErrCorruptData", err)
		}
	})

	t.Run("corrupted ciphertext", func(t *testing.T) {
		if _, err := DecryptItem(testKey, []byte("garbage")); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("DecryptItem() = %v, want ErrCorruptData", err)
		}
	})
}

// TestValidateItem checks the owner validation of an item.
func TestValidateItem(t *testing.T) {
	t.Helper()
	tests := []struct {
		name      string
		item      data.Item
		ownerID   string
		wantError error
	}{
		{"nil item", nil, "owner", ErrCorruptData},
		{"wrong owner", newCredential(t, "login", "password", "owner"), "other", ErrNotOwner},
		{"correct owner", newCredential(t, "login", "password", "owner"), "owner", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateItem(tt.item, tt.ownerID)
			if tt.wantError == nil {
				if err != nil {
					t.Fatalf("ValidateItem() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("ValidateItem() = %v, want %v", err, tt.wantError)
			}
		})
	}
}
