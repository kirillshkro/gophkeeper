package api

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// userContextKey is the context key under which the authenticated user is
// stored by the authentication middleware.
type userContextKey struct{}

// userFromContext returns the authenticated user stored in the request
// context, along with a boolean reporting whether it is present.
func userFromContext(ctx context.Context) (user.User, bool) {
	u, ok := ctx.Value(userContextKey{}).(user.User)
	return u, ok
}

// AuthMiddleware returns a Gin middleware that validates the bearer token from
// the Authorization header via the auth service and stores the authenticated
// user in the request context.
//
// It aborts the request with the mapped status (401) when the token is missing
// or invalid, so that protected endpoints never run without an identity.
func AuthMiddleware(auth auth.AuthService, log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, err := auth.Validate(c.GetHeader("Authorization"))
		if err != nil {
			log.Warn("authentication failed", "error", err)
			c.AbortWithStatusJSON(statusFor(err), errorJSON(err))
			return
		}
		ctx := context.WithValue(c.Request.Context(), userContextKey{}, u)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// AuthzMw returns a Gin middleware that requires an authenticated user to be
// present in the request context (set by AuthMiddleware). It aborts the request
// with a 401 status when the user is absent, so that protected endpoints stay
// safe even if the authentication middleware is bypassed.
func AuthzMw(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := userFromContext(c.Request.Context()); !ok {
			log.Warn("request without an authenticated user")
			c.AbortWithStatusJSON(401, errorJSON(auth.ErrAuthRequired))
			return
		}
		c.Next()
	}
}
