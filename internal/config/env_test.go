package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// EnvSuite holds tests for environment variable merging.
type EnvSuite struct {
	suite.Suite
}

func TestEnvSuite(t *testing.T) {
	suite.Run(t, new(EnvSuite))
}

// -----------------------------------------------------------------------
// MergeServerEnv tests
// -----------------------------------------------------------------------

func (s *EnvSuite) TestMergeServerEnv() {
	s.T().Setenv("GOPHK_SERVER_ADDR", ":3000")
	s.T().Setenv("GOPHK_TOKEN_TTL", "2h")
	s.T().Setenv("GOPHK_STORAGE_TYPE", "sql")

	cfg := validServerConfig()
	s.NoError(MergeServerEnv(&cfg))

	s.Equal(":3000", cfg.ListenAddr)
	s.Equal(2*time.Hour, cfg.TokenTTL)
	s.Equal(StorageSQL, cfg.StorageType)
}

// -----------------------------------------------------------------------
// MergeClientEnv tests
// -----------------------------------------------------------------------

func (s *EnvSuite) TestMergeClientEnv() {
	s.T().Setenv("GOPHK_SERVER_ADDR", "https://prod.example.com")
	s.T().Setenv("GOPHK_TOKEN", "envtoken")
	s.T().Setenv("GOPHK_SYNC_INTERVAL", "1m")

	cfg := validClientConfig()
	s.NoError(MergeClientEnv(&cfg))

	s.Equal("https://prod.example.com", cfg.ServerAddr)
	s.Equal("envtoken", cfg.Token)
	s.Equal(1*time.Minute, cfg.SyncInterval)
}

func (s *EnvSuite) TestMergeServerEnv_InvalidTokenTTL() {
	s.T().Setenv("GOPHK_TOKEN_TTL", "not-a-duration")
	cfg := validServerConfig()
	s.ErrorIs(MergeServerEnv(&cfg), ErrConfigInvalid)
}

func (s *EnvSuite) TestMergeClientEnv_InvalidSyncInterval() {
	s.T().Setenv("GOPHK_SYNC_INTERVAL", "not-a-duration")
	cfg := validClientConfig()
	s.ErrorIs(MergeClientEnv(&cfg), ErrConfigInvalid)
}

// validServerConfig returns a ServerConfig that passes ValidateServer.
func validServerConfig() ServerConfig {
	return ServerConfig{
		ListenAddr:      ":8080",
		StorageType:     StorageMemory,
		TokenTTL:        24 * time.Hour,
		RateLimitMax:    100,
		RateLimitWindow: time.Minute,
		DataLimit:       1 << 20,
	}
}

// validClientConfig returns a ClientConfig that passes ValidateClient.
func validClientConfig() ClientConfig {
	return ClientConfig{
		ServerAddr:   "http://localhost:8080",
		StorageType:  StorageMemory,
		SyncInterval: 5 * time.Minute,
		HTTPTimeout:  30 * time.Second,
	}
}
