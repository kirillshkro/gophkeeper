package main

import (
	"github.com/kirillshkro/gophkeeper/internal/config"
)

// ---------------------------------------------------------------------------
// loadConfig() — configuration loading from file, flags and environment.
// ---------------------------------------------------------------------------

// TestServer_LoadConfig_Defaults checks that loadConfig returns the default
// configuration when neither a file nor flags are set.
func (s *ServerSuite) TestServer_LoadConfig_Defaults() {
	cfg, err := loadConfigWithArgs(nil)
	s.Require().NoError(err)
	s.Equal(config.DefaultServerConfig(), *cfg)
}

// TestServer_LoadConfig_File checks that loadConfig reads the configuration
// from the INI file.
func (s *ServerSuite) TestServer_LoadConfig_File() {
	path := s.writeINI("[server]\nlisten_addr = 127.0.0.1:8081\n[storage]\ntype = file\npath = /tmp/gophkeeper\nformat = json\n")

	cfg, err := loadConfigWithArgs([]string{"-config", path})
	s.Require().NoError(err)
	s.Equal("127.0.0.1:8081", cfg.ListenAddr)
	s.Equal(config.StorageFile, cfg.StorageType)
	s.Equal("/tmp/gophkeeper", cfg.StoragePath)
	s.Equal(config.FormatJSON, cfg.Format)
}

// TestServer_LoadConfig_MissingFile checks that loadConfig returns
// ErrConfigLoadFailed when the configuration file is missing.
func (s *ServerSuite) TestServer_LoadConfig_MissingFile() {
	_, err := loadConfigWithArgs([]string{"-config", "/nonexistent/config.ini"})
	s.ErrorIs(err, ErrConfigLoadFailed)
}

// TestServer_LoadConfig_InvalidFile checks that loadConfig returns
// ErrConfigLoadFailed when the configuration file is invalid.
func (s *ServerSuite) TestServer_LoadConfig_InvalidFile() {
	path := s.writeINI("[server]\ntoken_ttl = not-a-duration\n")

	_, err := loadConfigWithArgs([]string{"-config", path})
	s.ErrorIs(err, ErrConfigLoadFailed)
}

// TestServer_LoadConfig_Flags checks that flags override the file values.
func (s *ServerSuite) TestServer_LoadConfig_Flags() {
	path := s.writeINI("[server]\nlisten_addr = 127.0.0.1:8081\n")

	cfg, err := loadConfigWithArgs([]string{"-config", path, "-listen_addr", "127.0.0.1:8082"})
	s.Require().NoError(err)
	s.Equal("127.0.0.1:8082", cfg.ListenAddr)
}

// TestServer_LoadConfig_Env checks that environment variables override the
// file values.
func (s *ServerSuite) TestServer_LoadConfig_Env() {
	path := s.writeINI("[server]\nlisten_addr = 127.0.0.1:8081\n")
	s.T().Setenv("GOPHK_SERVER_ADDR", "127.0.0.1:8083")

	cfg, err := loadConfigWithArgs([]string{"-config", path})
	s.Require().NoError(err)
	s.Equal("127.0.0.1:8083", cfg.ListenAddr)
}

// TestServer_LoadConfig_InvalidFlag checks that loadConfig returns an error
// when a flag value cannot be parsed.
func (s *ServerSuite) TestServer_LoadConfig_InvalidFlag() {
	_, err := loadConfigWithArgs([]string{"-token_ttl", "not-a-duration"})
	s.ErrorIs(err, ErrConfigLoadFailed)
}
