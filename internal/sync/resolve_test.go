package sync

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kirillshkro/gophkeeper/internal/data"
)

// TestResolveConflict checks the deterministic conflict resolution
// (tests-specs section 3.4).
func TestResolveConflict_IdenticalContent(t *testing.T) {
	a := newText(t, "note", testOwnerID, "first", 1, testNow)
	a.SetMetadata(data.Metadata{Website: "a.example"})
	b := newText(t, "note", testOwnerID, "first", 1, testNow.Add(time.Minute))
	b.SetMetadata(data.Metadata{Extra: map[string]string{"k": "v"}})

	res := ResolveConflict(a, b)

	// The content is unchanged and the metadata is merged as a union.
	require.Equal(t, "first", res.(*data.Text).Content)
	require.Equal(t, "a.example", res.Metadata().Website)
	require.Equal(t, map[string]string{"k": "v"}, res.Metadata().Extra)
}

// TestResolveConflict_LWW checks that the newer version wins (tests-specs
// section 3.4.2).
func TestResolveConflict_LWW(t *testing.T) {
	a := newText(t, "note", testOwnerID, "old", 1, testNow)
	b := newText(t, "note", testOwnerID, "new", 2, testNow.Add(time.Minute))

	res := ResolveConflict(a, b)

	require.Equal(t, "new", res.(*data.Text).Content)
	require.Equal(t, 2, res.Version())
}

// TestResolveConflict_MergeFields checks that when the clients changed
// different fields both changes are preserved (tests-specs section 3.4.3).
func TestResolveConflict_MergeFields(t *testing.T) {
	// The server changed the password (version 2, earlier timestamp), the
	// client synced and changed the login (version 3, later timestamp).
	server := newCredential(t, "creds", testOwnerID, "base", "pw-new", 2, testNow)
	local := newCredential(t, "creds", testOwnerID, "login-new", "pw-new", 3, testNow.Add(time.Minute))

	res := ResolveConflict(server, local)

	require.Equal(t, "login-new", res.(*data.Credential).Login)
	require.Equal(t, "pw-new", res.(*data.Credential).Password)
	require.Equal(t, 3, res.Version())
}

// TestResolveConflict_EmptyVersion checks that the non-empty version wins
// (tests-specs section 3.4.4).
func TestResolveConflict_EmptyVersion(t *testing.T) {
	empty, err := data.Empty(data.TypeText)
	require.NoError(t, err)
	empty.(*data.Text).SetID("note")
	empty.(*data.Text).SetOwnerID(testOwnerID)
	empty.(*data.Text).SetVersion(1)
	empty.(*data.Text).SetUpdatedAt(testNow)

	filled := newText(t, "note", testOwnerID, "hello", 1, testNow)

	require.Equal(t, filled, ResolveConflict(empty, filled))
	require.Equal(t, filled, ResolveConflict(filled, empty))
}

// TestResolveConflict_SameTimestamp checks the deterministic tie-break by
// the stable key ownerID + itemID (tests-specs section 3.4.5).
func TestResolveConflict_SameTimestamp(t *testing.T) {
	a := newText(t, "a", testOwnerID, "A", 1, testNow)
	b := newText(t, "b", testOwnerID, "B", 1, testNow)

	// The tie is broken by the stable key: "ownerb" > "owner a".
	res := ResolveConflict(a, b)
	require.Equal(t, "B", res.(*data.Text).Content)

	// The resolution is deterministic: the same inputs yield the same
	// result.
	res2 := ResolveConflict(a, b)
	require.True(t, itemsEqual(res, res2))
}

// TestResolveConflict_Binary checks that the binary data is not lost (tests-
// specs section 3.4.6).
func TestResolveConflict_Binary(t *testing.T) {
	a := newBinary(t, "file", testOwnerID, []byte("AAA"), 1, testNow)
	b := newBinary(t, "file", testOwnerID, []byte("BBB"), 2, testNow.Add(time.Minute))

	res := ResolveConflict(a, b)

	require.Equal(t, []byte("BBB"), res.(*data.Binary).Data)
}

// TestResolveConflict_Card checks that the card data is not lost (tests-
// specs section 3.4.6).
func TestResolveConflict_Card(t *testing.T) {
	a := newCard(t, "card", testOwnerID, genCardNumber(t, "411111111111111"), "12/25", "111", "Alice", 1, testNow)
	b := newCard(t, "card", testOwnerID, genCardNumber(t, "550000555555555"), "12/25", "222", "Bob", 2, testNow.Add(time.Minute))

	res := ResolveConflict(a, b)

	require.Equal(t, b.Number, res.(*data.Card).Number)
	require.Equal(t, "12/25", res.(*data.Card).Expiry)
	require.Equal(t, "222", res.(*data.Card).CVV)
	require.Equal(t, "Bob", res.(*data.Card).Holder)
}

// TestResolveConflict_DifferentIDs checks that two items with different IDs
// are resolved by the newer version (tests-specs section 3.4.2).
func TestResolveConflict_DifferentIDs(t *testing.T) {
	a := newText(t, "a", testOwnerID, "A", 1, testNow)
	b := newText(t, "b", testOwnerID, "B", 1, testNow.Add(time.Minute))

	// The newer version wins regardless of the argument order.
	require.Equal(t, b, ResolveConflict(a, b))
	require.Equal(t, b, ResolveConflict(b, a))
}

// TestResolveConflict_Nil checks the handling of the nil argument.
func TestResolveConflict_Nil(t *testing.T) {
	b := newText(t, "note", testOwnerID, "hello", 1, testNow)

	require.Equal(t, b, ResolveConflict(nil, b))
	require.Equal(t, b, ResolveConflict(b, nil))
}
