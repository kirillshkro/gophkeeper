package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// ---------------------------------------------------------------------------
// Graceful shutdown.
// ---------------------------------------------------------------------------

// TestServer_Shutdown_ActiveRequest checks that a graceful shutdown waits for
// the active request to complete before the server stops.
func (s *ServerSuite) TestServer_Shutdown_ActiveRequest() {
	cfg := s.testConfig(freePort(s.T()))

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()
	s.waitForServer(cfg.ListenAddr)

	token := s.registerUser(cfg.ListenAddr)

	body := dataCreateBody(token.OwnerID, strings.Repeat("a", 20_000))
	req, err := http.NewRequest(http.MethodPost, "http://"+cfg.ListenAddr+"/data",
		&slowReader{data: []byte(body)})
	s.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+token.Signature)
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = int64(len(body))

	done := make(chan struct{})
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
		}
		close(done)
	}()

	time.Sleep(100 * time.Millisecond) // let the request get in flight
	sigCh <- os.Signal(syscall.SIGTERM)
	<-done
	s.Require().NoError(<-errCh)
}

// TestServer_Shutdown_NoActiveRequests checks that a shutdown without active
// requests stops the server quickly.
func (s *ServerSuite) TestServer_Shutdown_NoActiveRequests() {
	cfg := s.testConfig(freePort(s.T()))

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()
	s.waitForServer(cfg.ListenAddr)

	start := time.Now()
	sigCh <- os.Signal(syscall.SIGTERM)
	s.Require().NoError(<-errCh)
	s.Less(time.Since(start), time.Second)
}

// TestServer_Shutdown_Error checks that shutdownServer returns
// ErrShutdownFailed when the shutdown timeout is exceeded: the in-flight
// request never completes.
func (s *ServerSuite) TestServer_Shutdown_Error() {
	addr := freePort(s.T())
	srv := &http.Server{Addr: addr, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Second) // the request never completes in time
	})}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	s.waitForServer(addr)

	req, err := http.NewRequest(http.MethodGet, "http://"+addr+"/", nil)
	s.Require().NoError(err)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	time.Sleep(100 * time.Millisecond) // let the request get in flight

	orig := shutdownTimeout
	shutdownTimeout = 500 * time.Millisecond
	defer func() { shutdownTimeout = orig }()

	s.ErrorIs(shutdownServer(srv), ErrShutdownFailed)
}

// TestServer_Shutdown_Double checks that the second shutdown of the same
// server is a no-op (idempotent) and does not panic.
func (s *ServerSuite) TestServer_Shutdown_Double() {
	addr := freePort(s.T())
	srv := &http.Server{Addr: addr, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	s.waitForServer(addr)

	s.Require().NoError(shutdownServer(srv))
	s.Require().NoError(shutdownServer(srv))
	s.Require().NoError(waitForServerStop(errCh))
}

// registerUser registers a user on the given address and returns the issued
// bearer token.
func (s *ServerSuite) registerUser(addr string) protocol.Token {
	resp, err := http.Post("http://"+addr+"/register", "application/json",
		strings.NewReader(`{"login":"alice","password":"secret123"}`))
	s.Require().NoError(err)
	s.Equal(http.StatusCreated, resp.StatusCode)
	defer func() { _ = resp.Body.Close() }()

	var respBody struct {
		Token protocol.Token `json:"token"`
	}
	s.Require().NoError(json.NewDecoder(resp.Body).Decode(&respBody))
	return respBody.Token
}

// dataCreateBody returns the JSON payload of a data create request for the
// given owner with the given text content.
func dataCreateBody(ownerID, content string) string {
	return `{"action":"create","owner_id":"` + ownerID + `","item":{"type":"text","owner_id":"` +
		ownerID + `","version":1,"text":{"content":"` + content + `"}}}`
}

// slowReader is an io.Reader that yields the given bytes in small chunks with
// a delay between them, so that the server spends a predictable amount of
// time reading the request body.
type slowReader struct {
	data   []byte
	offset int
}

// Read implements io.Reader.
func (r *slowReader) Read(p []byte) (int, error) {
	if r.offset >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.offset:])
	r.offset += n
	time.Sleep(5 * time.Millisecond)
	return n, nil
}
