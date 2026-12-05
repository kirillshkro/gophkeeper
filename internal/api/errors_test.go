// Package api (errors_test.go) unit-tests the error-to-HTTP mapping.
package api

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/authz"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// TestStatusFor checks the HTTP status mapped to every known business error
// sentinel and to unknown errors.
func TestStatusFor(t *testing.T) {
	tt := []struct {
		name string
		err  error
		want int
	}{
		{"nil error maps to ok", nil, http.StatusOK},
		{"auth required", auth.ErrAuthRequired, http.StatusUnauthorized},
		{"token expired", auth.ErrTokenExpired, http.StatusUnauthorized},
		{"token invalid", auth.ErrTokenInvalid, http.StatusUnauthorized},
		{"token not found", auth.ErrTokenNotFound, http.StatusUnauthorized},
		{"invalid credentials", auth.ErrInvalidCredentials, http.StatusUnauthorized},
		{"too many attempts", auth.ErrTooManyAttempts, http.StatusUnauthorized},
		{"user not found", user.ErrUserNotFound, http.StatusUnauthorized},
		{"user inactive", user.ErrUserInactive, http.StatusUnauthorized},
		{"unauthorized", authz.ErrUnauthorized, http.StatusForbidden},
		{"not owner", authz.ErrNotOwner, http.StatusForbidden},
		{"insufficient access", authz.ErrInsufficientAccess, http.StatusForbidden},
		{"storage not owner", storage.ErrNotOwner, http.StatusForbidden},
		{"not found", storage.ErrNotFound, http.StatusNotFound},
		{"conflict", storage.ErrConflict, http.StatusConflict},
		{"login taken", user.ErrLoginTaken, http.StatusConflict},
		{"invalid payload", protocol.ErrInvalidPayload, http.StatusBadRequest},
		{"unknown type", data.ErrUnknownType, http.StatusBadRequest},
		{"empty data", data.ErrEmptyData, http.StatusBadRequest},
		{"invalid field", data.ErrInvalidField, http.StatusBadRequest},
		{"unknown error", errors.New("boom"), http.StatusInternalServerError},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, statusFor(tc.err))
		})
	}
}

// TestStatusForWrapped checks that a wrapped sentinel is mapped through its
// parent (errors.Is semantics), not by exact identity.
func TestStatusForWrapped(t *testing.T) {
	require.Equal(t, http.StatusNotFound, statusFor(fmt.Errorf("get item: %w", storage.ErrNotFound)))
}

// TestErrorJSON checks that a plain error is mapped to the message only and a
// protocol.FieldError is enriched with the offending field and reason.
func TestErrorJSON(t *testing.T) {
	tt := []struct {
		name string
		err  error
		want errorResponse
	}{
		{
			name: "plain error",
			err:  errors.New("boom"),
			want: errorResponse{Error: "boom"},
		},
		{
			name: "field error",
			err:  &protocol.FieldError{Field: "login", Reason: "must not be empty"},
			want: errorResponse{
				Error:  "invalid payload: login: must not be empty",
				Field:  "login",
				Reason: "must not be empty",
			},
		},
		{
			name: "field error without field",
			err:  &protocol.FieldError{Reason: "must not be nil"},
			want: errorResponse{
				Error:  "invalid payload: must not be nil",
				Reason: "must not be nil",
			},
		},
		{
			name: "wrapped field error",
			err:  fmt.Errorf("bind: %w", &protocol.FieldError{Field: "password", Reason: "too long"}),
			want: errorResponse{
				Error:  "bind: invalid payload: password: too long",
				Field:  "password",
				Reason: "too long",
			},
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, errorJSON(tc.err))
		})
	}
}
