// Package format — tests for the type-specific payload handling
// (SerializePayload, CoreOf and UnmarshalPayload).
package format

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/kirillshkro/gophkeeper/internal/data"
)

// TestSerializePayload checks that the payload of every concrete type is
// serialized correctly and that an unknown type fails with ErrCorruptData.
func TestSerializePayload(t *testing.T) {
	t.Helper()
	tests := []struct {
		name      string
		item      data.Item
		wantError error
	}{
		{"credential", newCredential(t, "login", "password", "owner"), nil},
		{"text", newText(t, "hello", "owner"), nil},
		{"binary", newBinary(t, []byte{0x01, 0x02}, "owner"), nil},
		{"card", newCard(t, "4111111111111111", "12/28", "123", "John Doe", "owner"), nil},
		{"unknown", &fakeItem{}, ErrCorruptData},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := SerializePayload(tt.item)
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("SerializePayload() = %v, want %v", err, tt.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("SerializePayload() = %v, want nil", err)
			}
			if len(raw) == 0 {
				t.Fatalf("SerializePayload(): empty output")
			}
		})
	}
}

// TestCoreOf checks that the ItemCore is returned for every concrete type
// and nil for an unknown type.
func TestCoreOf(t *testing.T) {
	t.Helper()
	tests := []struct {
		name string
		item data.Item
		want bool
	}{
		{"credential", newCredential(t, "login", "password", "owner"), true},
		{"text", newText(t, "hello", "owner"), true},
		{"binary", newBinary(t, []byte{0x01}, "owner"), true},
		{"card", newCard(t, "4111111111111111", "12/28", "123", "John Doe", "owner"), true},
		{"unknown", &fakeItem{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core := CoreOf(tt.item)
			if tt.want && core == nil {
				t.Fatalf("CoreOf() = nil, want non-nil")
			}
			if !tt.want && core != nil {
				t.Fatalf("CoreOf() = %v, want nil", core)
			}
		})
	}
}

// TestUnmarshalPayload checks that the type-specific fields are filled from
// the payload and that invalid payloads fail with ErrCorruptData.
func TestUnmarshalPayload(t *testing.T) {
	t.Helper()
	t.Run("empty payload", func(t *testing.T) {
		item := newText(t, "hello", "owner")
		if err := UnmarshalPayload(item, nil); err != nil {
			t.Fatalf("UnmarshalPayload() = %v, want nil", err)
		}
	})

	t.Run("credential", func(t *testing.T) {
		item := newCredential(t, "old", "old", "owner")
		raw, err := SerializePayload(item)
		if err != nil {
			t.Fatalf("SerializePayload(): %v", err)
		}
		other := newCredential(t, "new", "new", "owner")
		if err := UnmarshalPayload(other, raw); err != nil {
			t.Fatalf("UnmarshalPayload() = %v, want nil", err)
		}
		if other.Login != "old" || other.Password != "old" {
			t.Fatalf("UnmarshalPayload(): fields mismatch (login=%q password=%q)", other.Login, other.Password)
		}
	})

	t.Run("binary", func(t *testing.T) {
		item := newBinary(t, []byte{0x01, 0x02, 0x03}, "owner")
		raw, err := SerializePayload(item)
		if err != nil {
			t.Fatalf("SerializePayload(): %v", err)
		}
		other := newBinary(t, []byte{0x00}, "owner")
		if err := UnmarshalPayload(other, raw); err != nil {
			t.Fatalf("UnmarshalPayload() = %v, want nil", err)
		}
		if len(other.Data) != 3 || other.Data[0] != 0x01 {
			t.Fatalf("UnmarshalPayload(): data mismatch %v", other.Data)
		}
	})

	t.Run("invalid base64", func(t *testing.T) {
		item := newBinary(t, []byte{0x01}, "owner")
		raw := json.RawMessage(`{"data":"!!not-base64!!"}`)
		if err := UnmarshalPayload(item, raw); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("UnmarshalPayload() = %v, want ErrCorruptData", err)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		item := newCredential(t, "login", "password", "owner")
		if err := UnmarshalPayload(item, json.RawMessage("not-json")); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("UnmarshalPayload() = %v, want ErrCorruptData", err)
		}
	})

	t.Run("unknown type", func(t *testing.T) {
		if err := UnmarshalPayload(&fakeItem{}, json.RawMessage(`{}`)); !errors.Is(err, ErrCorruptData) {
			t.Fatalf("UnmarshalPayload() = %v, want ErrCorruptData", err)
		}
	})
}
