package json_repair

import (
	"github.com/aichy126/json_repair/internal/errors"
)

// Re-export error types and functions from internal/errors package
// This allows external users to access errors from the main package

var (
	// ErrDuplicateKey is returned when a duplicate key is found in strict mode.
	ErrDuplicateKey = errors.ErrDuplicateKey

	// ErrEmptyKey is returned when an empty key is found in strict mode.
	ErrEmptyKey = errors.ErrEmptyKey

	// ErrMissingColon is returned when a colon is missing after a key in strict mode.
	ErrMissingColon = errors.ErrMissingColon

	// ErrEmptyValue is returned when an empty value is found in strict mode.
	ErrEmptyValue = errors.ErrEmptyValue

	// ErrMultipleTopLevel is returned when multiple top-level elements are found in strict mode.
	ErrMultipleTopLevel = errors.ErrMultipleTopLevel

	// ErrInvalidJSON is returned when the JSON structure is fundamentally invalid.
	ErrInvalidJSON = errors.ErrInvalidJSON

	// ErrDoubledQuotes is returned when doubled quotes are found followed by another quote in strict mode.
	ErrDoubledQuotes = errors.ErrDoubledQuotes

	// ErrEmptyObjectWithExtra is returned when an empty object contains extra characters in strict mode.
	ErrEmptyObjectWithExtra = errors.ErrEmptyObjectWithExtra
)

// ParseError is re-exported from internal/errors
type ParseError = errors.ParseError

// NewParseError is re-exported from internal/errors
var NewParseError = errors.NewParseError
