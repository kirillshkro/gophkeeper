package format

import (
	"fmt"
)

// Format is the serialization format of the storage.
type Format string

const (
	// FormatJSON stores the items in a JSON document.
	FormatJSON Format = "json"
	// FormatBinary stores the items in a compact binary format.
	FormatBinary Format = "binary"
)

// IsKnown reports whether the format is one of the supported formats.
func (f Format) IsKnown() bool {
	return f == FormatJSON || f == FormatBinary
}

// String implements the Stringer interface.
func (f Format) String() string { return string(f) }

// Validate checks that the format is known. It returns ErrConfigInvalid
// otherwise.
func (f Format) Validate() error {
	if !f.IsKnown() {
		return fmt.Errorf("%w: unknown format %s", ErrConfigInvalid, f)
	}
	return nil
}
