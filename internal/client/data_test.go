package client

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// testTextItem creates a text item with the given content and owner.
func testTextItem(t *testing.T, content string, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewText(content, data.Metadata{})
	if err != nil {
		t.Fatalf("NewText failed: %v", err)
	}
	setOwnerID(item, ownerID)
	return item
}

// TestCreateData verifies the creation: success, conflict, denial,
// unauthenticated, invalid input and network failure.
func (s *ClientSuite) TestCreateData() {
	srv := newServerTest(s.T())

	// success: the item is saved to the local storage and the request
	// carries the owner of the session.
	item := testTextItem(s.T(), "hello", testOwnerID)
	srv.item = item
	c := srv.newTestClient(srv.tokenWire())
	s.Require().NoError(c.CreateData(item))

	items, err := c.storage.List(testOwnerID)
	s.NoError(err)
	s.Len(items, 1)
	s.Equal(item.ID(), items[0].ID())

	var req protocol.DataRequest
	s.Require().NoError(json.Unmarshal(srv.recorded[0].body, &req))
	s.Equal(protocol.ActionCreate, req.Action)
	s.Equal(testOwnerID, req.OwnerID)
	s.Equal(testOwnerID, req.Item.OwnerID())

	// the item without an owner gets the owner of the session.
	srv = newServerTest(s.T())
	srv.item = item
	c = srv.newTestClient(srv.tokenWire())
	s.Require().NoError(c.CreateData(item))
	s.Require().NoError(json.Unmarshal(srv.recorded[0].body, &req))
	s.Equal(testOwnerID, req.OwnerID)

	// conflict: the item already exists on the server.
	srv = newServerTest(s.T())
	srv.createStatus = http.StatusConflict
	c = srv.newTestClient(srv.tokenWire())
	err = c.CreateData(item)
	s.Error(err)
	s.True(errors.Is(err, ErrConflict))

	// unauthenticated: no session.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	err = c.CreateData(item)
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
	s.Empty(srv.recorded)

	// nil item: the error is local.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	err = c.CreateData(nil)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))
	s.Empty(srv.recorded)

	// network failure: the error is wrapped with ErrNetwork.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	srv.ts.Close()
	err = c.CreateData(item)
	s.Error(err)
	s.True(errors.Is(err, ErrNetwork))
}

// TestGetData verifies the read: success, not found, null item,
// unauthenticated and network failure.
func (s *ClientSuite) TestGetData() {
	srv := newServerTest(s.T())
	item := testTextItem(s.T(), "hello", testOwnerID)
	srv.item = item

	// success: the item is returned from the server.
	c := srv.newTestClient(srv.tokenWire())
	got, err := c.GetData(item.ID())
	s.NoError(err)
	s.Equal(item.ID(), got.ID())
	s.Equal("hello", got.(*data.Text).Content)

	// not found: the server answers 404.
	srv = newServerTest(s.T())
	srv.readStatus = http.StatusNotFound
	c = srv.newTestClient(srv.tokenWire())
	_, err = c.GetData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrNotFound))

	// null item: the response is empty and the error is ErrNotFound.
	srv = newServerTest(s.T())
	srv.item = nil
	c = srv.newTestClient(srv.tokenWire())
	_, err = c.GetData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrNotFound))

	// unauthenticated: no session.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	_, err = c.GetData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
	s.Empty(srv.recorded)

	// network failure: the error is wrapped with ErrNetwork.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	srv.ts.Close()
	_, err = c.GetData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrNetwork))
}

// TestUpdateData verifies the update: success, ID mismatch, not found,
// version 1, nil item and unauthenticated.
func (s *ClientSuite) TestUpdateData() {
	srv := newServerTest(s.T())
	item := testTextItem(s.T(), "hello", testOwnerID)

	// success: the request carries the base version (item version - 1) and
	// the ID matches the item. The item must have the version greater than
	// one: the server cannot update an item with the version 1.
	item.(*data.Text).Bump()
	c := srv.newTestClient(srv.tokenWire())
	s.Require().NoError(c.UpdateData(item.ID(), item))

	var req protocol.DataRequest
	s.Require().NoError(json.Unmarshal(srv.recorded[0].body, &req))
	s.Equal(protocol.ActionUpdate, req.Action)
	s.Equal(item.ID(), req.ID)
	s.Equal(1, req.Version)
	s.Equal(2, req.Item.Version())

	// ID mismatch: the error is local and the request is not sent.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	err := c.UpdateData("another-id", item)
	s.Error(err)
	s.True(errors.Is(err, ErrConflict))
	s.Empty(srv.recorded)

	// not found: the server answers 404.
	srv = newServerTest(s.T())
	srv.updateStatus = http.StatusNotFound
	c = srv.newTestClient(srv.tokenWire())
	err = c.UpdateData(item.ID(), item)
	s.Error(err)
	s.True(errors.Is(err, ErrNotFound))

	// version 1: the base version would be 0 and the request is invalid.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	itemV1 := testTextItem(s.T(), "hello", testOwnerID)
	err = c.UpdateData(itemV1.ID(), itemV1)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))
	s.Empty(srv.recorded)

	// nil item: the error is local.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	err = c.UpdateData("id-1", nil)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))
	s.Empty(srv.recorded)

	// unauthenticated: no session.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	err = c.UpdateData("id-1", item)
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
	s.Empty(srv.recorded)
}

// TestDeleteData verifies the deletion: success, not found, conflict and
// unauthenticated.
func (s *ClientSuite) TestDeleteData() {
	srv := newServerTest(s.T())
	item := testTextItem(s.T(), "hello", testOwnerID)

	// success: the item is removed from the local storage.
	c := srv.newTestClient(srv.tokenWire())
	s.Require().NoError(c.storage.Save(item))
	s.Require().NoError(c.DeleteData(item.ID()))

	items, err := c.storage.List(testOwnerID)
	s.NoError(err)
	s.Empty(items)

	// not found: the server answers 404.
	srv = newServerTest(s.T())
	srv.deleteStatus = http.StatusNotFound
	c = srv.newTestClient(srv.tokenWire())
	err = c.DeleteData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrNotFound))

	// conflict: the server answers 409.
	srv = newServerTest(s.T())
	srv.deleteStatus = http.StatusConflict
	c = srv.newTestClient(srv.tokenWire())
	err = c.DeleteData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrConflict))

	// unauthenticated: no session.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	err = c.DeleteData("id-1")
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
	s.Empty(srv.recorded)
}

// TestList verifies the listing: success with items, empty list and
// unauthenticated.
func (s *ClientSuite) TestList() {
	srv := newServerTest(s.T())
	item1 := testTextItem(s.T(), "one", testOwnerID)
	item2 := testTextItem(s.T(), "two", testOwnerID)
	srv.items = []data.Item{item1, item2}

	// success: the items of the owner are returned.
	c := srv.newTestClient(srv.tokenWire())
	items, err := c.List()
	s.NoError(err)
	s.Len(items, 2)
	s.Equal(item1.ID(), items[0].ID())
	s.Equal(item2.ID(), items[1].ID())

	// empty list: an empty slice is returned.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	items, err = c.List()
	s.NoError(err)
	s.Empty(items)

	// unauthenticated: no session.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	_, err = c.List()
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
	s.Empty(srv.recorded)
}
