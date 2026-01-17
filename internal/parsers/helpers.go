package parsers

import "sync"

// Global parse function reference - set by main parser
var (
	parseJSONGlobal func(p ParserInterface) (interface{}, error)
	initOnce        sync.Once
)

// SetParseJSONGlobal sets the global JSON parse function
// This function is thread-safe and ensures the function is set only once
func SetParseJSONGlobal(fn func(p ParserInterface) (interface{}, error)) {
	initOnce.Do(func() {
		parseJSONGlobal = fn
	})
}

// Helper functions for internal use
func callParseJSON(p ParserInterface) (interface{}, error) {
	if parseJSONGlobal != nil {
		return parseJSONGlobal(p)
	}
	return "", nil
}

func callParseString(p ParserInterface) (interface{}, error) {
	if ParseString != nil {
		return ParseString(p)
	}
	return "", nil
}

func callParseArray(p ParserInterface) (interface{}, error) {
	if ParseArray != nil {
		return ParseArray(p)
	}
	return []interface{}{}, nil
}

func callParseObject(p ParserInterface) (interface{}, error) {
	if ParseObject != nil {
		return ParseObject(p)
	}
	return map[string]interface{}{}, nil
}
