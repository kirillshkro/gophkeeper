package auth

import (
	"fmt"
	"strings"

	"github.com/kirillshkro/gophkeeper/internal/user"
)

// IssueToken implements AuthService.
//
// It creates a token for the owner with the validity deadline now + TTL,
// signs it and registers it so that it can be revoked.
func (s *service) IssueToken(ownerID string) (Token, error) {
	if ownerID == "" {
		return Token{}, ErrInvalidOwnerID
	}
	t := Token{
		OwnerID: ownerID,
		Expiry:  s.now().Add(s.tokenTTL),
	}
	t, err := t.sign(s.signKey)
	if err != nil {
		return Token{}, fmt.Errorf("issue token: %w", err)
	}
	wire, err := t.MarshalToken()
	if err != nil {
		return Token{}, fmt.Errorf("issue token: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.issued[wire] = ownerID
	s.log.Info("token issued", "owner_id", ownerID, "expiry", t.Expiry)
	return t, nil
}

// Validate implements AuthService.
//
// It extracts the token from the header, verifies the signature and the
// expiry, checks the revocation state and returns the owner user with the
// sensitive fields cleared.
func (s *service) Validate(token string) (user.User, error) {
	wire, err := extractToken(token)
	if err != nil {
		return user.User{}, err
	}
	t, err := UnmarshalToken(wire)
	if err != nil {
		return user.User{}, err
	}
	if err := t.verifySignature(s.signKey); err != nil {
		return user.User{}, err
	}
	if !t.Expiry.After(s.now()) {
		return user.User{}, ErrTokenExpired
	}
	if err := s.isRevoked(wire); err != nil {
		return user.User{}, err
	}
	u, err := s.users.GetByID(t.OwnerID)
	if err != nil {
		return user.User{}, err
	}
	// The password hash must never leave the service.
	u.Hash = ""
	u.NewPassword = ""
	return u, nil
}

// Revoke implements AuthService.
//
// It invalidates the token with the given id (the wire token string) and all
// tokens of its owner.
func (s *service) Revoke(tokenID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ownerID, ok := s.issued[tokenID]
	if !ok {
		return ErrTokenNotFound
	}
	s.revoked[ownerID] = struct{}{}
	s.log.Info("token revoked", "owner_id", ownerID)
	return nil
}

// isRevoked reports whether the token (by its wire form) or its owner is
// revoked. It returns ErrTokenInvalid when the token was never issued.
func (s *service) isRevoked(wire string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ownerID, ok := s.issued[wire]
	if !ok {
		return ErrTokenInvalid
	}
	if _, revoked := s.revoked[ownerID]; revoked {
		return ErrTokenInvalid
	}
	return nil
}

// extractToken extracts the token from the raw value of the Authorization
// header.
//
// The expected form is "Bearer <token>" (RFC 6750; the scheme is matched
// case-insensitively). A bare token (the JSON object) is also accepted. It
// returns ErrAuthRequired when the header is empty, uses a different scheme,
// or the token part is missing or contains whitespace.
func extractToken(token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", ErrAuthRequired
	}
	parts := strings.SplitN(token, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		t := strings.TrimSpace(parts[1])
		if t == "" || strings.ContainsAny(t, " \t\n\r") {
			return "", ErrAuthRequired
		}
		return t, nil
	}
	if strings.HasPrefix(token, "{") {
		return token, nil
	}
	return "", ErrAuthRequired
}
