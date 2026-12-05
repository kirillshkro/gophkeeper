// Package api (middleware_test.go) unit-tests the authentication and
// authorization guards.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	authmocks "github.com/kirillshkro/gophkeeper/internal/auth/mocks"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// newPingRouter builds a router that runs the given middleware before a
// handler that reports whether an authenticated user is present in the context.
func newPingRouter(mw ...gin.HandlerFunc) *gin.Engine {
	router := gin.New()
	router.Use(mw...)
	router.GET("/ping", func(c *gin.Context) {
		if _, ok := userFromContext(c.Request.Context()); !ok {
			c.JSON(http.StatusInternalServerError, "no user in context")
			return
		}
		c.JSON(http.StatusOK, "ok")
	})
	return router
}

// TestAuthMiddleware checks that the middleware stores the validated user in the
// context on success and aborts the request on a missing or invalid token.
func TestAuthMiddleware(t *testing.T) {
	t.Run("valid token stores user", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		auth := authmocks.NewMockAuthService(ctrl)
		auth.EXPECT().Validate(testToken).Return(testUser, nil)
		router := newPingRouter(AuthMiddleware(auth, slog.New(slog.DiscardHandler)))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Authorization", testToken)
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		require.Equal(t, `"ok"`, w.Body.String())
	})

	t.Run("invalid token aborts with 401", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		authmock := authmocks.NewMockAuthService(ctrl)
		authmock.EXPECT().Validate(testToken).Return(user.User{}, auth.ErrTokenInvalid)
		router := newPingRouter(AuthMiddleware(authmock, slog.New(slog.DiscardHandler)))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Authorization", testToken)
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		require.Equal(t, `{"error":"invalid token"}`, w.Body.String())
	})

	t.Run("missing token aborts with 401", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		authmock := authmocks.NewMockAuthService(ctrl)
		authmock.EXPECT().Validate("").Return(user.User{}, auth.ErrAuthRequired)
		router := newPingRouter(AuthMiddleware(authmock, slog.New(slog.DiscardHandler)))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		require.Equal(t, `{"error":"authentication required"}`, w.Body.String())
	})
}

// TestAuthzMw checks that the authorization guard passes the request through when
// a user is present in the context and aborts with 401 when it is absent.
func TestAuthzMw(t *testing.T) {
	t.Run("user present passes through", func(t *testing.T) {
		router := newPingRouter(AuthzMw(slog.New(slog.DiscardHandler)))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req = req.WithContext(context.WithValue(req.Context(), userContextKey{}, testUser))
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		require.Equal(t, `"ok"`, w.Body.String())
	})

	t.Run("user absent aborts with 401", func(t *testing.T) {
		router := newPingRouter(AuthzMw(slog.New(slog.DiscardHandler)))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
		require.Equal(t, `{"error":"authentication required"}`, w.Body.String())
	})
}
