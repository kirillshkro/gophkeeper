// Package auth implements user authentication for the GophKeeper system.
//
// Authentication is performed via the Authorization header of HTTP requests:
// "Authorization: Bearer <token>". The package identifies the user who a
// request claims to be: it verifies the login/password credentials, issues
// signed bearer tokens, validates the tokens from the header and revokes
// them. It also protects the logins from brute-force attacks with a sliding
// window rate limit.
//
// It does not check the user's *access* to data (that is the authz package)
// — it only identifies the user from the token.
//
// The package depends on internal/user (credentials and profiles) and
// internal/security (password hashing and token signing). Passwords, keys and
// hashes never reach the logs or the responses.
package auth
