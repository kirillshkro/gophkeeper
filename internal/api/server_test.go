// Package api (server_test.go) unit-tests the server construction, route
// registration and the serve/shutdown lifecycle.
package api

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/config"
	"github.com/kirillshkro/gophkeeper/internal/storage"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// TestNewServerWiresDependencies checks that the injected dependencies are used
// by the server and that the router and logger are initialized.
func (s *APISuite) TestNewServerWiresDependencies() {
	s.Require().Equal(s.auth, s.server.auth)
	s.Require().Equal(s.user, s.server.user)
	s.Require().Equal(s.authz, s.server.authz)
	s.Require().NotNil(s.server.newStorage)
	s.Require().NotNil(s.server.router)
	s.Require().NotNil(s.server.log)
}

// TestNewServerUsesDefaults checks that a server built without any option is
// usable: every missing dependency is filled in with a production default.
func TestNewServerUsesDefaults(t *testing.T) {
	server := NewServer(&config.ServerConfig{ListenAddr: ":0"})
	require.NotNil(t, server.user)
	require.NotNil(t, server.auth)
	require.NotNil(t, server.authz)
	require.NotNil(t, server.newStorage)
	require.NotNil(t, server.router)
}

// TestNewServerRegistersAllRoutes checks that every endpoint is registered on
// the router (each route answers with a non-404 status).
func (s *APISuite) TestNewServerRegistersAllRoutes() {
	s.auth.EXPECT().Validate(gomock.Any()).Return(user.User{}, auth.ErrAuthRequired).AnyTimes()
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
		code, _ := s.do(r.method, r.path, "", "")
		s.Require().NotEqual(http.StatusNotFound, code, "route %s %s should be registered", r.method, r.path)
	}
}

// freePort returns an unused localhost port by binding, reading and closing a
// listener.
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

// TestServeAndShutdown checks that a server that has not been served shuts down
// cleanly, and that a running server is stopped gracefully and reports no error.
func TestServeAndShutdown(t *testing.T) {
	// Shutdown on a server that has not started returns nil.
	standalone := NewServer(&config.ServerConfig{ListenAddr: ":0"},
		WithStorageFactory(func(string) (storage.Storage, error) { return nil, nil }),
		WithLogger(slog.New(slog.DiscardHandler)),
	)
	require.NoError(t, standalone.Shutdown(context.Background()))

	// Start the server on a free port, wait for it to accept connections, then
	// shut it down gracefully.
	addr := freePort(t)
	server := NewServer(&config.ServerConfig{ListenAddr: addr},
		WithStorageFactory(func(string) (storage.Storage, error) { return nil, nil }),
		WithLogger(slog.New(slog.DiscardHandler)),
	)
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve() }()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			require.NoError(t, conn.Close())
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.NoError(t, server.Shutdown(context.Background()))
	require.NoError(t, <-errCh)
}
