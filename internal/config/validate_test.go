package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// ValidateSuite holds tests for config validation.
type ValidateSuite struct {
	suite.Suite
}

func TestValidateSuite(t *testing.T) {
	suite.Run(t, new(ValidateSuite))
}

// -----------------------------------------------------------------------
// ValidateServer tests
// -----------------------------------------------------------------------

func (s *ValidateSuite) TestValidateServer_Valid() {
	cfg := validServerConfig()
	s.NoError(ValidateServer(cfg))
}

func (s *ValidateSuite) TestValidateServer_EmptyListenAddr() {
	cfg := validServerConfig()
	cfg.ListenAddr = ""
	s.ErrorIs(ValidateServer(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateServer_UnknownStorageType() {
	cfg := validServerConfig()
	cfg.StorageType = StorageType("bogus")
	s.ErrorIs(ValidateServer(cfg), ErrUnknownStorageType)
}

func (s *ValidateSuite) TestValidateServer_ZeroTokenTTL() {
	cfg := validServerConfig()
	cfg.TokenTTL = 0
	s.ErrorIs(ValidateServer(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateServer_NegativeRateLimit() {
	cfg := validServerConfig()
	cfg.RateLimitMax = -1
	s.ErrorIs(ValidateServer(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateServer_ZeroDataLimit() {
	cfg := validServerConfig()
	cfg.DataLimit = 0
	s.ErrorIs(ValidateServer(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateServer_TLSCertOnly() {
	cfg := validServerConfig()
	cfg.TLSCert = "/path/to/cert"
	cfg.TLSKey = ""
	s.ErrorIs(ValidateServer(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateServer_UnknownFormat() {
	cfg := validServerConfig()
	cfg.StorageType = StorageFile
	cfg.Format = Format("bogus")
	s.ErrorIs(ValidateServer(cfg), ErrConfigInvalid)
}

// -----------------------------------------------------------------------
// ValidateClient tests
// -----------------------------------------------------------------------

func (s *ValidateSuite) TestValidateClient_Valid() {
	cfg := validClientConfig()
	s.NoError(ValidateClient(cfg))
}

func (s *ValidateSuite) TestValidateClient_EmptyServerAddr() {
	cfg := validClientConfig()
	cfg.ServerAddr = ""
	s.ErrorIs(ValidateClient(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateClient_InvalidURL() {
	cfg := validClientConfig()
	cfg.ServerAddr = "not-a-url"
	s.ErrorIs(ValidateClient(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateClient_UnknownStorageType() {
	cfg := validClientConfig()
	cfg.StorageType = StorageType("bogus")
	s.ErrorIs(ValidateClient(cfg), ErrUnknownStorageType)
}

func (s *ValidateSuite) TestValidateClient_ZeroSyncInterval() {
	cfg := validClientConfig()
	cfg.SyncInterval = 0
	s.ErrorIs(ValidateClient(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateClient_NegativeHTTPTimeout() {
	cfg := validClientConfig()
	cfg.HTTPTimeout = -1 * time.Second
	s.ErrorIs(ValidateClient(cfg), ErrConfigInvalid)
}

func (s *ValidateSuite) TestValidateClient_UnknownFormat() {
	cfg := validClientConfig()
	cfg.StorageType = StorageFile
	cfg.Format = Format("bogus")
	s.ErrorIs(ValidateClient(cfg), ErrConfigInvalid)
}
