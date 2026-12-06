package client

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/kirillshkro/gophkeeper/internal/config"
)

// ClientSuite is a testify suite for the GophKeeper client.
//
// Every test runs against a fresh mock server (see serverTest) and a fresh
// client, guaranteeing full isolation between tests.
type ClientSuite struct {
	suite.Suite
}

// TestClientSuite runs the client tests.
func TestClientSuite(t *testing.T) {
	suite.Run(t, &ClientSuite{})
}

// TestNewClient verifies the client creation with valid and invalid
// configurations and with and without a token.
func (s *ClientSuite) TestNewClient() {
	// nil configuration is rejected.
	_, err := NewClient(nil)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))

	// empty server address is rejected.
	cfg := config.DefaultClientConfig()
	cfg.ServerAddr = ""
	_, err = NewClient(&cfg)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))

	// invalid server address is rejected.
	cfg = config.DefaultClientConfig()
	cfg.ServerAddr = "not a url"
	_, err = NewClient(&cfg)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))

	// unknown storage type is rejected.
	cfg = config.DefaultClientConfig()
	cfg.StorageType = "unknown"
	_, err = NewClient(&cfg)
	s.Error(err)
	s.True(errors.Is(err, ErrServer))

	// valid configuration without a token is created without a session.
	cfg = config.DefaultClientConfig()
	cfg.ServerAddr = "http://localhost:1"
	c, err := NewClient(&cfg)
	s.NoError(err)
	s.NotNil(c)

	// valid configuration with an invalid token is rejected.
	cfg = config.DefaultClientConfig()
	cfg.ServerAddr = "http://localhost:1"
	cfg.Token = "not-a-token"
	_, err = NewClient(&cfg)
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))

	// valid configuration with a token without an owner is rejected.
	cfg = config.DefaultClientConfig()
	cfg.ServerAddr = "http://localhost:1"
	cfg.Token = `{"owner_id":"","expiry":"2027-01-01T00:00:00Z","signature":"x"}`
	_, err = NewClient(&cfg)
	s.Error(err)
	s.True(errors.Is(err, ErrAuthFailed))

	// valid configuration with a valid token initializes the session.
	cfg = config.DefaultClientConfig()
	cfg.ServerAddr = "http://localhost:1"
	cfg.Token = newServerTest(s.T()).tokenWire()
	_, err = NewClient(&cfg)
	s.NoError(err)
}