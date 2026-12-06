package client

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/config"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// testOwnerID is the owner of the test account served by the mock server.
const testOwnerID = "owner-1"

// serverTest is a minimal GophKeeper server for the client tests.
//
// It serves fixed JSON responses for every endpoint and records the received
// requests so that tests can assert on them.
type serverTest struct {
	// t is the test the server belongs to.
	t *testing.T
	// ts is the HTTP test server.
	ts *httptest.Server

	// registerStatus is the status code of POST /register.
	registerStatus int
	// loginStatus is the status code of POST /auth/login.
	loginStatus int
	// createStatus is the status code of POST /data.
	createStatus int
	// readStatus is the status code of GET /data/<id>.
	readStatus int
	// listStatus is the status code of GET /data.
	listStatus int
	// updateStatus is the status code of PUT /data/<id>.
	updateStatus int
	// deleteStatus is the status code of DELETE /data/<id>.
	deleteStatus int
	// syncStatus is the status code of POST /sync.
	syncStatus int
	// syncChanges are the changes returned by POST /sync.
	syncChanges []protocol.Change
	// item is the item served by the data endpoints.
	item data.Item
	// items are the items served by GET /data.
	items []data.Item
	// requireAuth reports whether the endpoints require the Authorization
	// header.
	requireAuth bool
	// expectedToken is the expected bearer token.
	expectedToken string
	// recorded is the list of the received requests (in order).
	recorded []recordedRequest
}

// recordedRequest is one request received by the mock server.
type recordedRequest struct {
	// method is the HTTP method.
	method string
	// path is the request path.
	path string
	// body is the raw request body.
	body []byte
}

// newServerTest creates a server with the default successful behavior and
// starts it. The server is closed when the test finishes.
func newServerTest(t *testing.T) *serverTest {
	s := &serverTest{
		t:              t,
		registerStatus: http.StatusCreated,
		loginStatus:    http.StatusOK,
		createStatus:   http.StatusCreated,
		readStatus:     http.StatusOK,
		listStatus:     http.StatusOK,
		updateStatus:   http.StatusOK,
		deleteStatus:   http.StatusNoContent,
		syncStatus:     http.StatusOK,
	}
	s.start()
	return s
}

// start wires the endpoints and starts the HTTP server.
func (s *serverTest) start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/register", s.handleRegister)
	mux.HandleFunc("/auth/login", s.handleLogin)
	mux.HandleFunc("/data", s.handleData)
	mux.HandleFunc("/data/", s.handleDataID)
	mux.HandleFunc("/sync", s.handleSync)
	s.ts = httptest.NewServer(mux)
	s.t.Cleanup(s.ts.Close)
}

// authOK reports whether the request carries the expected bearer token.
func (s *serverTest) authOK(r *http.Request) bool {
	if !s.requireAuth {
		return true
	}
	token, err := protocol.ExtractBearer(r.Header.Get("Authorization"))
	return err == nil && token == s.expectedToken
}

// handleRegister serves POST /register.
func (s *serverTest) handleRegister(w http.ResponseWriter, r *http.Request) {
	if !s.authOK(r) {
		s.write(w, http.StatusUnauthorized, map[string]string{"error": "auth required"})
		return
	}
	s.record(r)
	s.write(w, s.registerStatus, protocol.RegisterResponse{Token: s.token()})
}

// handleLogin serves POST /auth/login.
func (s *serverTest) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.authOK(r) {
		s.write(w, http.StatusUnauthorized, map[string]string{"error": "auth required"})
		return
	}
	s.record(r)
	s.write(w, s.loginStatus, protocol.LoginResponse{Token: s.token()})
}

// handleData serves GET /data (list) and POST /data (create).
func (s *serverTest) handleData(w http.ResponseWriter, r *http.Request) {
	if !s.authOK(r) {
		s.write(w, http.StatusUnauthorized, map[string]string{"error": "auth required"})
		return
	}
	s.record(r)
	switch r.Method {
	case http.MethodGet:
		resp := make([]protocol.DataResponse, len(s.items))
		for i, it := range s.items {
			resp[i] = protocol.DataResponse{Item: it}
		}
		s.write(w, s.listStatus, resp)
	case http.MethodPost:
		s.write(w, s.createStatus, protocol.DataResponse{Item: s.item})
	default:
		s.write(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

// handleDataID serves GET/PUT/DELETE /data/<id>.
func (s *serverTest) handleDataID(w http.ResponseWriter, r *http.Request) {
	if !s.authOK(r) {
		s.write(w, http.StatusUnauthorized, map[string]string{"error": "auth required"})
		return
	}
	s.record(r)
	switch r.Method {
	case http.MethodGet:
		s.write(w, s.readStatus, protocol.DataResponse{Item: s.item})
	case http.MethodPut:
		s.write(w, s.updateStatus, map[string]string{})
	case http.MethodDelete:
		s.write(w, s.deleteStatus, nil)
	default:
		s.write(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

// handleSync serves POST /sync.
func (s *serverTest) handleSync(w http.ResponseWriter, r *http.Request) {
	if !s.authOK(r) {
		s.write(w, http.StatusUnauthorized, map[string]string{"error": "auth required"})
		return
	}
	s.record(r)
	if s.syncStatus != http.StatusOK {
		s.write(w, s.syncStatus, map[string]string{"error": "sync failed"})
		return
	}
	s.write(w, http.StatusOK, protocol.SyncResponse{
		OwnerID:         testOwnerID,
		Changes:         s.syncChanges,
		NextBaseVersion: 1,
	})
}

// write writes a JSON response with the given status code. A nil payload
// produces an empty body.
func (s *serverTest) write(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		s.t.Fatalf("write response: %v", err)
	}
}

// record appends the request to the recorded list.
func (s *serverTest) record(r *http.Request) {
	var body []byte
	if r.Body != nil {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			s.t.Fatalf("read request body: %v", err)
		}
		body = b
	}
	s.recorded = append(s.recorded, recordedRequest{method: r.Method, path: r.URL.Path, body: body})
}

// token returns the bearer token of the test account.
func (s *serverTest) token() protocol.Token {
	return protocol.Token{
		OwnerID:   testOwnerID,
		Expiry:    time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC),
		Signature: "test-signature",
	}
}

// tokenWire returns the wire form of the test token.
func (s *serverTest) tokenWire() string {
	b, err := protocol.Marshal(s.token())
	if err != nil {
		s.t.Fatalf("marshal token: %v", err)
	}
	return string(b)
}

// newTestClient creates a client connected to the mock server. When token is
// empty the client is created without a session.
func (s *serverTest) newTestClient(token string) *client {
	cfg := config.DefaultClientConfig()
	cfg.ServerAddr = s.ts.URL
	cfg.StoragePath = s.t.TempDir()
	cfg.Token = token
	c, err := NewClient(&cfg)
	if err != nil {
		s.t.Fatalf("NewClient failed: %v", err)
	}
	return c.(*client)
}