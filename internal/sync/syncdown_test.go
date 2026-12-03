package sync

import (
	"time"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
	"github.com/kirillshkro/gophkeeper/internal/storage/memory"
	"github.com/kirillshkro/gophkeeper/internal/sync/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestSyncDown checks the fetching of the server changes and their
// application to the local storage (tests-specs section 3.2).
func (s *SyncSuite) TestSyncDown_ServerChanges() {
	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			item := newText(s.T(), "note", testOwnerID, "from server", 1, testNow)
			return syncResponse(1, []Change{{
				Item:      item,
				Action:    protocol.ActionCreate,
				Version:   1,
				Timestamp: testNow,
			}}), nil
		})

	changes, err := SyncDown(s.client)
	require.NoError(s.T(), err)
	require.Len(s.T(), changes, 1)

	stored, err := s.storage.Get("note")
	require.NoError(s.T(), err)
	require.Equal(s.T(), "from server", stored.(*data.Text).Content)
	require.Equal(s.T(), 1, stored.Version())
}

// TestSyncDown_NoChanges checks that an empty delta is a no-op
// (tests-specs section 3.2.2).
func (s *SyncSuite) TestSyncDown_NoChanges() {
	s.transport().EXPECT().RoundTrip(gomock.Any()).Return(
		syncResponse(1, nil), nil)

	changes, err := SyncDown(s.client)
	require.NoError(s.T(), err)
	require.Empty(s.T(), changes)

	items, err := s.storage.List(testOwnerID)
	require.NoError(s.T(), err)
	require.Empty(s.T(), items)
}

// TestSyncDown_ChangesInVersionOrder checks that the changes are applied in
// the version order and the latest version wins (tests-specs section 3.2.3).
func (s *SyncSuite) TestSyncDown_ChangesInVersionOrder() {
	// The server sends the changes in the order v2, v1 (out of order).
	v1 := newText(s.T(), "note", testOwnerID, "one", 1, testNow)
	v2 := newText(s.T(), "note", testOwnerID, "two", 2, testNow.Add(time.Minute))
	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			return syncResponse(2, []Change{
				{Item: v2, Action: protocol.ActionCreate, Version: 2, Timestamp: testNow.Add(time.Minute)},
				{Item: v1, Action: protocol.ActionCreate, Version: 1, Timestamp: testNow},
			}), nil
		})

	_, err := SyncDown(s.client)
	require.NoError(s.T(), err)

	stored, err := s.storage.Get("note")
	require.NoError(s.T(), err)
	// The latest version must win, whatever the server order was.
	require.Equal(s.T(), "two", stored.(*data.Text).Content)
	require.Equal(s.T(), 2, stored.Version())
}

// TestSyncDown_PartialFailureRollback checks that a failed application
// restores the previous state (tests-specs section 3.2.4).
func (s *SyncSuite) TestSyncDown_PartialFailureRollback() {
	existing := newText(s.T(), "existing", testOwnerID, "keep", 1, testNow)
	s.saveItem(s.T(), existing)

	// The storage wrapper fails on the second Save to simulate a partial
	// write failure.
	storage := &failingStorage{Memory: s.storage, failOn: 2}

	ctrl := gomock.NewController(s.T())
	s.T().Cleanup(ctrl.Finish)
	transport := mocks.NewMockTransport(ctrl)
	authz := mocks.NewMockAuthz(ctrl)
	authz.EXPECT().CanSync(testUserID, testOwnerID).Return(nil).AnyTimes()
	transport.EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			a := newText(s.T(), "a", testOwnerID, "A", 1, testNow)
			b := newText(s.T(), "b", testOwnerID, "B", 1, testNow)
			return syncResponse(1, []Change{
				{Item: a, Action: protocol.ActionCreate, Version: 1, Timestamp: testNow},
				{Item: b, Action: protocol.ActionCreate, Version: 1, Timestamp: testNow},
			}), nil
		})

	client, err := NewClient(testOwnerID, testUserID,
		WithStorage(storage),
		WithTransport(transport),
		WithAuthz(authz),
	)
	s.Require().NoError(err)

	_, err = SyncDown(client)
	s.Require().Error(err)
	require.ErrorIs(s.T(), err, ErrSyncFailed)

	// The rolled-back item is absent; the previous state is intact.
	_, err = storage.Get("a")
	s.Require().Error(err)
	stored, err := storage.Get("existing")
	s.Require().NoError(err)
	require.Equal(s.T(), "keep", stored.(*data.Text).Content)
}

// failingStorage is a storage wrapper that fails the Save call with the given
// one-based ordinal, to simulate a partial write failure. All other calls are
// delegated to the wrapped storage.
type failingStorage struct {
	*memory.Memory
	failOn int
	saves  int
}

// Save stores the item. It returns format.ErrConflict when the call ordinal
// matches failOn.
func (f *failingStorage) Save(item data.Item) error {
	f.saves++
	if f.failOn > 0 && f.saves == f.failOn {
		return format.ErrConflict
	}
	return f.Memory.Save(item)
}

// TestSyncDown_NetworkError checks that the network error is propagated and
// the local data is unchanged (tests-specs section 3.2.5).
func (s *SyncSuite) TestSyncDown_NetworkError() {
	existing := newText(s.T(), "note", testOwnerID, "first", 1, testNow)
	s.saveItem(s.T(), existing)

	s.transport().EXPECT().RoundTrip(gomock.Any()).Return(nil, ErrNetwork)

	_, err := SyncDown(s.client)
	require.Error(s.T(), err)
	require.ErrorIs(s.T(), err, ErrNetwork)

	stored, err := s.storage.Get("note")
	require.NoError(s.T(), err)
	require.Equal(s.T(), "first", stored.(*data.Text).Content)
}

// TestSyncDown_ForeignOwner checks that the synchronization of the foreign
// owner is rejected (tests-specs section 3.2.6).
func (s *SyncSuite) TestSyncDown_ForeignOwner() {
	s.client.authz = &denyingAuthz{}

	_, err := SyncDown(s.client)
	require.Error(s.T(), err)
}

// TestSyncDown_AppliesConflictResolution checks that a server change with a
// higher version replaces the local one (tests-specs section 3.3.2).
func (s *SyncSuite) TestSyncDown_AppliesConflictResolution() {
	local := newText(s.T(), "note", testOwnerID, "local", 1, testNow)
	s.saveItem(s.T(), local)

	server := newText(s.T(), "note", testOwnerID, "server", 2, testNow.Add(time.Minute))
	s.transport().EXPECT().RoundTrip(gomock.Any()).DoAndReturn(
		func(r *protocol.SyncRequest) (*protocol.SyncResponse, error) {
			return syncResponse(2, []Change{
				{Item: server, Action: protocol.ActionUpdate, Version: 2, Timestamp: testNow.Add(time.Minute)},
			}), nil
		})

	_, err := SyncDown(s.client)
	require.NoError(s.T(), err)

	stored, err := s.storage.Get("note")
	require.NoError(s.T(), err)
	require.Equal(s.T(), "server", stored.(*data.Text).Content)
	require.Equal(s.T(), 2, stored.Version())
}
