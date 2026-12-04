package auth

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/security"
)

// Token is the bearer token issued by the server after a successful
// authentication.
//
// The token carries no secrets: it contains only the owner identifier, the
// validity deadline (UTC) and the server signature. The wire form is the JSON
// encoding of the token; the whole wire string is the unique identifier of
// the token and is what Revoke expects as the token id.
type Token struct {
	// OwnerID is the identifier of the account that owns the token.
	OwnerID string `json:"owner_id"`
	// Expiry is the instant (UTC) at which the token stops being valid.
	Expiry time.Time `json:"expiry"`
	// Signature is the server's HMAC-SHA256 signature over the token payload.
	Signature string `json:"signature"`
}

// tokenPayload is the canonical input to the token signature: the token
// without the signature itself.
type tokenPayload struct {
	// OwnerID is the identifier of the account that owns the token.
	OwnerID string `json:"owner_id"`
	// Expiry is the instant (UTC) at which the token stops being valid.
	Expiry time.Time `json:"expiry"`
}

// signaturePayload returns the canonical JSON bytes of the token payload —
// the exact input to the server signature.
func (t Token) signaturePayload() ([]byte, error) {
	return json.Marshal(tokenPayload{OwnerID: t.OwnerID, Expiry: t.Expiry})
}

// MarshalToken returns the wire form of the token (a JSON string).
//
// The result is safe to transmit to clients: it contains no secrets.
func (t Token) MarshalToken() (string, error) {
	b, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("marshal token: %w", err)
	}
	return string(b), nil
}

// UnmarshalToken decodes a token from its wire form (a JSON string).
//
// It returns ErrTokenInvalid when the JSON is malformed or the owner id is
// missing.
func UnmarshalToken(wire string) (Token, error) {
	var t Token
	if err := json.Unmarshal([]byte(wire), &t); err != nil {
		return Token{}, ErrTokenInvalid
	}
	if t.OwnerID == "" {
		return Token{}, ErrTokenInvalid
	}
	return t, nil
}

// sign computes the server signature over the token payload and returns the
// token with the signature set.
func (t Token) sign(key []byte) (Token, error) {
	payload, err := t.signaturePayload()
	if err != nil {
		return t, fmt.Errorf("token payload: %w", err)
	}
	sig, err := security.SignToken(payload, key)
	if err != nil {
		return t, fmt.Errorf("sign token: %w", err)
	}
	t.Signature = hex.EncodeToString(sig)
	return t, nil
}

// verifySignature checks the token signature against the server key and
// returns ErrTokenInvalid when it does not match.
//
// The signature on the wire is the hex encoding of the HMAC-SHA256 digest;
// it is decoded before the constant-time comparison in security.VerifyToken.
func (t Token) verifySignature(key []byte) error {
	payload, err := t.signaturePayload()
	if err != nil {
		return ErrTokenInvalid
	}
	sig, err := hex.DecodeString(t.Signature)
	if err != nil {
		return ErrTokenInvalid
	}
	if err := security.VerifyToken(sig, payload, key); err != nil {
		return ErrTokenInvalid
	}
	return nil
}
