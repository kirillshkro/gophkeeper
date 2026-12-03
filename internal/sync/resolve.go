package sync

import (
	"bytes"

	"github.com/kirillshkro/gophkeeper/internal/data"
)

// ResolveConflict resolves the conflict between two versions a and b of the
// same item and returns the merged result.
//
// The resolution is deterministic and reproducible: the same inputs always
// yield the same result (no randomness, no wall-clock dependency). The
// rules are:
//
//   - when the versions are identical (same content and metadata), a is
//     returned as-is (no conflict);
//   - when the item IDs differ, the newer version wins (last write wins);
//   - when one of the versions is empty (an item without content, for
//     example a delete marker), the non-empty one wins;
//   - otherwise, the newer version wins per field: an equal field is kept, a
//     differing field takes the value of the newer version; the metadata is
//     merged as a union and the keys changed by both sides take the value of
//     the newer version;
//   - the recency of a version is determined by UpdatedAt; a tie is broken
//     by the stable key ownerID + itemID (deterministic).
//
// The version of the result is the maximum of the two versions, its
// UpdatedAt is that of the newer version. In the regular synchronization
// flow (every client syncs before editing), the per-field merge preserves
// both changes when the clients changed different fields.
func ResolveConflict(a, b data.Item) data.Item {
	if a == nil || b == nil {
		if a == nil {
			return b
		}
		return a
	}
	if a.ID() != b.ID() {
		win, _ := winnerOf(a, b)
		return win
	}
	if itemsEqual(a, b) {
		return a
	}
	if isEmpty(a) && !isEmpty(b) {
		return b
	}
	if isEmpty(b) && !isEmpty(a) {
		return a
	}
	if isEmpty(a) && isEmpty(b) {
		return a
	}
	return mergeItems(a, b)
}

// winnerOf returns the newer of a and b and the older one: the one with the
// later UpdatedAt, or in case of a tie — the one with the greater stable key
// ownerID + itemID.
func winnerOf(a, b data.Item) (data.Item, data.Item) {
	switch {
	case a.UpdatedAt().After(b.UpdatedAt()):
		return a, b
	case b.UpdatedAt().After(a.UpdatedAt()):
		return b, a
	default:
		if a.OwnerID()+a.ID() >= b.OwnerID()+b.ID() {
			return a, b
		}
		return b, a
	}
}

// mergeItems merges two versions of the same item into a new item of the
// same type as the winner.
func mergeItems(a, b data.Item) data.Item {
	win, lose := winnerOf(a, b)

	out, err := data.Empty(win.Type())
	if err != nil {
		return win
	}
	setCoreFields(out, win, mergedVersion(a, b), mergeMetadata(a, b, win))
	mergeFields(win, lose, out)
	return out
}

// setCoreFields copies the core fields of src (ID, owner, created, updated)
// and the version and metadata of the given values to dest.
func setCoreFields(dest data.Item, src data.Item, version int, meta data.Metadata) {
	switch d := dest.(type) {
	case *data.Text:
		d.SetID(src.ID())
		d.SetOwnerID(src.OwnerID())
		d.SetCreatedAt(src.CreatedAt())
		d.SetUpdatedAt(src.UpdatedAt())
		d.SetVersion(version)
		d.SetMetadata(meta)
	case *data.Credential:
		d.SetID(src.ID())
		d.SetOwnerID(src.OwnerID())
		d.SetCreatedAt(src.CreatedAt())
		d.SetUpdatedAt(src.UpdatedAt())
		d.SetVersion(version)
		d.SetMetadata(meta)
	case *data.Binary:
		d.SetID(src.ID())
		d.SetOwnerID(src.OwnerID())
		d.SetCreatedAt(src.CreatedAt())
		d.SetUpdatedAt(src.UpdatedAt())
		d.SetVersion(version)
		d.SetMetadata(meta)
	case *data.Card:
		d.SetID(src.ID())
		d.SetOwnerID(src.OwnerID())
		d.SetCreatedAt(src.CreatedAt())
		d.SetUpdatedAt(src.UpdatedAt())
		d.SetVersion(version)
		d.SetMetadata(meta)
	}
}

// mergeFields fills out with the merged fields of win and lose: an equal
// field is kept, and a differing field takes the value of the winner. When
// the two versions have different types (an item type change), the winner
// fields are copied as-is.
func mergeFields(win, lose, out data.Item) {
	switch w := win.(type) {
	case *data.Credential:
		l, ok := lose.(*data.Credential)
		outC := out.(*data.Credential)
		if ok {
			outC.Login = pick(w.Login, l.Login)
			outC.Password = pick(w.Password, l.Password)
		} else {
			outC.Login, outC.Password = w.Login, w.Password
		}
	case *data.Text:
		l, ok := lose.(*data.Text)
		outT := out.(*data.Text)
		if ok {
			outT.Content = pick(w.Content, l.Content)
		} else {
			outT.Content = w.Content
		}
	case *data.Binary:
		l, ok := lose.(*data.Binary)
		outB := out.(*data.Binary)
		if ok {
			outB.Data = pickBytes(w.Data, l.Data)
		} else {
			outB.Data = append([]byte(nil), w.Data...)
		}
	case *data.Card:
		l, ok := lose.(*data.Card)
		outCd := out.(*data.Card)
		if ok {
			outCd.Number = pick(w.Number, l.Number)
			outCd.Expiry = pick(w.Expiry, l.Expiry)
			outCd.CVV = pick(w.CVV, l.CVV)
			outCd.Holder = pick(w.Holder, l.Holder)
		} else {
			outCd.Number, outCd.Expiry, outCd.CVV, outCd.Holder =
				w.Number, w.Expiry, w.CVV, w.Holder
		}
	}
}

// pick returns x when x differs from y, otherwise y (the values are equal).
func pick(x, y string) string {
	if x != y {
		return x
	}
	return y
}

// pickBytes returns x when x differs from y, otherwise y (the data are
// equal).
func pickBytes(x, y []byte) []byte {
	if !bytes.Equal(x, y) {
		return x
	}
	return y
}

// mergedVersion returns the maximum of the two versions.
func mergedVersion(a, b data.Item) int {
	if a.Version() > b.Version() {
		return a.Version()
	}
	return b.Version()
}

// mergeMetadata merges the metadata of two versions of the same item: the
// named fields keep the non-empty value (when both are non-empty and differ,
// the winner's value is used), and the OTPs and Extra are merged as a union,
// with the winner's value taking precedence for the conflicting keys.
func mergeMetadata(a, b data.Item, win data.Item) data.Metadata {
	_, lose := winnerOf(a, b)
	ma, mb := win.Metadata(), lose.Metadata()

	m := ma.Clone()
	if ma.Website == "" && mb.Website != "" {
		m.Website = mb.Website
	}
	if ma.Person == "" && mb.Person != "" {
		m.Person = mb.Person
	}
	if ma.Bank == "" && mb.Bank != "" {
		m.Bank = mb.Bank
	}
	for _, code := range mb.OPTs {
		if !contains(m.OPTs, code) {
			m.OPTs = append(m.OPTs, code)
		}
	}
	for k, v := range mb.Extra {
		if _, ok := m.Extra[k]; !ok {
			m.Extra[k] = v
		}
	}
	return m
}

// isEmpty reports whether the item has no content (for example a marker item
// constructed with data.Empty).
func isEmpty(item data.Item) bool {
	if item == nil {
		return true
	}
	switch v := item.(type) {
	case *data.Text:
		return v.Content == ""
	case *data.Credential:
		return v.Login == "" && v.Password == ""
	case *data.Binary:
		return len(v.Data) == 0
	case *data.Card:
		return v.Number == "" && v.Expiry == "" && v.CVV == "" && v.Holder == ""
	default:
		return false
	}
}

// itemsEqual reports whether a and b are the same item: the same ID, type,
// version, metadata and content fields.
func itemsEqual(a, b data.Item) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.ID() != b.ID() || a.Type() != b.Type() || a.Version() != b.Version() {
		return false
	}
	if !metadataEqual(a.Metadata(), b.Metadata()) {
		return false
	}
	switch av := a.(type) {
	case *data.Credential:
		bv, ok := b.(*data.Credential)
		return ok && av.Login == bv.Login && av.Password == bv.Password
	case *data.Text:
		bv, ok := b.(*data.Text)
		return ok && av.Content == bv.Content
	case *data.Binary:
		bv, ok := b.(*data.Binary)
		return ok && bytes.Equal(av.Data, bv.Data)
	case *data.Card:
		bv, ok := b.(*data.Card)
		return ok && av.Number == bv.Number && av.Expiry == bv.Expiry &&
			av.CVV == bv.CVV && av.Holder == bv.Holder
	default:
		return false
	}
}

// metadataEqual reports whether the two metadata values are equal.
func metadataEqual(a, b data.Metadata) bool {
	if a.Website != b.Website || a.Person != b.Person || a.Bank != b.Bank {
		return false
	}
	if len(a.OPTs) != len(b.OPTs) {
		return false
	}
	for i := range a.OPTs {
		if a.OPTs[i] != b.OPTs[i] {
			return false
		}
	}
	if len(a.Extra) != len(b.Extra) {
		return false
	}
	for k, v := range a.Extra {
		if b.Extra[k] != v {
			return false
		}
	}
	return true
}

// contains reports whether the codes slice contains code.
func contains(codes []string, code string) bool {
	for _, c := range codes {
		if c == code {
			return true
		}
	}
	return false
}

