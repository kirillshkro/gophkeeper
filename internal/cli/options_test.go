// This file contains the tests for the flag parsing (ParseFlags, NewFlagSet).
package cli

import (
	"flag"
)

// TestParseFlags verifies the parsing of the flags and the positional
// arguments.
func (s *CLISuite) TestParseFlags() {
	// empty command line: all options are zero.
	fs := NewFlagSet()
	s.Require().NoError(fs.Parse(nil))
	opts := ParseFlags(fs)
	s.Empty(opts.Command)
	s.Empty(opts.Args)
	s.False(opts.Help)
	s.False(opts.Version)
	s.Empty(opts.Login)
	s.Empty(opts.Password)
	s.Empty(opts.DisplayName)
	s.Empty(opts.Email)
	s.Empty(opts.ItemType)
	s.Empty(opts.Content)

	// every flag and the positional arguments.
	fs = NewFlagSet()
	s.Require().NoError(fs.Parse([]string{
		"-help", "-v",
		"-login", "alice", "-password", "secret",
		"-display_name", "Alice", "-email", "alice@example.com",
		"-type", "text", "-content", "hello",
		"add", "extra", "arg",
	}))
	opts = ParseFlags(fs)
	s.True(opts.Help)
	s.True(opts.Version)
	s.Equal("alice", opts.Login)
	s.Equal("secret", opts.Password)
	s.Equal("Alice", opts.DisplayName)
	s.Equal("alice@example.com", opts.Email)
	s.Equal("text", opts.ItemType)
	s.Equal("hello", opts.Content)
	s.Equal("add", opts.Command)
	s.Equal([]string{"extra", "arg"}, opts.Args)

	// the -version flag is an alias of -v.
	fs = NewFlagSet()
	s.Require().NoError(fs.Parse([]string{"-version", "version"}))
	opts = ParseFlags(fs)
	s.True(opts.Version)
	s.Equal("version", opts.Command)
}

// TestParseFlagsUnregisteredFlags verifies that ParseFlags does not panic
// when the flag set does not contain the expected flags.
func (s *CLISuite) TestParseFlagsUnregisteredFlags() {
	fs := flag.NewFlagSet("empty", flag.ContinueOnError)
	s.Require().NoError(fs.Parse([]string{"register", "x"}))
	opts := ParseFlags(fs)
	s.Equal("register", opts.Command)
	s.Equal([]string{"x"}, opts.Args)
	s.False(opts.Help)
	s.False(opts.Version)
	s.Empty(opts.Login)
	s.Empty(opts.Password)
	s.Empty(opts.DisplayName)
	s.Empty(opts.Email)
	s.Empty(opts.ItemType)
	s.Empty(opts.Content)
}

// TestNewFlagSet verifies that the flag set registers every flag with the
// expected defaults.
func (s *CLISuite) TestNewFlagSet() {
	fs := NewFlagSet()
	n := 0
	fs.VisitAll(func(f *flag.Flag) { n++ })
	s.Equal(9, n)
	for _, name := range []string{
		"help", "v", "version", "login", "password",
		"display_name", "email", "type", "content",
	} {
		s.NotNil(fs.Lookup(name), "the flag %q must be registered", name)
	}
}
