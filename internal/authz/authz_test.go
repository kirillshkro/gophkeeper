package authz

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/suite"
)

// AuthzSuite is a testify suite for the authorization service.
type AuthzSuite struct {
	suite.Suite

	svc *service
}

// SetupTest provides a fresh service before each test method, guaranteeing
// full isolation between tests.
func (s *AuthzSuite) SetupTest() {
	s.svc = NewService(WithLogger(slog.New(slog.DiscardHandler)))
}

// TestAuthz runs the authz suite via the standard go test entry point.
func TestAuthz(t *testing.T) {
	suite.Run(t, &AuthzSuite{})
}

// TestOwnerCanPerformAnyAction checks that the owner may read, write and
// delete their own resource without an error.
func (s *AuthzSuite) TestOwnerCanPerformAnyAction() {
	s.Require().NoError(s.svc.CanAccess("owner-1", "owner-1", ActionRead))
	s.Require().NoError(s.svc.CanAccess("owner-1", "owner-1", ActionWrite))
	s.Require().NoError(s.svc.CanAccess("owner-1", "owner-1", ActionDelete))
}

// TestNonOwnerIsRejected checks that a non-owner is rejected with ErrNotOwner
// for every action.
func (s *AuthzSuite) TestNonOwnerIsRejected() {
	for _, action := range []Action{ActionRead, ActionWrite, ActionDelete} {
		err := s.svc.CanAccess("owner-1", "other", action)
		s.Require().ErrorIs(err, ErrNotOwner)
	}
}

// TestEmptyIDsAreUnauthorized checks that missing identifiers are rejected with
// ErrUnauthorized.
func (s *AuthzSuite) TestEmptyIDsAreUnauthorized() {
	s.Require().ErrorIs(s.svc.CanAccess("", "owner-1", ActionRead), ErrUnauthorized)
	s.Require().ErrorIs(s.svc.CanAccess("owner-1", "", ActionRead), ErrUnauthorized)
}

// TestRequireWrapsCanAccess checks that Require delegates to CanAccess and
// returns the same error.
func (s *AuthzSuite) TestRequireWrapsCanAccess() {
	s.Require().NoError(s.svc.Require("owner-1", "owner-1", ActionRead))
	s.Require().ErrorIs(s.svc.Require("owner-1", "other", ActionRead), ErrNotOwner)
}
