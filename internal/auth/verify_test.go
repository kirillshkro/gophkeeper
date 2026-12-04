package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/user"
	"github.com/kirillshkro/gophkeeper/internal/user/mocks"
	"go.uber.org/mock/gomock"
)

// TestVerify runs the VerifySuite via the standard go test entry point.
func TestVerify(t *testing.T) {
	suite.Run(t, &VerifySuite{})
}

// VerifySuite is a testify suite for the AuthService.Verify flow.
//
// Each test method receives a fresh service (mock user service, fixed clock)
// from SetupTest.
type VerifySuite struct {
	suite.Suite

	svc    *service
	logger *slogCaptureHandler
	users  *mocks.MockUserService
	clock  *time.Time
	owner  user.User
}

// SetupTest provides a fresh service before each test method, guaranteeing
// full isolation between tests.
func (s *VerifySuite) SetupTest() {
	now := testTime
	s.clock = &now
	s.svc, s.logger, s.users = newAuthService(gomock.NewController(s.T()), s.clock)
	s.owner = newOwner("alice", "hunter2", mustHash(s.T(), "hunter2"))
}

// TestValidCredentialsReturnsNil checks that a correct login/password pair
// passes verification.
func (s *VerifySuite) TestValidCredentialsReturnsNil() {
	s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
	s.Require().NoError(s.svc.Verify("alice", "hunter2"))
}

// TestWrongPasswordReturnsErrInvalidCredentials checks that a wrong password
// is rejected with ErrInvalidCredentials.
func (s *VerifySuite) TestWrongPasswordReturnsErrInvalidCredentials() {
	s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
	err := s.svc.Verify("alice", "wrong")
	s.Require().Error(err)
	s.Require().ErrorIs(err, ErrInvalidCredentials)
}

// TestUserNotFoundIsPropagated checks that the user package's ErrUserNotFound
// is propagated unchanged.
func (s *VerifySuite) TestUserNotFoundIsPropagated() {
	s.users.EXPECT().GetByLogin("alice").Return(user.User{}, user.ErrUserNotFound)
	err := s.svc.Verify("alice", "hunter2")
	s.Require().ErrorIs(err, ErrUserNotFound)
}

// TestUserInactiveIsPropagated checks that a blocked account is rejected with
// ErrUserInactive.
func (s *VerifySuite) TestUserInactiveIsPropagated() {
	s.users.EXPECT().GetByLogin("alice").Return(user.User{}, user.ErrUserInactive)
	err := s.svc.Verify("alice", "hunter2")
	s.Require().ErrorIs(err, ErrUserInactive)
}

// TestStoreErrorIsPropagatedWithoutContextLoss checks that a storage error is
// propagated with its context preserved (errors.Is still matches it).
func (s *VerifySuite) TestStoreErrorIsPropagatedWithoutContextLoss() {
	storeErr := errors.New("db: connection lost")
	s.users.EXPECT().GetByLogin("alice").Return(user.User{}, storeErr)
	err := s.svc.Verify("alice", "hunter2")
	s.Require().Error(err)
	s.Require().ErrorIs(err, storeErr)
}

// TestLoginIsTrimmedBeforeLookup checks that a login with surrounding
// whitespace resolves to the same account.
func (s *VerifySuite) TestLoginIsTrimmedBeforeLookup() {
	s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
	s.Require().NoError(s.svc.Verify("  alice  ", "hunter2"))
}

// TestFailedAttemptsWithinLimitReturnErrInvalidCredentials checks that failed
// attempts below the limit keep returning ErrInvalidCredentials.
func (s *VerifySuite) TestFailedAttemptsWithinLimitReturnErrInvalidCredentials() {
	for i := 0; i < 5; i++ {
		s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
		err := s.svc.Verify("alice", "wrong")
		s.Require().ErrorIs(err, ErrInvalidCredentials)
	}
}

// TestBlockedAfterLimitReturnsErrTooManyAttempts checks that the login is
// blocked once the limit is reached (without touching the user service).
func (s *VerifySuite) TestBlockedAfterLimitReturnsErrTooManyAttempts() {
	for i := 0; i < 5; i++ {
		s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
		s.Require().ErrorIs(s.svc.Verify("alice", "wrong"), ErrInvalidCredentials)
	}
	err := s.svc.Verify("alice", "hunter2")
	s.Require().ErrorIs(err, ErrTooManyAttempts)
}

// TestSuccessfulLoginResetsRateLimit checks that a successful login resets
// the counter: after 2 failures + success, 5 more failures are needed to
// block the login (not 3).
func (s *VerifySuite) TestSuccessfulLoginResetsRateLimit() {
	for i := 0; i < 2; i++ {
		s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
		s.Require().ErrorIs(s.svc.Verify("alice", "wrong"), ErrInvalidCredentials)
	}
	s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
	s.Require().NoError(s.svc.Verify("alice", "hunter2"))
	for i := 0; i < 5; i++ {
		s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
		s.Require().ErrorIs(s.svc.Verify("alice", "wrong"), ErrInvalidCredentials)
	}
}

// TestResetRateLimitClearsTheCounter checks that ResetRateLimit (the password
// change / logout flow) clears the counter.
func (s *VerifySuite) TestResetRateLimitClearsTheCounter() {
	for i := 0; i < 5; i++ {
		s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
		s.Require().ErrorIs(s.svc.Verify("alice", "wrong"), ErrInvalidCredentials)
	}
	s.svc.ResetRateLimit("alice")
	s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
	s.Require().NoError(s.svc.Verify("alice", "hunter2"))
}

// TestRateLimitWindowExpiryAllowsAttemptsAgain checks that after the window
// passes the attempts are allowed again.
func (s *VerifySuite) TestRateLimitWindowExpiryAllowsAttemptsAgain() {
	for i := 0; i < 5; i++ {
		s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
		s.Require().ErrorIs(s.svc.Verify("alice", "wrong"), ErrInvalidCredentials)
	}
	*s.clock = s.clock.Add(16 * time.Minute)
	s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
	s.Require().ErrorIs(s.svc.Verify("alice", "wrong"), ErrInvalidCredentials)
}

// TestRateLimitIsPerLogin checks that two different logins have independent
// counters.
func (s *VerifySuite) TestRateLimitIsPerLogin() {
	for i := 0; i < 5; i++ {
		s.users.EXPECT().GetByLogin("alice").Return(s.owner, nil)
		s.Require().ErrorIs(s.svc.Verify("alice", "wrong"), ErrInvalidCredentials)
	}
	s.owner.Login = "bob"
	s.users.EXPECT().GetByLogin("bob").Return(s.owner, nil)
	err := s.svc.Verify("bob", "hunter2")
	s.Require().NoError(err)
}
