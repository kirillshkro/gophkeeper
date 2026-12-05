// Package api (handlers_sync_test.go) unit-tests the synchronization endpoint.
package api

import (
	"encoding/json"
	"net/http"

	"go.uber.org/mock/gomock"

	"github.com/kirillshkro/gophkeeper/internal/authz"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
)

// syncCreateChange is a create change for a v1 text item.
const syncCreateChange = `{"action":"create","version":1,"timestamp":"2026-01-01T12:00:00Z","item":` + textItemV1 + `}`

// syncUpdateChange is an update change for a v2 text item.
const syncUpdateChange = `{"action":"update","version":2,"timestamp":"2026-01-01T12:00:00Z","item":` + textItemV2 + `}`

// syncStaleChange is an update change whose item version (1) is lower than the
// stored one (2), so it must be a no-op.
const syncStaleChange = `{"action":"update","version":1,"timestamp":"2026-01-01T12:00:00Z","item":` + textItemV1 + `}`

// syncDeleteChange is a delete change for a v1 text item.
const syncDeleteChange = `{"action":"delete","version":1,"timestamp":"2026-01-01T12:00:00Z","item":` + textItemV1 + `}`

// TestHandleSyncCreate checks that a create change is stored and that the
// response reports the new version as the next base version.
func (s *APISuite) TestHandleSyncCreate() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Save(gomock.Any()).Return(nil)
	item := newText(s.T(), "text-1", testOwnerID, "hello", 1, testNow)
	s.storage.EXPECT().List(testOwnerID).Return([]data.Item{item}, nil)

	body := `{"owner_id":"owner-1","base_version":0,"changes":[` + syncCreateChange + `]}`
	code, raw := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusOK, code)
	var resp protocol.SyncResponse
	s.Require().NoError(json.Unmarshal([]byte(raw), &resp))
	s.Require().Equal(testOwnerID, resp.OwnerID)
	s.Require().Len(resp.Changes, 1)
	s.Require().Equal(protocol.ActionUpdate, resp.Changes[0].Action)
	s.Require().Equal(1, resp.NextBaseVersion)
}

// TestHandleSyncUpdate checks that an update change replaces the stored item and
// that the response reflects the new version.
func (s *APISuite) TestHandleSyncUpdate() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	stored := newText(s.T(), "text-1", testOwnerID, "hello", 1, testNow)
	s.storage.EXPECT().Get("text-1").Return(stored, nil)
	s.storage.EXPECT().Delete("text-1").Return(nil)
	s.storage.EXPECT().Save(gomock.Any()).Return(nil)
	item := newText(s.T(), "text-1", testOwnerID, "hello updated", 2, testNow)
	s.storage.EXPECT().List(testOwnerID).Return([]data.Item{item}, nil)

	body := `{"owner_id":"owner-1","base_version":1,"changes":[` + syncUpdateChange + `]}`
	code, raw := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusOK, code)
	var resp protocol.SyncResponse
	s.Require().NoError(json.Unmarshal([]byte(raw), &resp))
	s.Require().Equal(2, resp.NextBaseVersion)
}

// TestHandleSyncStaleUpdate checks that an update whose version is lower than the
// stored one is a no-op (no delete/save) and the server version is returned.
func (s *APISuite) TestHandleSyncStaleUpdate() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	stored := newText(s.T(), "text-1", testOwnerID, "hello updated", 2, testNow)
	s.storage.EXPECT().Get("text-1").Return(stored, nil)
	item := newText(s.T(), "text-1", testOwnerID, "hello updated", 2, testNow)
	s.storage.EXPECT().List(testOwnerID).Return([]data.Item{item}, nil)

	body := `{"owner_id":"owner-1","base_version":1,"changes":[` + syncStaleChange + `]}`
	code, raw := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusOK, code)
	var resp protocol.SyncResponse
	s.Require().NoError(json.Unmarshal([]byte(raw), &resp))
	s.Require().Equal(2, resp.NextBaseVersion)
}

// TestHandleSyncDelete checks that a delete change removes the item and that the
// response reports no remaining changes and a zero next base version.
func (s *APISuite) TestHandleSyncDelete() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Delete("text-1").Return(nil)
	s.storage.EXPECT().List(testOwnerID).Return([]data.Item{}, nil)

	body := `{"owner_id":"owner-1","base_version":0,"changes":[` + syncDeleteChange + `]}`
	code, raw := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusOK, code)
	var resp protocol.SyncResponse
	s.Require().NoError(json.Unmarshal([]byte(raw), &resp))
	s.Require().Len(resp.Changes, 0)
	s.Require().Equal(0, resp.NextBaseVersion)
}

// TestHandleSyncCreateConflict checks that creating an already-stored item is a
// no-op (no 409) and the server's version is returned in the delta.
func (s *APISuite) TestHandleSyncCreateConflict() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Save(gomock.Any()).Return(storage.ErrConflict)
	item := newText(s.T(), "text-1", testOwnerID, "hello", 1, testNow)
	s.storage.EXPECT().List(testOwnerID).Return([]data.Item{item}, nil)

	body := `{"owner_id":"owner-1","base_version":0,"changes":[` + syncCreateChange + `]}`
	code, raw := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusOK, code)
	var resp protocol.SyncResponse
	s.Require().NoError(json.Unmarshal([]byte(raw), &resp))
	s.Require().Equal(1, resp.NextBaseVersion)
}

// TestHandleSyncDeleteNotFound checks that deleting an absent item is a no-op.
func (s *APISuite) TestHandleSyncDeleteNotFound() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Delete("text-1").Return(storage.ErrNotFound)
	s.storage.EXPECT().List(testOwnerID).Return([]data.Item{}, nil)

	body := `{"owner_id":"owner-1","base_version":0,"changes":[` + syncDeleteChange + `]}`
	code, raw := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusOK, code)
	var resp protocol.SyncResponse
	s.Require().NoError(json.Unmarshal([]byte(raw), &resp))
	s.Require().Equal(0, resp.NextBaseVersion)
}

// TestHandleSyncStorageError checks that a storage error that is not a conflict
// aborts the synchronization with 500.
func (s *APISuite) TestHandleSyncStorageError() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Save(gomock.Any()).Return(storage.ErrStorageFull)

	body := `{"owner_id":"owner-1","base_version":0,"changes":[` + syncCreateChange + `]}`
	code, _ := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusInternalServerError, code)
}

// TestHandleSyncNotOwner checks that publishing changes for another owner is
// mapped to 403.
func (s *APISuite) TestHandleSyncNotOwner() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess("other", testOwnerID, authz.ActionWrite).Return(authz.ErrNotOwner)

	body := `{"owner_id":"other","base_version":0,"changes":[]}`
	code, _ := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusForbidden, code)
}

// TestHandleSyncInvalidPayload checks that a sync request without an owner is
// rejected with 400.
func (s *APISuite) TestHandleSyncInvalidPayload() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)

	body := `{"owner_id":"","base_version":0,"changes":[]}`
	code, _ := s.do("POST", "/sync", body, testToken)
	s.Require().Equal(http.StatusBadRequest, code)
}

// TestHandleSyncAuthRequired checks that the sync handler rejects the request
// with 401 when no user is present in the context.
func (s *APISuite) TestHandleSyncAuthRequired() {
	code, _ := doBare("POST", "/sync", "", s.server.HandleSync)
	s.Require().Equal(http.StatusUnauthorized, code)
}
