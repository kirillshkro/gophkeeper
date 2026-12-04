// Package auth contains unit tests for the authentication service.
//
// The tests use gomock for the user service (internal/user/mocks), the real
// security primitives (Argon2id for password hashes, HMAC-SHA256 for token
// signatures) and an injectable clock, so that token expiry and the
// rate-limit window are deterministic. A slog capture handler verifies that
// secrets never reach the logs.
package auth

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/user"
	"github.com/kirillshkro/gophkeeper/internal/user/mocks"
)

// testTime is the fixed instant used by the test services.
var testTime = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// testSignKey is a fixed, non-secret signing key used in tests only.
var testSignKey = []byte("0123456789abcdef0123456789abcdef")

// slogCaptureHandler captures log records in fully formatted text form so
// tests can assert that secrets never reach the log.
type slogCaptureHandler struct {
	mu      sync.Mutex
	records []string
}

// Enabled reports that the handler processes records at every level.
func (h *slogCaptureHandler) Enabled(_ context.Context, _ slog.Level) bool {
	return true
}

// Handle stores a fully formatted copy of the record.
func (h *slogCaptureHandler) Handle(ctx context.Context, r slog.Record) error {
	var buf bytes.Buffer
	if err := slog.NewTextHandler(&buf, nil).Handle(ctx, r); err != nil {
		return err
	}
	h.mu.Lock()
	h.records = append(h.records, buf.String())
	h.mu.Unlock()
	return nil
}

// WithAttrs ignores attributes.
func (h *slogCaptureHandler) WithAttrs(_ []slog.Attr) slog.Handler {
	return h
}

// WithGroup ignores groups.
func (h *slogCaptureHandler) WithGroup(_ string) slog.Handler {
	return h
}

// contains reports whether any of secrets appears in the captured log output.
func (h *slogCaptureHandler) contains(secrets ...string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, line := range h.records {
		for _, s := range secrets {
			if strings.Contains(line, s) {
				return true
			}
		}
	}
	return false
}

// newAuthService builds an auth service with a mock user service, a mutable
// clock (pointed at by now), a deterministic signing key and a slog capture
// handler.
func newAuthService(ctrl *gomock.Controller, now *time.Time) (*service, *slogCaptureHandler, *mocks.MockUserService) {
	h := &slogCaptureHandler{}
	logger := slog.New(h)
	s := NewService(
		WithSignKey(testSignKey),
		WithClock(func() time.Time { return *now }),
		WithLogger(logger),
	)
	users := mocks.NewMockUserService(ctrl)
	s.users = users
	return s, h, users
}

// newOwner returns an active user with the given login and password hash.
func newOwner(login, password, hash string) user.User {
	return user.User{
		ID:      "owner-id",
		Login:   login,
		Hash:    hash,
		Status:  user.StatusActive,
	}
}

// mustHash hashes password with the real Argon2id function.
func mustHash(t *testing.T, password string) string {
	t.Helper()
	h, err := security.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return h
}
