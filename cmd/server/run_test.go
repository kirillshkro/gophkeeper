package main

import (
	"net"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/config"
)

// ---------------------------------------------------------------------------
// run() / runWithSignals() — server start, failures and signal handling.
// ---------------------------------------------------------------------------

// TestServer_Run_ValidConfig checks that run starts the server, serves
// requests and stops cleanly on SIGTERM with a nil error.
func (s *ServerSuite) TestServer_Run_ValidConfig() {
	cfg := s.testConfig(freePort(s.T()))

	logBuf, restore := s.captureLogs()
	defer restore()

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()

	s.waitForServer(cfg.ListenAddr)

	resp, err := http.Post("http://"+cfg.ListenAddr+"/register", "application/json",
		strings.NewReader(`{"login":"alice","password":"secret123"}`))
	s.Require().NoError(err)
	s.Equal(http.StatusCreated, resp.StatusCode)
	_ = resp.Body.Close()

	sigCh <- os.Signal(syscall.SIGTERM)
	s.Require().NoError(<-errCh)

	logs := logBuf.String()
	s.Contains(logs, "server started")
	s.Contains(logs, "server stopped")
	s.NotContains(logs, "secret123") // the password must not leak into the logs
}

// TestServer_Run_SIGINT checks that SIGINT triggers the same graceful
// shutdown as SIGTERM.
func (s *ServerSuite) TestServer_Run_SIGINT() {
	cfg := s.testConfig(freePort(s.T()))

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()

	s.waitForServer(cfg.ListenAddr)

	sigCh <- os.Signal(syscall.SIGINT)
	s.Require().NoError(<-errCh)
}

// TestServer_RunMain checks that runMain loads the configuration from the
// command line arguments and runs the server until a real SIGTERM is
// received by the process.
func (s *ServerSuite) TestServer_RunMain() {
	addr := freePort(s.T())
	origArgs := os.Args
	os.Args = []string{"gophkeeper-server", "-listen_addr", addr}
	defer func() { os.Args = origArgs }()

	errCh := make(chan error, 1)
	go func() { errCh <- runMain() }()
	s.waitForServer(addr)

	s.Require().NoError(syscall.Kill(os.Getpid(), syscall.SIGTERM))
	s.Require().NoError(<-errCh)
}

// TestServer_Run_ConfigLoadFailed checks that runMain returns
// ErrConfigLoadFailed when the configuration file is missing.
func (s *ServerSuite) TestServer_Run_ConfigLoadFailed() {
	_, err := loadConfigWithArgs([]string{"-config", "/nonexistent/config.ini"})
	s.ErrorIs(err, ErrConfigLoadFailed)
}

// TestServer_Run_StorageInitFailed checks that run returns
// ErrServerStartFailed when the storage cannot be initialized.
func (s *ServerSuite) TestServer_Run_StorageInitFailed() {
	cfg := s.testConfig(freePort(s.T()))
	cfg.StorageType = config.StorageSQL
	cfg.StoragePath = "postgres://user:pass@127.0.0.1:1/gophkeeper"

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()

	s.ErrorIs(<-errCh, ErrServerStartFailed)
}

// TestServer_Run_UnknownStorageType checks that run returns
// ErrServerStartFailed for an unknown storage type.
func (s *ServerSuite) TestServer_Run_UnknownStorageType() {
	cfg := s.testConfig(freePort(s.T()))
	cfg.StorageType = "bogus"

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()

	s.ErrorIs(<-errCh, ErrServerStartFailed)
}

// TestServer_Run_StartFailed checks that run returns ErrServerStartFailed
// when the HTTP server cannot listen on the configured address (port in
// use).
func (s *ServerSuite) TestServer_Run_StartFailed() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	s.Require().NoError(err)
	defer func() { _ = l.Close() }()

	cfg := s.testConfig(l.Addr().String())

	sigCh := make(chan os.Signal, 1)
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()

	s.ErrorIs(<-errCh, ErrServerStartFailed)
}

// TestServer_Run_SignalDuringStart checks that a signal delivered before the
// server starts is handled correctly: either a clean shutdown (the server was
// already up by the time the signal was processed) or a shutdown error.
func (s *ServerSuite) TestServer_Run_SignalDuringStart() {
	cfg := s.testConfig(freePort(s.T()))

	orig := shutdownTimeout
	shutdownTimeout = 2 * time.Second
	defer func() { shutdownTimeout = orig }()

	sigCh := make(chan os.Signal, 1)
	sigCh <- os.Signal(syscall.SIGTERM) // the signal is delivered before the start
	errCh := make(chan error, 1)
	go func() { errCh <- runWithSignals(cfg, sigCh) }()

	err := <-errCh
	if err != nil {
		s.ErrorIs(err, ErrShutdownFailed)
	}
}
