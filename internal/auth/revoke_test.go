package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/user"
	"github.com/kirillshkro/gophkeeper/internal/user/mocks"
	"go.uber.org/mock/gomock"
)

// TestRevoke runs the RevokeSuite via the standard go test entry point.
func TestRevoke(t *testing.T) {
	suite.Run(t, &RevokeSuite{})
}

// RevokeSuite is a testify suite for the AuthService.Revoke flow.
type RevokeSuite struct {
	suite.Suite

	svc       *service
	logger    *slogCaptureHandler
	users     *mocks.MockUserService
	clock     *time.Time
	owner     user.User
	token     Token
	tokenWire string
}

// SetupTest provides a fresh service with an issued token before each test
// method.
func (s *RevokeSuite) SetupTest() {
	now := testTime
	s.clock = &now
	s.svc, s.logger, s.users = newAuthService(gomock.NewController(s.T()), s.clock)
	s.owner = newOwner("alice", "hunter2", mustHash(s.T(), "hunter2"))
	t, err := s.svc.IssueToken("owner-id")
	s.Require().NoError(err)
	s.token = t
	s.tokenWire, err = t.MarshalToken()
	s.Require().NoError(err)
}

// TestRevokeInvalidatesTheToken checks that after the revocation the token is
// rejected by Validate.
func (s *RevokeSuite) TestRevokeInvalidatesTheToken() {
	s.Require().NoError(s.svc.Revoke(s.tokenWire))
	_, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().ErrorIs(err, ErrTokenInvalid)
}

// TestRevokeUnknownTokenReturnsErrTokenNotFound checks that revoking an
// unknown token id is rejected.
func (s *RevokeSuite) TestRevokeUnknownTokenReturnsErrTokenNotFound() {
	err := s.svc.Revoke("unknown-token")
	s.Require().ErrorIs(err, ErrTokenNotFound)
}

// TestRevokeInvalidatesAllOwnerTokens checks that revoking one token
// invalidates all tokens of the owner (the logout / password change
// semantics).
func (s *RevokeSuite) TestRevokeInvalidatesAllOwnerTokens() {
	t2, err := s.svc.IssueToken("owner-id")
	s.Require().NoError(err)
	wire2, err := t2.MarshalToken()
	s.Require().NoError(err)
	s.Require().NoError(s.svc.Revoke(s.tokenWire))
	_, err = s.svc.Validate("Bearer " + wire2)
	s.Require().ErrorIs(err, ErrTokenInvalid)
}
