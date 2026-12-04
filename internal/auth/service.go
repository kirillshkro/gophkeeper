package auth

import (
	"log/slog"
	"sync"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// defaultTokenTTL is the lifetime of the issued bearer tokens.
const defaultTokenTTL = time.Hour

// AuthService authenticates GophKeeper users.
//
// It verifies login/password credentials, issues bearer tokens, validates
// the tokens taken from the "Authorization: Bearer <token>" header and
// revokes them. It identifies the current user of a request; it never checks
// the user's access to data (that is the authz package).
type AuthService interface {
	// Verify checks the login/password pair against the stored user and
	// returns nil on success.
	//
	// It returns ErrInvalidCredentials on a password mismatch,
	// ErrUserNotFound when there is no such login, ErrUserInactive when the
	// account is blocked or deleted, and ErrTooManyAttempts when the rate
	// limit of failed attempts is exceeded.
	Verify(login, password string) error
	// IssueToken issues a new bearer token for the given owner and returns
	// it signed and with the validity deadline (the token TTL).
	IssueToken(ownerID string) (Token, error)
	// Validate validates the bearer token and returns the owner user.
	//
	// token is the raw value of the Authorization header ("Bearer
	// <token>") or the token itself. The returned user has the sensitive
	// fields (password hash) cleared. It returns ErrAuthRequired when the
	// header is missing or malformed, ErrTokenExpired when the token is
	// expired, ErrTokenInvalid when the signature does not match or the
	// token is revoked, and the user package errors when the owner is
	// absent or inactive.
	Validate(token string) (user.User, error)
	// Revoke invalidates the token with the given id (the wire token string)
	// and, with it, all tokens of its owner — the logout, the password
	// change and the account block semantics. It returns ErrTokenNotFound
	// when the token id was never issued.
	Revoke(tokenID string) error
	// ResetRateLimit clears the failed-attempt counter for the login. It is
	// called after a successful login or a password change.
	ResetRateLimit(login string)
}

// service is the default in-process implementation of AuthService.
//
// All mutable state (issued tokens, revoked owners, rate limits) is guarded
// by the mutex; no two locks are ever held simultaneously.
type service struct {
	users       user.UserService
	log         *slog.Logger
	now         func() time.Time
	signKey     []byte
	tokenTTL    time.Duration
	maxAttempts int
	window      time.Duration
	mu          sync.RWMutex
	issued      map[string]string
	revoked     map[string]struct{}
	limiter     *rateLimiter
}

// NewService returns a service that verifies credentials via the user service
// and signs tokens with an HMAC-SHA256 key.
//
// The user service must be provided with WithUserService; the signing key is
// generated randomly (32 bytes) unless provided with WithSignKey; the token
// TTL and the rate-limit limits may be overridden. Options may also override
// the clock and the logger (mainly for tests).
func NewService(opts ...Option) *service {
	s := &service{
		log:         slog.Default(),
		now:         currentUTC,
		tokenTTL:    defaultTokenTTL,
		maxAttempts: defaultMaxAttempts,
		window:      defaultRateLimitWindow,
		issued:      make(map[string]string),
		revoked:     make(map[string]struct{}),
	}
	for _, o := range opts {
		o(s)
	}
	if s.signKey == nil {
		key, err := security.GenerateMasterKey()
		if err != nil {
			s.log.Error("generate signing key", "error", err)
		} else {
			s.signKey = key
		}
	}
	s.limiter = newRateLimiter(s.maxAttempts, s.window, s.now)
	return s
}
