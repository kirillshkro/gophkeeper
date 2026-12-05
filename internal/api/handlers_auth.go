package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// toProtocolToken converts an auth.Token into the protocol.Token wire form.
// The two types carry the same fields (owner, expiry, signature), so the
// conversion is a field-wise copy.
func toProtocolToken(t auth.Token) protocol.Token {
	return protocol.Token{
		OwnerID:   t.OwnerID,
		Expiry:    t.Expiry,
		Signature: t.Signature,
	}
}

// HandleRegister handles POST /register: it validates the registration
// payload, creates the account via the user service and issues a bearer token
// via the auth service. It responds with 201 and the token on success.
func (s *Server) HandleRegister(c *gin.Context) {
	var req protocol.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if err := protocol.ValidateRegister(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	u, err := s.user.Register(user.RegisterRequest{
		Login:    req.Login,
		Password: req.Password,
		Profile:  user.Profile{DisplayName: req.Profile.DisplayName, Email: req.Profile.Email},
	})
	if err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	token, err := s.auth.IssueToken(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorJSON(err))
		return
	}
	c.JSON(http.StatusCreated, protocol.RegisterResponse{Token: toProtocolToken(token)})
}

// HandleLogin handles POST /auth/login: it validates the credentials via the
// auth service, looks up the user and issues a bearer token via the auth
// service. It responds with 200 and the token on success.
func (s *Server) HandleLogin(c *gin.Context) {
	var req protocol.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if err := protocol.ValidateLogin(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if err := s.auth.Verify(req.Login, req.Password); err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	u, err := s.user.GetByLogin(req.Login)
	if err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	token, err := s.auth.IssueToken(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorJSON(err))
		return
	}
	c.JSON(http.StatusOK, protocol.LoginResponse{Token: toProtocolToken(token)})
}
