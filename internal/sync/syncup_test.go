package sync

import (
	"errors"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestSyncUp checks the publishing of the local changes to the server
// (tests-specs section 3.1).
func (s *SyncSuite) TestSyncUp_LocalChangesPresent() {
	t := s.T()
	item := newText(t, "note", testOwnerID, "first", 1, testNow)
	s.saveItem(t, item)

	var req *protocol.SyncRequest
	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			req = r
			return syncResponse(1, nil), nil
		})

	require.NoError(s.T(), SyncUp(s.client))

	require.NotNil(s.T(), req)
	require.Equal(s.T(), testOwnerID, req.OwnerID)
	require.Zero(s.T(), req.BaseVersion)
	require.Len(s.T(), req.Changes, 1)
	require.Equal(s.T(), protocol.ActionCreate, req.Changes[0].Action)
	require.Equal(s.T(), "note", req.Changes[0].Item.ID())
	require.Equal(s.T(), 1, req.Changes[0].Version)
}

// TestSyncUp_NoLocalChanges checks that the client does not contact the
// server when the local storage is unchanged (tests-specs section 3.1.2).
func (s *SyncSuite) TestSyncUp_NoLocalChanges() {
	item := newText(s.T(), "note", testOwnerID, "first", 1, testNow)
	s.saveItem(s.T(), item)
	s.client.lastSynced["note"] = item

	// No expectation for the transport: any call fails the test.
	require.NoError(s.T(), SyncUp(s.client))
}

// TestSyncUp_ServerConflict checks that the conflict returned by the server
// is propagated (tests-specs section 3.1.3).
func (s *SyncSuite) TestSyncUp_ServerConflict() {
	item := newText(s.T(), "note", testOwnerID, "first", 1, testNow)
	s.saveItem(s.T(), item)

	s.transport().EXPECT().RoundTrip(gomock.Any()).Return(
		nil, ErrConflict)

	err := SyncUp(s.client)
	require.Error(s.T(), err)
	require.ErrorIs(s.T(), err, ErrConflict)

	// The local data is not modified.
	changed, err := s.storage.Get("note")
	require.NoError(s.T(), err)
	require.Equal(s.T(), "first", changed.(*data.Text).Content)
	require.Equal(s.T(), 1, changed.Version())
}

// TestSyncUp_NetworkError checks that the network error is propagated and
// that the retry is safe (tests-specs section 3.1.4).
func (s *SyncSuite) TestSyncUp_NetworkError() {
	item := newText(s.T(), "note", testOwnerID, "first", 1, testNow)
	s.saveItem(s.T(), item)

	s.transport().EXPECT().RoundTrip(gomock.Any()).Return(nil, ErrNetwork)
	err := SyncUp(s.client)
	require.Error(s.T(), err)
	require.ErrorIs(s.T(), err, ErrNetwork)

	// The retry after the network is restored is safe: the same delta is
	// sent again and applied.
	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			return syncResponse(1, nil), nil
		})
	require.NoError(s.T(), SyncUp(s.client))
}

// TestSyncUp_StaleVersion checks that the stale version is propagated and
// that the local data is not lost (tests-specs section 3.1.5).
func (s *SyncSuite) TestSyncUp_StaleVersion() {
	item := newText(s.T(), "note", testOwnerID, "first", 1, testNow)
	s.saveItem(s.T(), item)

	s.transport().EXPECT().RoundTrip(gomock.Any()).Return(nil, ErrStaleVersion)

	err := SyncUp(s.client)
	require.Error(s.T(), err)
	require.ErrorIs(s.T(), err, ErrStaleVersion)

	// The local data is not lost.
	changed, err := s.storage.Get("note")
	require.NoError(s.T(), err)
	require.Equal(s.T(), "first", changed.(*data.Text).Content)
}

// TestSyncUp_ForeignOwner checks that the synchronization of the foreign
// owner is rejected and no data is exposed (tests-specs section 3.1.6).
func (s *SyncSuite) TestSyncUp_ForeignOwner() {
	s.client.authz = &denyingAuthz{}

	err := SyncUp(s.client)
	require.Error(s.T(), err)

	// The transport is not contacted: no data leaves the client.
}

// denyingAuthz is an Authz implementation that always denies the access.
type denyingAuthz struct{}

// CanSync implements the Authz interface.
func (d *denyingAuthz) CanSync(userID, ownerID string) error {
	return errors.New("not the owner")
}

// TestSyncUp_IncrementalDelta checks that only the new changes are sent on
// the second synchronization (tests-specs section 3.2.3).
func (s *SyncSuite) TestSyncUp_IncrementalDelta() {
	item := newText(s.T(), "note", testOwnerID, "first", 1, testNow)
	s.saveItem(s.T(), item)

	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			return syncResponse(1, nil), nil
		})
	require.NoError(s.T(), SyncUp(s.client))

	// The owner edits the note locally: the version advances.
	updated := newText(s.T(), "note", testOwnerID, "second", 2, testNow.Add(time.Minute))
	require.NoError(s.T(), s.storage.Delete("note"))
	require.NoError(s.T(), s.storage.Save(updated))

	var req *protocol.SyncRequest
	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			req = r
			return syncResponse(1, nil), nil
		})
	require.NoError(s.T(), SyncUp(s.client))

	require.NotNil(s.T(), req)
	require.Equal(s.T(), 1, req.BaseVersion)
	require.Len(s.T(), req.Changes, 1)
	require.Equal(s.T(), protocol.ActionUpdate, req.Changes[0].Action)
	require.Equal(s.T(), 2, req.Changes[0].Version)
}

// TestSyncUp_SyncsDeletedItem checks that the local deletion is published as
// a delete change (tests-specs section 3.1.1).
func (s *SyncSuite) TestSyncUp_SyncsDeletedItem() {
	item := newText(s.T(), "note", testOwnerID, "first", 1, testNow)
	s.saveItem(s.T(), item)

	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			return syncResponse(1, nil), nil
		})
	require.NoError(s.T(), SyncUp(s.client))

	require.NoError(s.T(), s.storage.Delete("note"))

	var req *protocol.SyncRequest
	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			req = r
			return syncResponse(1, nil), nil
		})
	require.NoError(s.T(), SyncUp(s.client))

	require.NotNil(s.T(), req)
	require.Len(s.T(), req.Changes, 1)
	require.Equal(s.T(), protocol.ActionDelete, req.Changes[0].Action)
	require.Equal(s.T(), "note", req.Changes[0].Item.ID())
}
