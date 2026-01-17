package errors

import (
	"errors"
	"fmt"
)

// Predefined errors for strict mode violations.
var (
	// ErrDuplicateKey is returned when a duplicate key is found in strict mode.
	ErrDuplicateKey = errors.New("duplicate key found in strict mode")

	// ErrEmptyKey is returned when an empty key is found in strict mode.
	ErrEmptyKey = errors.New("empty key found in strict mode")

	// ErrMissingColon is returned when a colon is missing after a key in strict mode.
	ErrMissingColon = errors.New("missing ':' after key in strict mode")

	// ErrEmptyValue is returned when an empty value is found in strict mode.
	ErrEmptyValue = errors.New("empty value found in strict mode")

	// ErrMultipleTopLevel is returned when multiple top-level elements are found in strict mode.
	ErrMultipleTopLevel = errors.New("multiple top-level JSON elements found in strict mode")

	// ErrInvalidJSON is returned when the JSON structure is fundamentally invalid.
	ErrInvalidJSON = errors.New("invalid JSON structure")

	// ErrDoubledQuotes is returned when doubled quotes are found followed by another quote in strict mode.
	ErrDoubledQuotes = errors.New("doubled quotes followed by another quote in strict mode")

	// ErrEmptyObjectWithExtra is returned when an empty object contains extra characters in strict mode.
	ErrEmptyObjectWithExtra = errors.New("empty object with extra characters in strict mode")
)

// ParseError represents an error that occurred during JSON parsing.
// It includes the position where the error occurred and surrounding context.
type ParseError struct {
	// Err is the underlying error
	Err error
	// Offset is the character position where the error occurred
	Offset int
	// Context is a snippet of the JSON around the error location
	Context string
}

// Error implements the error interface.
func (e *ParseError) Error() string {
	if e.Context != "" {
		return fmt.Sprintf("%s at offset %d (context: %q)", e.Err, e.Offset, e.Context)
	}
	return fmt.Sprintf("%s at offset %d", e.Err, e.Offset)
}

// Unwrap returns the underlying error.
func (e *ParseError) Unwrap() error {
	return e.Err
}

// NewParseError creates a new ParseError with the given parameters.
func NewParseError(err error, offset int, context string) *ParseError {
	return &ParseError{
		Err:     err,
		Offset:  offset,
		Context: context,
	}
}
