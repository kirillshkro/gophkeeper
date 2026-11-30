package config

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// TypeSuite holds tests for the config types (StorageType, Format, errors).
type TypeSuite struct {
	suite.Suite
}

func TestTypeSuite(t *testing.T) {
	suite.Run(t, new(TypeSuite))
}

// -----------------------------------------------------------------------
// StorageType tests
// -----------------------------------------------------------------------

func (s *TypeSuite) TestStorageType_IsKnown() {
	s.True(StorageSQL.IsKnown())
	s.True(StorageFile.IsKnown())
	s.True(StorageMemory.IsKnown())
	s.False(StorageType("unknown").IsKnown())
	s.False(StorageType("").IsKnown())
}

// -----------------------------------------------------------------------
// Format tests
// -----------------------------------------------------------------------

func (s *TypeSuite) TestFormat_IsKnown() {
	s.True(FormatJSON.IsKnown())
	s.True(FormatBinary.IsKnown())
	s.False(Format("unknown").IsKnown())
	s.False(Format("").IsKnown())
}
