package auth

import (
	"errors"

	"github.com/kirillshkro/gophkeeper/internal/user"
)

// ErrAuthRequired is returned when a request does not carry a valid
// "Authorization: Bearer <token>" header: the header is missing, uses a
// different scheme, or is malformed.
var ErrAuthRequired = errors.New("authentication required")

// ErrInvalidCredentials is returned when the login/password pair does not
// match the stored user's credentials.
var ErrInvalidCredentials = errors.New("invalid credentials")

// ErrTokenExpired is returned when the bearer token's validity deadline has
// passed.
var ErrTokenExpired = errors.New("token expired")

// ErrTokenInvalid is returned when the bearer token is malformed, its
// signature does not match, or it has been revoked.
var ErrTokenInvalid = errors.New("invalid token")

// ErrTokenNotFound is returned when the given token id is unknown to the
// server (the token was never issued).
var ErrTokenNotFound = errors.New("token not found")

// ErrTooManyAttempts is returned when the number of failed login attempts
// for a login exceeds the configured limit within the rate-limit window.
// Further Verify calls are rejected with this error until the counter is
// reset — by a successful login, by ResetRateLimit, or by the window
// passing.
var ErrTooManyAttempts = errors.New("too many attempts")

// ErrInvalidOwnerID is returned when a token is issued for an empty owner id.
var ErrInvalidOwnerID = errors.New("invalid owner id")

// ErrUserNotFound is an alias for user.ErrUserNotFound, exposed so that
// callers of the auth package can match it with errors.Is without importing
// the user package.
var ErrUserNotFound = user.ErrUserNotFound

// ErrUserInactive is an alias for user.ErrUserInactive: the account is not in
// the Active status (blocked or deleted) and therefore cannot authenticate.
var ErrUserInactive = user.ErrUserInactive
