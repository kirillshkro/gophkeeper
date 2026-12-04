package auth

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/user"
	"github.com/kirillshkro/gophkeeper/internal/user/mocks"
	"go.uber.org/mock/gomock"
)

// TestSecurity runs the SecuritySuite via the standard go test entry point.
func TestSecurity(t *testing.T) {
	suite.Run(t, &SecuritySuite{})
}

// SecuritySuite is a testify suite for the security guarantees of the auth
// service: secrets in the logs, the token payload contents and the robustness
// against garbage input.
type SecuritySuite struct {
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
func (s *SecuritySuite) SetupTest() {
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

// TestSecretsNeverReachTheLogs checks that passwords, password hashes, the
// signing key and the token itself never appear in the service logs.
func (s *SecuritySuite) TestSecretsNeverReachTheLogs() {
	s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
	s.Require().NoError(s.svc.Verify("alice", "hunter2"))
	s.users.EXPECT().GetByLogin("mallory").Return(user.User{}, user.ErrUserNotFound)
	s.Require().Error(s.svc.Verify("mallory", "password"))
	s.users.EXPECT().GetByID("owner-id").Return(s.owner, nil)
	_, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().NoError(err)
	s.Require().NoError(s.svc.Revoke(s.tokenWire))
	s.Require().False(
		s.logger.contains("hunter2", "password", s.owner.Hash, string(s.svc.signKey), s.tokenWire),
		"secrets must not reach the logs",
	)
}

// TestTokenPayloadContainsOnlyOwnerAndMetadata checks that decoding the token
// payload yields only the owner id and the metadata — no secrets.
func (s *SecuritySuite) TestTokenPayloadContainsOnlyOwnerAndMetadata() {
	var m map[string]interface{}
	s.Require().NoError(json.Unmarshal([]byte(s.tokenWire), &m))
	s.Require().Equal(3, len(m))
	s.Require().Equal("owner-id", m["owner_id"])
	s.Require().NotContains(m, "password")
	s.Require().NotContains(m, "hash")
	s.Require().NotContains(m, "profile")
}

// TestGarbageInputDoesNotPanic checks that garbage input does not panic and
// always yields a non-nil error from Validate.
func (s *SecuritySuite) TestGarbageInputDoesNotPanic() {
	for _, in := range []string{
		"", "   ", "Bearer", "Bearer ", "Bearer  ", "Basic x", "Bearer a b",
		"Bearer not-a-json", "Bearer {}", "Bearer null", "Bearer [1, 2]",
		`Bearer {"owner_id":"","expiry":"2026-01-01T12:00:00Z","signature":"abc"}`,
	} {
		_, err := s.svc.Validate(in)
		s.Require().Error(err, "input %q", in)
	}
}

// TestUnregisteredTokenReturnsErrTokenInvalid checks that a token with a
// valid signature but unknown to the server is rejected.
func (s *SecuritySuite) TestUnregisteredTokenReturnsErrTokenInvalid() {
	t := Token{OwnerID: "owner-id", Expiry: testTime.Add(2 * time.Hour)}
	t, err := t.sign(testSignKey)
	s.Require().NoError(err)
	wire, err := t.MarshalToken()
	s.Require().NoError(err)
	_, err = s.svc.Validate("Bearer " + wire)
	s.Require().ErrorIs(err, ErrTokenInvalid)
}
