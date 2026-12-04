package auth

import (
	"strings"

	"github.com/kirillshkro/gophkeeper/internal/security"
)

// Verify implements AuthService.
//
// It trims the login, checks the rate limit, looks up the user and verifies
// the password. Every failed attempt is counted; a successful login resets
// the counter.
func (s *service) Verify(login, password string) error {
	login = strings.TrimSpace(login)
	if err := s.limiter.check(login); err != nil {
		return err
	}
	u, err := s.users.GetByLogin(login)
	if err != nil {
		s.limiter.recordFailure(login)
		return err
	}
	if err := security.VerifyPassword(password, u.Hash); err != nil {
		s.limiter.recordFailure(login)
		s.log.Warn("login failed", "login", login)
		return ErrInvalidCredentials
	}
	s.limiter.reset(login)
	s.log.Info("login successful", "login", login)
	return nil
}

// ResetRateLimit implements AuthService.
func (s *service) ResetRateLimit(login string) {
	s.limiter.reset(strings.TrimSpace(login))
}
