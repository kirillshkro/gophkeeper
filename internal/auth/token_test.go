package auth

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/user"
	"github.com/kirillshkro/gophkeeper/internal/user/mocks"
	"go.uber.org/mock/gomock"
)

// TestIssueToken runs the IssueTokenSuite via the standard go test entry point.
func TestIssueToken(t *testing.T) {
	suite.Run(t, &IssueTokenSuite{})
}

// TestValidate runs the ValidateSuite via the standard go test entry point.
func TestValidate(t *testing.T) {
	suite.Run(t, &ValidateSuite{})
}

// IssueTokenSuite is a testify suite for the AuthService.IssueToken flow.
type IssueTokenSuite struct {
	suite.Suite

	svc    *service
	logger *slogCaptureHandler
	users  *mocks.MockUserService
	clock  *time.Time
}

// SetupTest provides a fresh service before each test method.
func (s *IssueTokenSuite) SetupTest() {
	now := testTime
	s.clock = &now
	s.svc, s.logger, s.users = newAuthService(gomock.NewController(s.T()), s.clock)
}

// TestValidOwnerIDIssuesSignedTokenWithTTL checks that a valid owner id
// produces a signed token with the default TTL.
func (s *IssueTokenSuite) TestValidOwnerIDIssuesSignedTokenWithTTL() {
	t, err := s.svc.IssueToken("owner-id")
	s.Require().NoError(err)
	s.Require().Equal("owner-id", t.OwnerID)
	s.Require().NotEmpty(t.Signature)
	s.Require().True(t.Expiry.After(testTime))
	s.Require().Equal(time.Hour, t.Expiry.Sub(testTime))
}

// TestEmptyOwnerIDReturnsError checks that an empty owner id is rejected.
func (s *IssueTokenSuite) TestEmptyOwnerIDReturnsError() {
	_, err := s.svc.IssueToken("")
	s.Require().Error(err)
	s.Require().ErrorIs(err, ErrInvalidOwnerID)
}

// TestTokenContentHasNoSecrets checks that the wire form contains only the
// owner id, the expiry and the signature.
func (s *IssueTokenSuite) TestTokenContentHasNoSecrets() {
	t, err := s.svc.IssueToken("owner-id")
	s.Require().NoError(err)
	wire, err := t.MarshalToken()
	s.Require().NoError(err)
	var m map[string]interface{}
	s.Require().NoError(json.Unmarshal([]byte(wire), &m))
	s.Require().Equal(3, len(m))
	s.Require().Contains(m, "owner_id")
	s.Require().Contains(m, "expiry")
	s.Require().Contains(m, "signature")
}

// ValidateSuite is a testify suite for the AuthService.Validate flow.
type ValidateSuite struct {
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
func (s *ValidateSuite) SetupTest() {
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

// TestValidTokenReturnsOwner checks that a valid token yields the owner user.
func (s *ValidateSuite) TestValidTokenReturnsOwner() {
	s.users.EXPECT().GetByID("owner-id").Return(s.owner, nil)
	u, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().NoError(err)
	s.Require().Equal("owner-id", u.ID)
	s.Require().Equal("alice", u.Login)
	s.Require().Equal(user.StatusActive, u.Status)
}

// TestBareTokenIsAccepted checks that the bare token (without the Bearer
// scheme) is also accepted.
func (s *ValidateSuite) TestBareTokenIsAccepted() {
	s.users.EXPECT().GetByID("owner-id").Return(s.owner, nil)
	u, err := s.svc.Validate(s.tokenWire)
	s.Require().NoError(err)
	s.Require().Equal("owner-id", u.ID)
}

// TestMissingHeaderReturnsErrAuthRequired checks that an empty header is
// rejected with ErrAuthRequired.
func (s *ValidateSuite) TestMissingHeaderReturnsErrAuthRequired() {
	_, err := s.svc.Validate("")
	s.Require().ErrorIs(err, ErrAuthRequired)
	_, err = s.svc.Validate("   ")
	s.Require().ErrorIs(err, ErrAuthRequired)
}

// TestMalformedHeaderReturnsErrAuthRequired checks that malformed header
// forms are rejected with ErrAuthRequired without disclosure.
func (s *ValidateSuite) TestMalformedHeaderReturnsErrAuthRequired() {
	_, err := s.svc.Validate("Basic abc123")
	s.Require().ErrorIs(err, ErrAuthRequired)
	_, err = s.svc.Validate("Bearer")
	s.Require().ErrorIs(err, ErrAuthRequired)
	_, err = s.svc.Validate("Bearer ")
	s.Require().ErrorIs(err, ErrAuthRequired)
	_, err = s.svc.Validate("Bearer a b")
	s.Require().ErrorIs(err, ErrAuthRequired)
}

// TestExpiredTokenReturnsErrTokenExpired checks that an expired token is
// rejected with ErrTokenExpired.
func (s *ValidateSuite) TestExpiredTokenReturnsErrTokenExpired() {
	*s.clock = s.clock.Add(time.Hour + time.Minute)
	_, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().ErrorIs(err, ErrTokenExpired)
}

// TestInvalidSignatureReturnsErrTokenInvalid checks that a tampered signature
// is rejected with ErrTokenInvalid.
func (s *ValidateSuite) TestInvalidSignatureReturnsErrTokenInvalid() {
	t := s.token
	t.Signature = "0000000000000000000000000000000000000000000000000000000000000000"
	wire, err := t.MarshalToken()
	s.Require().NoError(err)
	_, err = s.svc.Validate("Bearer " + wire)
	s.Require().ErrorIs(err, ErrTokenInvalid)
}

// TestRevokedTokenReturnsErrTokenInvalid checks that a revoked token is
// rejected with ErrTokenInvalid.
func (s *ValidateSuite) TestRevokedTokenReturnsErrTokenInvalid() {
	s.Require().NoError(s.svc.Revoke(s.tokenWire))
	_, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().ErrorIs(err, ErrTokenInvalid)
}

// TestValidateIsIdempotent checks that repeated validation of the same token
// gives a deterministic result.
func (s *ValidateSuite) TestValidateIsIdempotent() {
	s.users.EXPECT().GetByID("owner-id").Times(2).Return(s.owner, nil)
	u1, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().NoError(err)
	u2, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().NoError(err)
	s.Require().Equal(u1.ID, u2.ID)
}

// TestUnknownOwnerReturnsErrUserNotFound checks that a token of an unknown
// owner is rejected with ErrUserNotFound.
func (s *ValidateSuite) TestUnknownOwnerReturnsErrUserNotFound() {
	s.users.EXPECT().GetByID("owner-id").Return(user.User{}, user.ErrUserNotFound)
	_, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().ErrorIs(err, ErrUserNotFound)
}

// TestInactiveOwnerReturnsErrUserInactive checks that a token of a blocked
// owner is rejected with ErrUserInactive.
func (s *ValidateSuite) TestInactiveOwnerReturnsErrUserInactive() {
	s.users.EXPECT().GetByID("owner-id").Return(user.User{}, user.ErrUserInactive)
	_, err := s.svc.Validate("Bearer " + s.tokenWire)
	s.Require().ErrorIs(err, ErrUserInactive)
}

// TestMalformedTokenReturnsErrTokenInvalid checks that malformed token JSON is
// rejected with ErrTokenInvalid.
func (s *ValidateSuite) TestMalformedTokenReturnsErrTokenInvalid() {
	_, err := s.svc.Validate("Bearer not-a-json")
	s.Require().ErrorIs(err, ErrTokenInvalid)
	_, err = s.svc.Validate("Bearer {}")
	s.Require().ErrorIs(err, ErrTokenInvalid)
	_, err = s.svc.Validate("Bearer null")
	s.Require().ErrorIs(err, ErrTokenInvalid)
}

// TestConcurrentValidateIsRaceFree checks that parallel validations do not
// race (run with go test -race).
func (s *ValidateSuite) TestConcurrentValidateIsRaceFree() {
	s.users.EXPECT().GetByID("owner-id").Times(10).Return(s.owner, nil)
	var wg sync.WaitGroup
	errs := make(chan error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.svc.Validate("Bearer " + s.tokenWire)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		s.Require().NoError(err)
	}
}
