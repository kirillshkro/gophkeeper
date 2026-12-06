package version

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// VersionSuite is a testify suite for the version package.
type VersionSuite struct {
	suite.Suite
}

// TestVersionSuite runs the VersionSuite tests.
func TestVersionSuite(t *testing.T) {
	suite.Run(t, &VersionSuite{})
}

// TestVersion_Defaults checks that the default build information (no
// -ldflags) returns the version "0.0.0" and an empty build date and commit.
func (s *VersionSuite) TestVersion_Defaults() {
	s.Equal("0.0.0", Version())
	s.Equal("", BuildDate())
	s.Equal("", BuildCommit())
}

// TestVersion_Set checks that the values set through -ldflags are returned
// by the accessors and the display functions.
func (s *VersionSuite) TestVersion_Set() {
	oldVersion, oldDate, oldCommit := version, buildDate, buildCommit
	defer func() {
		version, buildDate, buildCommit = oldVersion, oldDate, oldCommit
	}()

	version = "1.2.3"
	buildDate = "2026-01-01"
	buildCommit = "abc1234"

	s.Equal("1.2.3", Version())
	s.Equal("2026-01-01", BuildDate())
	s.Equal("abc1234", BuildCommit())
	s.Equal("gophkeeper v1.2.3 (built 2026-01-01, commit abc1234)", String())
	s.Equal("gophkeeper v1.2.3", Short())
}

// TestVersion_DateOnly checks that String omits the commit when it is not
// set and Short always returns the version only.
func (s *VersionSuite) TestVersion_DateOnly() {
	oldVersion, oldDate, oldCommit := version, buildDate, buildCommit
	defer func() {
		version, buildDate, buildCommit = oldVersion, oldDate, oldCommit
	}()

	version = "0.1.0"
	buildDate = "2026-01-01"
	buildCommit = ""

	s.Equal("gophkeeper v0.1.0 (built 2026-01-01)", String())
	s.Equal("gophkeeper v0.1.0", Short())
}

// TestVersion_PreRelease checks that pre-release and build meta tags are
// returned as-is (semantic versioning).
func (s *VersionSuite) TestVersion_PreRelease() {
	oldVersion := version
	defer func() { version = oldVersion }()

	version = "1.0.0-rc.1+build5"
	s.Equal("1.0.0-rc.1+build5", Version())
	s.Equal("gophkeeper v1.0.0-rc.1+build5", Short())
}
