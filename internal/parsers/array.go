package parsers

import (
	"github.com/aichy126/json_repair/internal/utils"
)

// ParseArrayImpl is the actual implementation
func ParseArrayImpl(p ParserInterface) (interface{}, error) {
	return parseArrayInternal(p)
}

// parseArrayInternal parses a JSON array, handling missing brackets, quotes, and other common issues.
func parseArrayInternal(p ParserInterface) (interface{}, error) {
	arr := make([]interface{}, 0)
	p.GetContext().Push(ContextArray)

	char, exists := p.GetCharAt(0)
	for exists && char != ']' && char != '}' {
		p.SkipWhitespaces()
		char, exists = p.GetCharAt(0)
		if !exists || char == ']' || char == '}' {
			break
		}

		var value interface{}
		var err error

		// Check if this is a string that might be an object
		if utils.IsStringDelimiter(char) {
			// Look ahead to see if this is an object (has ':' after closing quote)
			idx := 1
			idx = p.SkipToCharacter([]rune{char}, idx)
			idx = p.ScrollWhitespaces(idx + 1)

			if nextChar, exists := p.GetCharAt(idx); exists && nextChar == ':' {
				// This is an object, not a string
				value, err = callParseObject(p)
			} else {
				value, err = callParseString(p)
			}
		} else {
			// Parse using the main JSON parser
			value, err = callParseJSON(p)
		}

		if err != nil {
			return nil, err
		}

		// Skip empty values unless they're valid
		if utils.IsStrictlyEmpty(value) {
			if char, exists := p.GetCharAt(0); !exists || (char != ']' && char != ',') {
				p.SetIndex(p.GetIndex() + 1)
			}
		} else if stringVal, ok := value.(string); ok && stringVal == "..." {
			prevChar, _ := p.GetCharAt(-1)
			if prevChar == '.' {
				// Skip ellipsis
				p.GetLogger().Log("Found ellipsis in array, skipping", p.GetIndex(), "")
			}
		} else {
			arr = append(arr, value)
		}

		// Skip whitespace and commas
		char, exists = p.GetCharAt(0)
		for exists && char != ']' && (utils.IsWhitespace(char) || char == ',') {
			p.SetIndex(p.GetIndex() + 1)
			char, exists = p.GetCharAt(0)
		}
	}

	// Handle missing closing bracket
	if char != ']' {
		p.GetLogger().Log("Array missing closing bracket", p.GetIndex(), "")
	} else {
		p.SetIndex(p.GetIndex() + 1) // Skip ]
	}

	p.GetContext().Reset()
	return arr, nil
}
