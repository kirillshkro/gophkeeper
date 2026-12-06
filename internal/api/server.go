package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/authz"
	"github.com/kirillshkro/gophkeeper/internal/config"
	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// StorageFactory creates a storage instance scoped to the given owner ID.
//
// The factory is the single seam through which the server reaches the storage
// layer: it lets callers (and tests) provide their own per-owner storage
// without the server knowing how it is built.
type StorageFactory func(ownerID string) (storage.Storage, error)

// Server is the HTTP API server for GophKeeper.
//
// It exposes the registration, login, data CRUD, synchronization and
// fetch endpoints over Gin. All dependencies (authentication, user,
// authorization and storage) are injected; when a dependency is not provided
// a sensible default is used so that the returned server is usable standalone.
type Server struct {
	cfg        *config.ServerConfig
	router     *gin.Engine
	auth       auth.AuthService
	user       user.UserService
	authz      authz.Authz
	newStorage StorageFactory
	http       *http.Server
	log        *slog.Logger
}

// Option configures a server returned by NewServer.
type Option func(*Server)

// WithAuth sets the authentication service used to verify tokens and issue
// them.
func WithAuth(a auth.AuthService) Option {
	return func(s *Server) { s.auth = a }
}

// WithUser sets the user service used for registration and account lookups.
func WithUser(u user.UserService) Option {
	return func(s *Server) { s.user = u }
}

// WithAuthz sets the authorization service used to check access to resources.
func WithAuthz(a authz.Authz) Option {
	return func(s *Server) { s.authz = a }
}

// WithStorageFactory sets the per-owner storage factory. When not provided a
// default factory is derived from the server config.
func WithStorageFactory(f StorageFactory) Option {
	return func(s *Server) { s.newStorage = f }
}

// WithLogger sets the structured logger used for server events.
// Default: slog.Default().
func WithLogger(l *slog.Logger) Option {
	return func(s *Server) { s.log = l }
}

// NewServer creates the API server for the given config. It wires the
// provided dependencies, fills in defaults for any missing ones and registers
// the routes. The returned server is ready to serve; call Serve to start it.
//
// The config must be non-nil.
func NewServer(cfg *config.ServerConfig, opts ...Option) *Server {
	s := &Server{
		cfg: cfg,
		log: slog.Default(),
	}
	for _, o := range opts {
		o(s)
	}
	s.wireDefaults()
	s.router = gin.New()
	s.registerRoutes()
	return s
}

// wireDefaults fills in any dependency that was not injected with a
// production-ready default, so the server works standalone.
func (s *Server) wireDefaults() {
	if s.user == nil {
		s.user = user.NewService()
	}
	if s.auth == nil {
		s.auth = auth.NewService(auth.WithUserService(s.user))
	}
	if s.authz == nil {
		s.authz = authz.NewService()
	}
	if s.newStorage == nil {
		s.newStorage = newDefaultStorageFactory(s.cfg)
	}
}

// newDefaultStorageFactory builds a per-owner storage factory from the config.
// A single master key is generated once and shared by every owner storage; the
// owner ID is bound at call time so each storage is scoped to its owner.
func newDefaultStorageFactory(cfg *config.ServerConfig) StorageFactory {
	key, err := security.GenerateMasterKey()
	if err != nil {
		return func(_ string) (storage.Storage, error) {
			return nil, err
		}
	}
	return func(ownerID string) (storage.Storage, error) {
		return storage.NewStorage(&storage.Config{
			Type:    string(cfg.StorageType),
			OwnerID: ownerID,
			Key:     key,
			Path:    cfg.StoragePath,
			Format:  cfg.Format,
		})
	}
}

// registerRoutes registers every endpoint of the API on the router.
func (s *Server) registerRoutes() {
	r := s.router
	r.POST("/register", s.HandleRegister)
	r.POST("/auth/login", s.HandleLogin)
	r.GET("/data", s.authMw(), s.authzMw(), s.HandleData)
	r.POST("/data", s.authMw(), s.authzMw(), s.HandleData)
	r.PUT("/data/:id", s.authMw(), s.authzMw(), s.HandleData)
	r.DELETE("/data/:id", s.authMw(), s.authzMw(), s.HandleData)
	r.GET("/data/:id", s.authMw(), s.authzMw(), s.HandleFetch)
	r.POST("/sync", s.authMw(), s.authzMw(), s.HandleSync)
}

// authMw returns the authentication middleware for the configured auth service.
func (s *Server) authMw() gin.HandlerFunc {
	return AuthMiddleware(s.auth, s.log)
}

// authzMw returns the authorization guard middleware.
func (s *Server) authzMw() gin.HandlerFunc {
	return AuthzMw(s.log)
}

// HTTP returns the underlying HTTP server of the API.
//
// The server is created on the first call, so that Serve, Shutdown and any
// external caller share the same instance. It listens on the address from
// the configuration and serves the registered routes.
func (s *Server) HTTP() *http.Server {
	if s.http == nil {
		s.http = &http.Server{Addr: s.cfg.ListenAddr, Handler: s.router}
	}
	return s.http
}

// Serve starts the HTTP server on the configured address and blocks until it
// shuts down. It returns nil on a clean shutdown (http.ErrServerClosed) and an
// error otherwise.
func (s *Server) Serve() error {
	if err := s.HTTP().ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Shutdown gracefully stops the server, waiting for active requests to
// complete. It is intended to be called from a signal handler.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.http == nil {
		return nil
	}
	return s.http.Shutdown(ctx)
}
