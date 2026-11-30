package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// LoaderSuite holds tests for config loading from INI files.
type LoaderSuite struct {
	suite.Suite
	tmpDir string
}

// SetupTest creates a temporary directory for each test.
func (s *LoaderSuite) SetupTest() {
	s.tmpDir = os.TempDir()
}

func (*LoaderSuite) TearDownTest() {
}

func TestLoaderSuite(t *testing.T) {
	suite.Run(t, new(LoaderSuite))
}

// -----------------------------------------------------------------------
// LoadServerConfig tests
// -----------------------------------------------------------------------

func (s *LoaderSuite) TestLoadServerConfig_Valid() {
	path := s.writeINI("[server]\nlisten_addr = :9090\ntoken_ttl = 2h\n\n[storage]\ntype = sql\npath = /tmp/db\n\n[tls]\ncert = /tmp/cert.pem\nkey = /tmp/key.pem\n")
	cfg, err := LoadServerConfig(path)
	s.NoError(err)
	s.Equal(":9090", cfg.ListenAddr)
	s.Equal(StorageSQL, cfg.StorageType)
	s.Equal("/tmp/db", cfg.StoragePath)
	s.Equal("/tmp/cert.pem", cfg.TLSCert)
	s.Equal("/tmp/key.pem", cfg.TLSKey)
}

func (s *LoaderSuite) TestLoadServerConfig_MissingFile() {
	_, err := LoadServerConfig("/nonexistent/path.ini")
	s.ErrorIs(err, ErrConfigMissing)
}

func (s *LoaderSuite) TestLoadServerConfig_Defaults() {
	path := s.writeINI("[storage]\ntype = memory\n")
	cfg, err := LoadServerConfig(path)
	s.NoError(err)
	s.Equal(":8080", cfg.ListenAddr)
	s.Equal(24*time.Hour, cfg.TokenTTL)
	s.Equal(100, cfg.RateLimitMax)
	s.Equal(time.Minute, cfg.RateLimitWindow)
	s.Equal(int64(1<<20), cfg.DataLimit)
	s.Equal(StorageMemory, cfg.StorageType)
}

// -----------------------------------------------------------------------
// LoadClientConfig tests
// -----------------------------------------------------------------------

func (s *LoaderSuite) TestLoadClientConfig_Valid() {
	path := s.writeINI("[client]\nserver_addr = https://example.com\nsync_interval = 10m\nhttp_timeout = 15s\n\n[storage]\ntype = file\npath = /tmp/items.json\nformat = json\n\n[auth]\ntoken = secret123\n")
	cfg, err := LoadClientConfig(path)
	s.NoError(err)
	s.Equal("https://example.com", cfg.ServerAddr)
	s.Equal(10*time.Minute, cfg.SyncInterval)
	s.Equal(15*time.Second, cfg.HTTPTimeout)
	s.Equal(StorageFile, cfg.StorageType)
	s.Equal("/tmp/items.json", cfg.StoragePath)
	s.Equal("secret123", cfg.Token)
}

func (s *LoaderSuite) TestLoadClientConfig_MissingFile() {
	_, err := LoadClientConfig("/nonexistent/path.ini")
	s.ErrorIs(err, ErrConfigMissing)
}

func (s *LoaderSuite) TestLoadClientConfig_Defaults() {
	path := s.writeINI("[storage]\ntype = memory\n")
	cfg, err := LoadClientConfig(path)
	s.NoError(err)
	s.Equal("http://localhost:8080", cfg.ServerAddr)
	s.Equal(5*time.Minute, cfg.SyncInterval)
	s.Equal(30*time.Second, cfg.HTTPTimeout)
	s.Equal("", cfg.Token)
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// writeINI writes content to a temporary file and returns its path.
func (s *LoaderSuite) writeINI(content string) string {
	path := filepath.Join(s.tmpDir, "test.ini")
	err := os.WriteFile(path, []byte(content), 0644)
	s.NoError(err)
	return path
}
