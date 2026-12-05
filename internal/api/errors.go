package api

import (
	"errors"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/authz"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// errorResponse is the JSON body returned for failed requests. It carries the
// error message and, when the error is a protocol.FieldError, the offending
// field and the human-readable reason so clients can show a precise message.
type errorResponse struct {
	Error  string `json:"error"`
	Field  string `json:"field,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// errorJSON converts an error into the JSON body sent to the client. It
// extracts the field and reason of a protocol.FieldError via errors.As.
func errorJSON(err error) errorResponse {
	out := errorResponse{Error: err.Error()}
	var fe *protocol.FieldError
	if errors.As(err, &fe) {
		out.Field = fe.Field
		out.Reason = fe.Reason
	}
	return out
}

// statusFor maps a business error to the HTTP status code to return. It covers
// the sentinels of the auth, authz, data, storage, user and protocol packages,
// falling back to 500 for anything else.
func statusFor(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, auth.ErrAuthRequired),
		errors.Is(err, auth.ErrTokenExpired),
		errors.Is(err, auth.ErrTokenInvalid),
		errors.Is(err, auth.ErrTokenNotFound),
		errors.Is(err, auth.ErrInvalidCredentials),
		errors.Is(err, auth.ErrTooManyAttempts),
		errors.Is(err, user.ErrUserNotFound),
		errors.Is(err, user.ErrUserInactive):
		return http.StatusUnauthorized
	case errors.Is(err, authz.ErrUnauthorized),
		errors.Is(err, authz.ErrNotOwner),
		errors.Is(err, authz.ErrInsufficientAccess),
		errors.Is(err, storage.ErrNotOwner):
		return http.StatusForbidden
	case errors.Is(err, storage.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, storage.ErrConflict),
		errors.Is(err, user.ErrLoginTaken):
		return http.StatusConflict
	case errors.Is(err, protocol.ErrInvalidPayload),
		errors.Is(err, data.ErrUnknownType),
		errors.Is(err, data.ErrEmptyData),
		errors.Is(err, data.ErrInvalidField):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
