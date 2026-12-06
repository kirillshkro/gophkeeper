package main

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
)

// ---------------------------------------------------------------------------
// setupServer() — server assembly.
// ---------------------------------------------------------------------------

// TestServer_SetupServer_ValidConfig checks that setupServer returns a
// working HTTP server with the configured address and no TLS.
func (s *ServerSuite) TestServer_SetupServer_ValidConfig() {
	cfg := s.testConfig(freePort(s.T()))

	srv, err := setupServer(cfg)
	s.Require().NoError(err)
	s.NotNil(srv)
	s.Equal(cfg.ListenAddr, srv.Addr)
	s.Nil(srv.TLSConfig)
}

// TestServer_SetupServer_NilConfig checks that setupServer returns an error
// for a nil configuration.
func (s *ServerSuite) TestServer_SetupServer_NilConfig() {
	_, err := setupServer(nil)
	s.ErrorIs(err, ErrServerStartFailed)
}

// TestServer_SetupServer_InvalidConfig checks that setupServer returns an
// error for an invalid configuration.
func (s *ServerSuite) TestServer_SetupServer_InvalidConfig() {
	cfg := s.testConfig(freePort(s.T()))
	cfg.ListenAddr = ""

	_, err := setupServer(cfg)
	s.ErrorIs(err, ErrServerStartFailed)
}

// TestServer_SetupServer_RoutesRegistered checks that every route of the API
// is registered on the returned server.
func (s *ServerSuite) TestServer_SetupServer_RoutesRegistered() {
	cfg := s.testConfig(freePort(s.T()))
	srv, err := setupServer(cfg)
	s.Require().NoError(err)

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/register"},
		{http.MethodPost, "/auth/login"},
		{http.MethodGet, "/data"},
		{http.MethodPost, "/data"},
		{http.MethodPut, "/data/abc"},
		{http.MethodDelete, "/data/abc"},
		{http.MethodGet, "/data/abc"},
		{http.MethodPost, "/sync"},
	}
	for _, r := range routes {
		req := httptest.NewRequest(r.method, r.path, nil)
		w := httptest.NewRecorder()
		srv.Handler.ServeHTTP(w, req)
		s.NotEqual(http.StatusNotFound, w.Code,
			"route %s %s should be registered", r.method, r.path)
	}
}

// TestServer_SetupServer_TLS checks that setupServer configures TLS with the
// minimum version TLS 1.2 when the certificate and key are set.
func (s *ServerSuite) TestServer_SetupServer_TLS() {
	certPath, keyPath := s.writeTLSFiles(s.T().TempDir())

	cfg := s.testConfig(freePort(s.T()))
	cfg.TLSCert = certPath
	cfg.TLSKey = keyPath

	srv, err := setupServer(cfg)
	s.Require().NoError(err)
	s.NotNil(srv.TLSConfig)
	s.Equal(uint16(tls.VersionTLS12), srv.TLSConfig.MinVersion)
}

// TestServer_SetupServer_TLSCertError checks that setupServer returns an
// error when the TLS certificate cannot be loaded.
func (s *ServerSuite) TestServer_SetupServer_TLSCertError() {
	cfg := s.testConfig(freePort(s.T()))
	cfg.TLSCert = "/nonexistent/cert.pem"
	cfg.TLSKey = "/nonexistent/key.pem"

	_, err := setupServer(cfg)
	s.ErrorIs(err, ErrServerStartFailed)
}

// TestServer_Run_TLSServing checks that the server serves requests over TLS
// and shuts down cleanly on SIGTERM.
func (s *ServerSuite) TestServer_Run_TLSServing() {
	certPath, keyPath := s.writeTLSFiles(s.T().TempDir())

	cfg := s.testConfig(freePort(s.T()))
	cfg.TLSCert = certPath
	cfg.TLSKey = keyPath

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()
	s.waitForServer(cfg.ListenAddr)

	client := &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	resp, err := client.Post("https://"+cfg.ListenAddr+"/register", "application/json",
		strings.NewReader(`{"login":"bob","password":"secret123"}`))
	s.Require().NoError(err)
	s.Equal(http.StatusCreated, resp.StatusCode)
	_ = resp.Body.Close()

	sigCh <- os.Signal(syscall.SIGTERM)
	s.Require().NoError(<-errCh)
}

// TestServer_SetupServer_ServeAndShutdown checks that the server returned by
// setupServer can be served and stopped with Shutdown without leaking.
func (s *ServerSuite) TestServer_SetupServer_ServeAndShutdown() {
	cfg := s.testConfig(freePort(s.T()))
	srv, err := setupServer(cfg)
	s.Require().NoError(err)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	s.waitForServer(cfg.ListenAddr)

	s.Require().NoError(shutdownServer(srv))
	s.Require().NoError(waitForServerStop(errCh))
}
