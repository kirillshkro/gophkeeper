package config

import (
	"flag"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// FlagsSuite holds tests for CLI flag merging.
type FlagsSuite struct {
	suite.Suite
}

func TestFlagsSuite(t *testing.T) {
	suite.Run(t, new(FlagsSuite))
}

// parseFlags creates a flag set where every name in names is defined as a
// string flag and parses args on it. It returns the flag set and the parse
// error. Only the arguments given in args count as changed.
func parseFlags(names []string, args []string) (*flag.FlagSet, error) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	for _, name := range names {
		fs.StringVar(new(string), name, "", "")
	}
	return fs, fs.Parse(args)
}

func (s *FlagsSuite) TestMergeServerFlags_Changed() {
	flags, err := parseFlags(
		[]string{"listen_addr", "token_ttl", "rate_limit_max", "rate_limit_window", "data_limit", "storage_type", "storage_path", "storage_format", "tls_cert", "tls_key"},
		[]string{
			"-listen_addr", ":3000",
			"-token_ttl", "2h",
			"-rate_limit_max", "50",
			"-rate_limit_window", "10s",
			"-data_limit", "1048576",
			"-storage_type", "sql",
			"-storage_path", "/tmp/db",
			"-storage_format", "json",
			"-tls_cert", "/tmp/cert.pem",
			"-tls_key", "/tmp/key.pem",
		})
	s.NoError(err)

	cfg := validServerConfig()
	s.NoError(MergeServerFlags(&cfg, flags))

	s.Equal(":3000", cfg.ListenAddr)
	s.Equal(2*time.Hour, cfg.TokenTTL)
	s.Equal(50, cfg.RateLimitMax)
	s.Equal(10*time.Second, cfg.RateLimitWindow)
	s.Equal(int64(1048576), cfg.DataLimit)
	s.Equal(StorageSQL, cfg.StorageType)
	s.Equal("/tmp/db", cfg.StoragePath)
	s.Equal(FormatJSON, cfg.Format)
	s.Equal("/tmp/cert.pem", cfg.TLSCert)
	s.Equal("/tmp/key.pem", cfg.TLSKey)
}

// Unchanged flags must not override the current config values, so the
// priority flags > environment variables > file is preserved.
func (s *FlagsSuite) TestMergeServerFlags_Unchanged() {
	flags, err := parseFlags([]string{"listen_addr", "token_ttl"}, []string{})
	s.NoError(err)

	cfg := validServerConfig()
	s.NoError(MergeServerFlags(&cfg, flags))

	s.Equal(":8080", cfg.ListenAddr)
	s.Equal(24*time.Hour, cfg.TokenTTL)
}

func (s *FlagsSuite) TestMergeServerFlags_InvalidTokenTTL() {
	flags, err := parseFlags([]string{"token_ttl"}, []string{"-token_ttl", "foo"})
	s.NoError(err)

	cfg := validServerConfig()
	s.ErrorIs(MergeServerFlags(&cfg, flags), ErrConfigInvalid)
}

func (s *FlagsSuite) TestMergeClientFlags_Changed() {
	flags, err := parseFlags(
		[]string{"server_addr", "storage_type", "storage_path", "storage_format", "token", "sync_interval", "http_timeout"},
		[]string{
			"-server_addr", "https://prod.example.com",
			"-storage_type", "file",
			"-storage_path", "/tmp/items.json",
			"-storage_format", "json",
			"-token", "flagtoken",
			"-sync_interval", "1m",
			"-http_timeout", "10s",
		})
	s.NoError(err)

	cfg := validClientConfig()
	s.NoError(MergeClientFlags(&cfg, flags))

	s.Equal("https://prod.example.com", cfg.ServerAddr)
	s.Equal(StorageFile, cfg.StorageType)
	s.Equal("/tmp/items.json", cfg.StoragePath)
	s.Equal(FormatJSON, cfg.Format)
	s.Equal("flagtoken", cfg.Token)
	s.Equal(1*time.Minute, cfg.SyncInterval)
	s.Equal(10*time.Second, cfg.HTTPTimeout)
}

func (s *FlagsSuite) TestMergeClientFlags_InvalidHTTPTimeout() {
	flags, err := parseFlags([]string{"http_timeout"}, []string{"-http_timeout", "bar"})
	s.NoError(err)

	cfg := validClientConfig()
	s.ErrorIs(MergeClientFlags(&cfg, flags), ErrConfigInvalid)
}
