// Package main contains unit tests for the GophKeeper server entry point
// (cmd/server).
//
// The tests drive the real run, setupServer and shutdown code paths with an
// injectable signal channel and the in-memory storage, so the whole server
// lifecycle (start, request handling, graceful shutdown) is exercised without
// any external service.
package main

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/config"
	"github.com/kirillshkro/gophkeeper/internal/security"
)

// ServerSuite is a testify suite for the server entry point.
//
// Every test runs with a fresh configuration and a fresh signal channel,
// guaranteeing full isolation between tests.
type ServerSuite struct {
	suite.Suite
}

// TestServerSuite runs the ServerSuite tests.
func TestServerSuite(t *testing.T) {
	suite.Run(t, &ServerSuite{})
}

// testConfig returns a valid server configuration that listens on the given
// address and uses the in-memory storage.
func (s *ServerSuite) testConfig(addr string) *config.ServerConfig {
	cfg := config.DefaultServerConfig()
	cfg.ListenAddr = addr
	return &cfg
}

// freePort returns an unused localhost port by binding, reading and closing
// a listener.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatalf("close listener: %v", err)
	}
	return addr
}

// waitForServer waits until the server at addr accepts TCP connections.
func (s *ServerSuite) waitForServer(addr string) {
	s.T().Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	s.T().Fatalf("server did not start at %s", addr)
}

// writeINI writes the content to a file in the test temporary directory and
// returns its path.
func (s *ServerSuite) writeINI(content string) string {
	path := filepath.Join(s.T().TempDir(), "config.ini")
	s.Require().NoError(os.WriteFile(path, []byte(content), 0o600))
	return path
}

// writeTLSFiles generates a self-signed certificate, writes it and the key
// to the given directory and returns their paths.
func (s *ServerSuite) writeTLSFiles(dir string) (string, string) {
	cert, err := security.NewSelfSignedCertificate("localhost")
	s.Require().NoError(err)

	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")

	certBlock := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
	s.Require().NoError(os.WriteFile(certPath, certBlock, 0o600))

	keyDER, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	s.Require().NoError(err)
	keyBlock := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	s.Require().NoError(os.WriteFile(keyPath, keyBlock, 0o600))

	return certPath, keyPath
}

// captureLogs installs a text handler that writes to an in-memory buffer as
// the default slog logger, so that the tests can assert on the emitted log
// lines. The returned function restores the previous default logger.
func (s *ServerSuite) captureLogs() (*bytes.Buffer, func()) {
	prev := slog.Default()
	buf := &bytes.Buffer{}
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	return buf, func() { slog.SetDefault(prev) }
}
