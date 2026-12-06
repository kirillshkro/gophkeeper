package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// DefaultSuite holds tests for the default server configuration.
type DefaultSuite struct {
	suite.Suite
}

func TestDefaultSuite(t *testing.T) {
	suite.Run(t, new(DefaultSuite))
}

// TestDefaultServerConfig checks that the default configuration is valid and
// matches the defaults of LoadServerConfig.
func (s *DefaultSuite) TestDefaultServerConfig() {
	cfg := DefaultServerConfig()

	s.NoError(ValidateServer(cfg))

	expected := ServerConfig{
		ListenAddr:      ":8080",
		StorageType:     StorageMemory,
		Format:          FormatJSON,
		TokenTTL:        24 * time.Hour,
		RateLimitMax:    100,
		RateLimitWindow: time.Minute,
		DataLimit:       1 << 20,
	}
	s.Equal(expected, cfg)
}
