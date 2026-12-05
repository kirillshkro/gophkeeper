// Package api (handlers_data_test.go) unit-tests the data CRUD endpoints and
// the fetch endpoint.
package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/mock/gomock"

	"github.com/kirillshkro/gophkeeper/internal/authz"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
)

// textItemV1 is the JSON wire form of a v1 text item owned by the test owner.
const textItemV1 = `{"type":"text","id":"text-1","owner_id":"owner-1","version":1,"text":{"content":"hello"}}`

// textItemV2 is the JSON wire form of a v2 text item owned by the test owner.
const textItemV2 = `{"type":"text","id":"text-1","owner_id":"owner-1","version":2,"text":{"content":"hello updated"}}`

// textItemV1Empty is the JSON wire form of a v1 text item with empty content
// (an invalid payload).
const textItemV1Empty = `{"type":"text","id":"text-1","owner_id":"owner-1","version":1,"text":{"content":""}}`

// doBare registers the handler on a bare router without the auth middleware and
// issues the request, so that the handler's own "no user in context" guard can be
// exercised in isolation. The route path is only matched for dispatch; the
// handler aborts before it reads any path parameter when the user is absent.
func doBare(method, path, body string, handler gin.HandlerFunc) (int, string) {
	router := gin.New()
	switch method {
	case http.MethodGet:
		router.GET(path, handler)
	case http.MethodPost:
		router.POST(path, handler)
	case http.MethodPut:
		router.PUT(path, handler)
	case http.MethodDelete:
		router.DELETE(path, handler)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

// TestHandleListSuccess checks that GET /data returns the owner's items.
func (s *APISuite) TestHandleListSuccess() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionRead).Return(nil)
	item := newText(s.T(), "text-1", testOwnerID, "hello", 1, testNow)
	s.storage.EXPECT().List(testOwnerID).Return([]data.Item{item}, nil)

	code, resp := s.do("GET", "/data", "", testToken)
	s.Require().Equal(http.StatusOK, code)
	var body []protocol.DataResponse
	s.Require().NoError(json.Unmarshal([]byte(resp), &body))
	s.Require().Len(body, 1)
	s.Require().Equal("text-1", body[0].Item.ID())
}

// TestHandleListAuthzDenied checks that a read denial is mapped to 403.
func (s *APISuite) TestHandleListAuthzDenied() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionRead).Return(authz.ErrUnauthorized)

	code, _ := s.do("GET", "/data", "", testToken)
	s.Require().Equal(http.StatusForbidden, code)
}

// TestHandleListStorageError checks that a storage failure while listing is
// mapped to the status of the underlying error.
func (s *APISuite) TestHandleListStorageError() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionRead).Return(nil)
	s.storage.EXPECT().List(testOwnerID).Return(nil, storage.ErrNotFound)

	code, _ := s.do("GET", "/data", "", testToken)
	s.Require().Equal(http.StatusNotFound, code)
}

// TestHandleCreateSuccess checks that POST /data stores the item and returns it
// with 201.
func (s *APISuite) TestHandleCreateSuccess() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Save(gomock.Any()).Return(nil)

	body := `{"action":"create","owner_id":"owner-1","item":` + textItemV1 + `}`
	code, resp := s.do("POST", "/data", body, testToken)
	s.Require().Equal(http.StatusCreated, code)
	var dr protocol.DataResponse
	s.Require().NoError(json.Unmarshal([]byte(resp), &dr))
	s.Require().Equal("text-1", dr.Item.ID())
	s.Require().Equal(1, dr.Item.Version())
}

// TestHandleCreateValidation checks that an item with empty content is rejected
// with 400.
func (s *APISuite) TestHandleCreateValidation() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	body := `{"action":"create","owner_id":"owner-1","item":` + textItemV1Empty + `}`
	code, _ := s.do("POST", "/data", body, testToken)
	s.Require().Equal(http.StatusBadRequest, code)
}

// TestHandleCreateConflict checks that a storage conflict on create is mapped to
// 409.
func (s *APISuite) TestHandleCreateConflict() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Save(gomock.Any()).Return(storage.ErrConflict)

	body := `{"action":"create","owner_id":"owner-1","item":` + textItemV1 + `}`
	code, _ := s.do("POST", "/data", body, testToken)
	s.Require().Equal(http.StatusConflict, code)
}

// TestHandleUpdateSuccess checks that PUT /data/:id updates the item and returns
// it with 200.
func (s *APISuite) TestHandleUpdateSuccess() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Update("text-1", gomock.Any()).Return(nil)

	body := `{"action":"update","owner_id":"owner-1","id":"text-1","version":1,"item":` + textItemV2 + `}`
	code, resp := s.do("PUT", "/data/text-1", body, testToken)
	s.Require().Equal(http.StatusOK, code)
	var dr protocol.DataResponse
	s.Require().NoError(json.Unmarshal([]byte(resp), &dr))
	s.Require().Equal(2, dr.Item.Version())
}

// TestHandleUpdateIDMismatch checks that an update whose payload id differs from
// the path is rejected with 400.
func (s *APISuite) TestHandleUpdateIDMismatch() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	body := `{"action":"update","owner_id":"owner-1","id":"text-1","version":1,"item":` + textItemV2 + `}`
	code, _ := s.do("PUT", "/data/other", body, testToken)
	s.Require().Equal(http.StatusBadRequest, code)
}

// TestHandleUpdateConflict checks that a storage conflict on update is mapped to
// 409.
func (s *APISuite) TestHandleUpdateConflict() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionWrite).Return(nil)
	s.storage.EXPECT().Update("text-1", gomock.Any()).Return(storage.ErrConflict)

	body := `{"action":"update","owner_id":"owner-1","id":"text-1","version":1,"item":` + textItemV2 + `}`
	code, _ := s.do("PUT", "/data/text-1", body, testToken)
	s.Require().Equal(http.StatusConflict, code)
}

// TestHandleDeleteSuccess checks that DELETE /data/:id removes the item and
// returns 204.
func (s *APISuite) TestHandleDeleteSuccess() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionDelete).Return(nil)
	s.storage.EXPECT().Delete("text-1").Return(nil)

	body := `{"action":"delete","owner_id":"owner-1","id":"text-1"}`
	code, _ := s.do("DELETE", "/data/text-1", body, testToken)
	s.Require().Equal(http.StatusNoContent, code)
}

// TestHandleDeleteNotFound checks that deleting an absent item is mapped to 404.
func (s *APISuite) TestHandleDeleteNotFound() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionDelete).Return(nil)
	s.storage.EXPECT().Delete("text-1").Return(storage.ErrNotFound)

	body := `{"action":"delete","owner_id":"owner-1","id":"text-1"}`
	code, _ := s.do("DELETE", "/data/text-1", body, testToken)
	s.Require().Equal(http.StatusNotFound, code)
}

// TestHandleFetchSuccess checks that GET /data/:id returns the item with 200.
func (s *APISuite) TestHandleFetchSuccess() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionRead).Return(nil)
	item := newText(s.T(), "text-1", testOwnerID, "hello", 1, testNow)
	s.storage.EXPECT().Get("text-1").Return(item, nil)

	code, resp := s.do("GET", "/data/text-1", "", testToken)
	s.Require().Equal(http.StatusOK, code)
	var dr protocol.DataResponse
	s.Require().NoError(json.Unmarshal([]byte(resp), &dr))
	s.Require().Equal("text-1", dr.Item.ID())
}

// TestHandleFetchNotFound checks that fetching an absent item is mapped to 404.
func (s *APISuite) TestHandleFetchNotFound() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionRead).Return(nil)
	s.storage.EXPECT().Get("text-1").Return(nil, storage.ErrNotFound)

	code, _ := s.do("GET", "/data/text-1", "", testToken)
	s.Require().Equal(http.StatusNotFound, code)
}

// TestHandleFetchAuthzDenied checks that a read denial is mapped to 403.
func (s *APISuite) TestHandleFetchAuthzDenied() {
	s.auth.EXPECT().Validate(testToken).Return(testUser, nil)
	s.authz.EXPECT().CanAccess(testOwnerID, testOwnerID, authz.ActionRead).Return(authz.ErrNotOwner)

	code, _ := s.do("GET", "/data/text-1", "", testToken)
	s.Require().Equal(http.StatusForbidden, code)
}

// TestHandleFetchAuthRequired checks that the fetch handler rejects the request
// with 401 when no user is present in the context.
func (s *APISuite) TestHandleFetchAuthRequired() {
	code, _ := doBare("GET", "/data/text-1", "", s.server.HandleFetch)
	s.Require().Equal(http.StatusUnauthorized, code)
}

// TestHandleDataAuthRequired checks that the data handler rejects the request
// with 401 when no user is present in the context.
func (s *APISuite) TestHandleDataAuthRequired() {
	code, _ := doBare("GET", "/data", "", s.server.HandleData)
	s.Require().Equal(http.StatusUnauthorized, code)
}
