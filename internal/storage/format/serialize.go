package format

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/security"
)

// serializedItem is the JSON document of an item: the core fields, the
// metadata and the type-specific payload.
type serializedItem struct {
	ID        string          `json:"id"`
	OwnerID   string          `json:"owner_id"`
	Type      string          `json:"type"`
	Version   int             `json:"version"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Metadata  data.Metadata   `json:"metadata"`
	Payload   json.RawMessage `json:"payload"`
}

// payload is the type-specific data of the item.
type payload struct {
	Login    string `json:"login,omitempty"`
	Password string `json:"password,omitempty"`
	Content  string `json:"content,omitempty"`
	Data     string `json:"data,omitempty"`
	Number   string `json:"number,omitempty"`
	Expiry   string `json:"expiry,omitempty"`
	CVV      string `json:"cvv,omitempty"`
	Holder   string `json:"holder,omitempty"`
}

// SerializeItem serializes item to a JSON document.
func SerializeItem(item data.Item) ([]byte, error) {
	p, err := serializePayload(item)
	if err != nil {
		return nil, err
	}
	s := serializedItem{
		ID:        item.ID(),
		OwnerID:   item.OwnerID(),
		Type:      string(item.Type()),
		Version:   item.Version(),
		CreatedAt: item.CreatedAt(),
		UpdatedAt: item.UpdatedAt(),
		Metadata:  item.Metadata(),
		Payload:   p,
	}
	return json.Marshal(s)
}

// DeserializeItem reconstructs an item from the JSON document produced by
// SerializeItem. It returns ErrCorruptData when the document is invalid.
func DeserializeItem(plain []byte) (data.Item, error) {
	var s serializedItem
	if err := json.Unmarshal(plain, &s); err != nil {
		return nil, ErrCorruptData
	}
	item, err := data.Empty(data.ItemType(s.Type))
	if err != nil {
		return nil, ErrCorruptData
	}
	core := CoreOf(item)
	core.SetID(s.ID)
	core.SetOwnerID(s.OwnerID)
	core.SetVersion(s.Version)
	core.SetCreatedAt(s.CreatedAt)
	core.SetUpdatedAt(s.UpdatedAt)
	core.SetMetadata(s.Metadata)
	if err := UnmarshalPayload(item, s.Payload); err != nil {
		return nil, ErrCorruptData
	}
	return item, nil
}

// EncryptItem encrypts the serialized item with the master key. The
// returned bytes are the storage representation of the item.
func EncryptItem(key []byte, item data.Item) ([]byte, error) {
	serialized, err := SerializeItem(item)
	if err != nil {
		return nil, err
	}
	return security.Encrypt(serialized, key)
}

// DecryptItem decrypts the item encrypted by EncryptItem and reconstructs
// it. It returns ErrCorruptData when the data cannot be decrypted or is
// invalid.
func DecryptItem(key []byte, ciphertext []byte) (data.Item, error) {
	plain, err := security.Decrypt(ciphertext, key)
	if err != nil {
		return nil, ErrCorruptData
	}
	return DeserializeItem(plain)
}

// ValidateItem checks that item is not nil and that its owner matches
// ownerID. It returns ErrNotOwner when the owners do not match.
func ValidateItem(item data.Item, ownerID string) error {
	if item == nil {
		return fmt.Errorf("%w: item is nil", ErrCorruptData)
	}
	if item.OwnerID() != ownerID {
		return ErrNotOwner
	}
	return nil
}

// SerializePayload returns the JSON payload of the type-specific data of
// the item.
func SerializePayload(item data.Item) (json.RawMessage, error) {
	return serializePayload(item)
}

// CoreOf returns the ItemCore of item.
func CoreOf(item data.Item) *data.ItemCore {
	switch v := item.(type) {
	case *data.Credential:
		return &v.ItemCore
	case *data.Text:
		return &v.ItemCore
	case *data.Binary:
		return &v.ItemCore
	case *data.Card:
		return &v.ItemCore
	default:
		return nil
	}
}

// serializePayload returns the JSON payload of the type-specific data of the
// item.
func serializePayload(item data.Item) (json.RawMessage, error) {
	switch v := item.(type) {
	case *data.Credential:
		return json.Marshal(payload{Login: v.Login, Password: v.Password})
	case *data.Text:
		return json.Marshal(payload{Content: v.Content})
	case *data.Binary:
		return json.Marshal(payload{Data: base64.StdEncoding.EncodeToString(v.Data)})
	case *data.Card:
		return json.Marshal(payload{Number: v.Number, Expiry: v.Expiry, CVV: v.CVV, Holder: v.Holder})
	default:
		return nil, ErrCorruptData
	}
}

// UnmarshalPayload fills the type-specific fields of the item from the
// payload of the serialized document. It returns ErrCorruptData when the
// payload is invalid.
func UnmarshalPayload(item data.Item, raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var p payload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ErrCorruptData
	}
	switch v := item.(type) {
	case *data.Credential:
		v.Login = p.Login
		v.Password = p.Password
	case *data.Text:
		v.Content = p.Content
	case *data.Binary:
		b, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return ErrCorruptData
		}
		v.Data = b
	case *data.Card:
		v.Number = p.Number
		v.Expiry = p.Expiry
		v.CVV = p.CVV
		v.Holder = p.Holder
	default:
		return ErrCorruptData
	}
	return nil
}
