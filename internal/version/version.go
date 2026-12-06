// Package version provides the build information of GophKeeper: the version
// number and the build date. It is a helper package without business logic.
//
// The values are set at build time with the -ldflags flag, for example:
//
//	go build -ldflags "-X internal/version.version=v1.2.3 \
//	-X internal/version.buildDate=2026-01-01 \
//	-X internal/version.buildCommit=abc1234" ./cmd/client
//
// When the flags are not passed the build uses the zero values (version
// "0.0.0" and an empty build date), which is suitable for development runs.
package version

// version is the version number in the semantic versioning format
// (MAJOR.MINOR.PATCH, optionally with a pre-release or a build meta). It is
// set through -ldflags -X internal/version.version=... at build time.
var version = "0.0.0"

// buildDate is the build date in the ISO 8601 format (YYYY-MM-DD). It is set
// through -ldflags -X internal/version.buildDate=... at build time.
var buildDate = ""

// buildCommit is the git commit hash the binary was built from. It is set
// through -ldflags -X internal/version.buildCommit=... at build time and is
// empty when it is not available at build time.
var buildCommit = ""

// Version returns the version number of the build
// (MAJOR.MINOR.PATCH, optionally with a pre-release or a build meta).
func Version() string {
	return version
}

// BuildDate returns the build date in the ISO 8601 format (YYYY-MM-DD) or an
// empty string when it is not set at build time.
func BuildDate() string {
	return buildDate
}

// BuildCommit returns the git commit hash the binary was built from or an
// empty string when it is not set at build time.
func BuildCommit() string {
	return buildCommit
}

// String returns the full display of the build: the version, the build date
// and the commit, joined by parentheses and separated from the version with
// a space. The empty parts (date, commit) are omitted, so a development build
// without the flags returns just the version.
func String() string {
	out := "gophkeeper v" + version
	if buildDate != "" {
		out += " (built " + buildDate
		if buildCommit != "" {
			out += ", commit " + buildCommit
		}
		out += ")"
	}
	return out
}

// Short returns the shortened display of the build: the version only.
func Short() string {
	return "gophkeeper v" + version
}
