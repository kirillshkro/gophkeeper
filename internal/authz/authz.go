package authz

import "log/slog"

// Action is an authorization action performed on a resource.
type Action string

// Actions.
const (
	// ActionRead grants read access to a resource.
	ActionRead Action = "read"
	// ActionWrite grants write (create/update) access to a resource.
	ActionWrite Action = "write"
	// ActionDelete grants delete access to a resource.
	ActionDelete Action = "delete"
)

// Authz provides authorization decisions for the server.
type Authz interface {
	// CanAccess reports whether the user identified by userID may perform
	// action on the resource owned by ownerID. It returns an error when the
	// action is not allowed.
	CanAccess(ownerID, userID string, action Action) error
}

// service implements Authz.
type service struct {
	log *slog.Logger
}

// Option configures a service returned by NewService.
type Option func(*service)

// WithLogger sets the structured logger used for authorization events.
// Default: slog.Default().
func WithLogger(l *slog.Logger) Option {
	return func(s *service) {
		s.log = l
	}
}

// NewService creates a new authorization service.
func NewService(opts ...Option) *service {
	s := &service{log: slog.Default()}
	for _, o := range opts {
		o(s)
	}
	return s
}

// CanAccess implements Authz. The caller may perform the action only when the
// caller is the owner of the resource. Every action is granted to the owner;
// additional policy (roles, groups) is not implemented yet.
func (s *service) CanAccess(ownerID, userID string, action Action) error {
	switch {
	case ownerID == "" || userID == "":
		return ErrUnauthorized
	case ownerID != userID:
		return ErrNotOwner
	}
	s.log.Info("authorization allowed", "owner", ownerID, "user", userID, "action", action)
	return nil
}

// Require is a convenience wrapper over CanAccess that returns the
// authorization error unchanged. It exists so call sites can express the
// intent to require (rather than probe for) access.
func (s *service) Require(ownerID, userID string, action Action) error {
	return s.CanAccess(ownerID, userID, action)
}
