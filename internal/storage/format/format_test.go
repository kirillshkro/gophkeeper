// Package format — tests for the Format type (serialization format
// selection and validation).
package format

import (
	"errors"
	"testing"
)

// TestFormat_IsKnown checks whether the format is one of the supported
// formats.
func TestFormat_IsKnown(t *testing.T) {
	t.Helper()
	tests := []struct {
		name   string
		format Format
		want   bool
	}{
		{"json", FormatJSON, true},
		{"binary", FormatBinary, true},
		{"unknown", Format("unknown"), false},
		{"empty", Format(""), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.format.IsKnown(); got != tt.want {
				t.Fatalf("IsKnown() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestFormat_String checks the string representation of the format.
func TestFormat_String(t *testing.T) {
	t.Helper()
	tests := []struct {
		name   string
		format Format
		want   string
	}{
		{"json", FormatJSON, "json"},
		{"binary", FormatBinary, "binary"},
		{"custom", Format("custom"), "custom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.format.String(); got != tt.want {
				t.Fatalf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestFormat_Validate checks that known formats pass validation and that
// unknown formats return ErrConfigInvalid.
func TestFormat_Validate(t *testing.T) {
	t.Helper()
	tests := []struct {
		name      string
		format    Format
		wantError error
	}{
		{"json", FormatJSON, nil},
		{"binary", FormatBinary, nil},
		{"unknown", Format("unknown"), ErrConfigInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.format.Validate()
			if tt.wantError == nil {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Validate() = %v, want %v", err, tt.wantError)
			}
		})
	}
}
