// Package api (handlers_auth_test.go) unit-tests the registration and login
// endpoints.
package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/user"
	"go.uber.org/mock/gomock"
)

// TestHandleRegisterSuccess checks that a valid registration returns 201 and the
// bearer token of the new account.
func (s *APISuite) TestHandleRegisterSuccess() {
	u := user.User{ID: testOwnerID, Login: "alice"}
	s.user.EXPECT().Register(gomock.Any()).Return(u, nil)
	s.auth.EXPECT().IssueToken(testOwnerID).Return(
		auth.Token{OwnerID: testOwnerID, Expiry: testNow, Signature: "sig"}, nil)
	code, resp := s.do("POST", "/register", `{"login":"alice","password":"secret"}`, "")
	s.Require().Equal(http.StatusCreated, code)
	var body protocol.RegisterResponse
	s.Require().NoError(json.Unmarshal([]byte(resp), &body))
	s.Require().Equal(testOwnerID, body.Token.OwnerID)
	s.Require().Equal(testNow, body.Token.Expiry)
	s.Require().Equal("sig", body.Token.Signature)
}

// TestHandleRegisterValidation checks that an invalid login is rejected with 400
// and the field is reported.
func (s *APISuite) TestHandleRegisterValidation() {
	code, resp := s.do("POST", "/register", `{"login":"","password":"secret"}`, "")
	s.Require().Equal(http.StatusBadRequest, code)
	var body errorResponse
	s.Require().NoError(json.Unmarshal([]byte(resp), &body))
	s.Require().Equal("login", body.Field)
	s.Require().Equal("must not be empty", body.Reason)
}

// TestHandleRegisterMalformedJSON checks that a non-JSON body is rejected with
// 400.
func (s *APISuite) TestHandleRegisterMalformedJSON() {
	code, _ := s.do("POST", "/register", `not json`, "")
	s.Require().Equal(http.StatusBadRequest, code)
}

// TestHandleRegisterUserError checks that a user service error (login already
// taken) is mapped to 409.
func (s *APISuite) TestHandleRegisterUserError() {
	s.user.EXPECT().Register(gomock.Any()).Return(user.User{}, user.ErrLoginTaken)
	code, _ := s.do("POST", "/register", `{"login":"alice","password":"secret"}`, "")
	s.Require().Equal(http.StatusConflict, code)
}

// TestHandleRegisterTokenError checks that a token issuance failure is mapped to
// 500.
func (s *APISuite) TestHandleRegisterTokenError() {
	s.user.EXPECT().Register(gomock.Any()).Return(user.User{ID: testOwnerID}, nil)
	s.auth.EXPECT().IssueToken(testOwnerID).Return(auth.Token{}, errors.New("issue failed"))
	code, _ := s.do("POST", "/register", `{"login":"alice","password":"secret"}`, "")
	s.Require().Equal(http.StatusInternalServerError, code)
}

// TestHandleLoginSuccess checks that valid credentials return 200 and the
// session token.
func (s *APISuite) TestHandleLoginSuccess() {
	s.auth.EXPECT().Verify("alice", "secret").Return(nil)
	s.user.EXPECT().GetByLogin("alice").Return(user.User{ID: testOwnerID}, nil)
	s.auth.EXPECT().IssueToken(testOwnerID).Return(
		auth.Token{OwnerID: testOwnerID, Expiry: testNow, Signature: "sig"}, nil)
	code, resp := s.do("POST", "/auth/login", `{"login":"alice","password":"secret"}`, "")
	s.Require().Equal(http.StatusOK, code)
	var body protocol.LoginResponse
	s.Require().NoError(json.Unmarshal([]byte(resp), &body))
	s.Require().Equal(testOwnerID, body.Token.OwnerID)
	s.Require().Equal("sig", body.Token.Signature)
}

// TestHandleLoginInvalidCredentials checks that a password mismatch is mapped to
// 401.
func (s *APISuite) TestHandleLoginInvalidCredentials() {
	s.auth.EXPECT().Verify("alice", "wrong").Return(auth.ErrInvalidCredentials)
	code, _ := s.do("POST", "/auth/login", `{"login":"alice","password":"wrong"}`, "")
	s.Require().Equal(http.StatusUnauthorized, code)
}

// TestHandleLoginNotFound checks that an unknown login is mapped to 401.
func (s *APISuite) TestHandleLoginNotFound() {
	s.auth.EXPECT().Verify("alice", "secret").Return(nil)
	s.user.EXPECT().GetByLogin("alice").Return(user.User{}, user.ErrUserNotFound)
	code, _ := s.do("POST", "/auth/login", `{"login":"alice","password":"secret"}`, "")
	s.Require().Equal(http.StatusUnauthorized, code)
}

// TestHandleLoginInactive checks that a non-active account is mapped to 401.
func (s *APISuite) TestHandleLoginInactive() {
	s.auth.EXPECT().Verify("alice", "secret").Return(nil)
	s.user.EXPECT().GetByLogin("alice").Return(user.User{}, user.ErrUserInactive)
	code, _ := s.do("POST", "/auth/login", `{"login":"alice","password":"secret"}`, "")
	s.Require().Equal(http.StatusUnauthorized, code)
}

// TestHandleLoginRateLimited checks that exceeding the attempt limit is mapped to
// 401.
func (s *APISuite) TestHandleLoginRateLimited() {
	s.auth.EXPECT().Verify("alice", "secret").Return(auth.ErrTooManyAttempts)
	code, _ := s.do("POST", "/auth/login", `{"login":"alice","password":"secret"}`, "")
	s.Require().Equal(http.StatusUnauthorized, code)
}
