// Package api contains unit tests for the HTTP API layer.
//
// The tests drive the real Gin router built by NewServer and use gomock stubs
// for the injected dependencies (auth, user, authz and storage) so that every
// endpoint is exercised in isolation. A shared suite (APISuite) provisions the
// mocks and the server once per test; the per-endpoint test methods live in
// their own files.
package api

import (
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"

	authmocks "github.com/kirillshkro/gophkeeper/internal/auth/mocks"
	authzmocks "github.com/kirillshkro/gophkeeper/internal/authz/mocks"
	"github.com/kirillshkro/gophkeeper/internal/config"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/storage"
	storagemocks "github.com/kirillshkro/gophkeeper/internal/storage/mocks"
	"github.com/kirillshkro/gophkeeper/internal/user"
	usermocks "github.com/kirillshkro/gophkeeper/internal/user/mocks"
)

// testOwnerID is the owner identifier used by every API test fixture.
const testOwnerID = "owner-1"

// testToken is the bearer token used by every authenticated API test.
const testToken = "test-token"

// testNow is the timestamp used by every data item fixture.
var testNow = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// testUser is the authenticated user used by every API test fixture.
var testUser = user.User{ID: testOwnerID, Login: "alice", Status: user.StatusActive}

// APISuite is a testify suite for the API handlers.
//
// Every test runs against a fresh server (built with NewServer) wired with
// gomock stubs, guaranteeing full isolation between tests.
type APISuite struct {
	suite.Suite

	ctrl    *gomock.Controller
	auth    *authmocks.MockAuthService
	user    *usermocks.MockUserService
	authz   *authzmocks.MockAuthz
	storage *storagemocks.MockStorage
	server  *Server
}

// SetupTest builds fresh mocks and a server wired with them before every test.
func (s *APISuite) SetupTest() {
	s.ctrl = gomock.NewController(s.T())
	s.auth = authmocks.NewMockAuthService(s.ctrl)
	s.user = usermocks.NewMockUserService(s.ctrl)
	s.authz = authzmocks.NewMockAuthz(s.ctrl)
	s.storage = storagemocks.NewMockStorage(s.ctrl)
	s.server = NewServer(
		&config.ServerConfig{ListenAddr: ":0"},
		WithAuth(s.auth),
		WithUser(s.user),
		WithAuthz(s.authz),
		WithStorageFactory(func(ownerID string) (storage.Storage, error) {
			return s.storage, nil
		}),
		WithLogger(slog.New(slog.DiscardHandler)),
	)
}

// TearDownTest finishes the gomock controller, failing the test when an
// expectation was not met or a call was unexpected.
func (s *APISuite) TearDownTest() {
	s.ctrl.Finish()
}

// TestAPI runs the API suite via the standard go test entry point.
func TestAPI(t *testing.T) {
	suite.Run(t, &APISuite{})
}

// do performs an HTTP request against the server's router and returns the
// response status code and body. When token is non-empty it is sent in the
// Authorization header; the auth mock must be configured to validate it.
func (s *APISuite) do(method, path, body, token string) (int, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	s.server.router.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

// newText builds a text item with the given content, ID, owner, version and
// update time.
func newText(t *testing.T, id, owner, content string, version int, updatedAt time.Time) *data.Text {
	t.Helper()
	item, err := data.NewText(content, data.Metadata{})
	if err != nil {
		t.Fatal(err)
	}
	text := item.(*data.Text)
	text.SetID(id)
	text.SetOwnerID(owner)
	text.SetVersion(version)
	text.SetUpdatedAt(updatedAt)
	return text
}
