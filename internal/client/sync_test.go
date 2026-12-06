package client

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/sync"
)

// testChange creates a sync change for the given item.
func testChange(t *testing.T, item data.Item, action protocol.Action, version int) protocol.Change {
	t.Helper()
	return protocol.Change{
		Item:      item,
		Action:    action,
		Version:   version,
		Timestamp: time.Now().UTC(),
	}
}

// TestSync verifies the synchronization: success (the server changes are
// applied to the local storage), conflict, unauthenticated and network
// failure.
func (s *ClientSuite) TestSync() {
	srv := newServerTest(s.T())
	item := testTextItem(s.T(), "synced", testOwnerID)
	srv.syncChanges = []protocol.Change{testChange(s.T(), item, protocol.ActionCreate, 1)}

	// success: the server changes are applied to the local storage.
	c := srv.newTestClient(srv.tokenWire())
	s.Require().NoError(c.Sync())

	got, err := c.storage.Get(item.ID())
	s.NoError(err)
	s.Equal(item.ID(), got.ID())
	s.Equal("synced", got.(*data.Text).Content)

	// the client published its local changes to the server.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	local := testTextItem(s.T(), "local", testOwnerID)
	s.Require().NoError(c.storage.Save(local))
	s.Require().NoError(c.Sync())
	s.Len(srv.recorded, 2)

	var req protocol.SyncRequest
	s.Require().NoError(json.Unmarshal(srv.recorded[0].body, &req))
	s.Len(req.Changes, 1)
	s.Equal(protocol.ActionCreate, req.Changes[0].Action)
	s.Equal(local.ID(), req.Changes[0].Item.ID())
	s.Equal(testOwnerID, req.OwnerID)
	s.Equal(0, req.BaseVersion)

	// conflict: the server answers 409.
	srv = newServerTest(s.T())
	srv.syncStatus = http.StatusConflict
	c = srv.newTestClient(srv.tokenWire())
	err = c.Sync()
	s.Error(err)
	s.True(errors.Is(err, ErrConflict))

	// unauthenticated: no session.
	srv = newServerTest(s.T())
	c = srv.newTestClient("")
	err = c.Sync()
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))
	s.Empty(srv.recorded)

	// network failure: the error is wrapped with ErrNetwork.
	srv = newServerTest(s.T())
	c = srv.newTestClient(srv.tokenWire())
	srv.ts.Close()
	err = c.Sync()
	s.Error(err)
	s.True(errors.Is(err, ErrNetwork))
}

// TestRoundTrip verifies the sync transport: it returns the server response
// and maps the error codes to the client vocabulary.
func (s *ClientSuite) TestRoundTrip() {
	srv := newServerTest(s.T())
	item := testTextItem(s.T(), "synced", testOwnerID)
	srv.syncChanges = []protocol.Change{testChange(s.T(), item, protocol.ActionCreate, 1)}

	// success: the server response is returned.
	c := srv.newTestClient(srv.tokenWire())
	resp, err := c.RoundTrip(&protocol.SyncRequest{OwnerID: testOwnerID, BaseVersion: 0})
	s.NoError(err)
	s.Equal(testOwnerID, resp.OwnerID)
	s.Len(resp.Changes, 1)
	s.Equal(1, resp.NextBaseVersion)

	// conflict: the error is sync.ErrConflict.
	srv = newServerTest(s.T())
	srv.syncStatus = http.StatusConflict
	c = srv.newTestClient(srv.tokenWire())
	_, err = c.RoundTrip(&protocol.SyncRequest{OwnerID: testOwnerID})
	s.Error(err)
	s.True(errors.Is(err, sync.ErrConflict))

	// unauthorized: the error is wrapped with ErrAuthFailed.
	srv = newServerTest(s.T())
	srv.syncStatus = http.StatusUnauthorized
	c = srv.newTestClient(srv.tokenWire())
	_, err = c.RoundTrip(&protocol.SyncRequest{OwnerID: testOwnerID})
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))

	// bad request: the error is sync.ErrSyncFailed.
	srv = newServerTest(s.T())
	srv.syncStatus = http.StatusBadRequest
	c = srv.newTestClient(srv.tokenWire())
	_, err = c.RoundTrip(&protocol.SyncRequest{OwnerID: testOwnerID})
	s.Error(err)
	s.True(errors.Is(err, sync.ErrSyncFailed))

	// unexpected status: the error is wrapped with ErrServer.
	srv = newServerTest(s.T())
	srv.syncStatus = http.StatusInternalServerError
	c = srv.newTestClient(srv.tokenWire())
	_, err = c.RoundTrip(&protocol.SyncRequest{OwnerID: testOwnerID})
	s.Error(err)
	s.True(errors.Is(err, ErrServer))
}