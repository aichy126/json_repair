package parsers

// This file provides exported wrappers for the internal parsers.
// These are called by the main Parser in parser.go.

// ParseString is the string parser function reference
var ParseString func(p ParserInterface) (interface{}, error)

// ParseArray is the array parser function reference
var ParseArray func(p ParserInterface) (interface{}, error)

// ParseObject is the object parser function reference
var ParseObject func(p ParserInterface) (interface{}, error)
