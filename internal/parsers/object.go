package parsers

import (
	"github.com/aichy126/json_repair/internal/errors"
	"github.com/aichy126/json_repair/internal/utils"
)

// getContextAt returns a context string around the given position
func getContextAt(p ParserInterface, offset int) string {
	input := p.GetInput()
	if offset < 0 || offset >= len(input) {
		return ""
	}
	start := offset - 10
	if start < 0 {
		start = 0
	}
	end := offset + 10
	if end > len(input) {
		end = len(input)
	}
	return string(input[start:end])
}

// ParseObjectImpl is the actual implementation
func ParseObjectImpl(p ParserInterface) (interface{}, error) {
	return parseObjectInternal(p)
}

// parseObjectInternal parses a JSON object, handling missing quotes, colons, and other structural issues.
func parseObjectInternal(p ParserInterface) (interface{}, error) {
	obj := make(map[string]interface{})
	startIndex := p.GetIndex()

	for {
		char, exists := p.GetCharAt(0)
		if !exists {
			char = '}'
		}
		if char == '}' {
			break
		}

		// Skip whitespaces
		p.SkipWhitespaces()

		// Handle stray colons
		if char, exists := p.GetCharAt(0); exists && char == ':' {
			p.GetLogger().Log("Found unexpected colon before key, skipping", p.GetIndex(), "")
			p.SetIndex(p.GetIndex() + 1)
		}

		// Parse the key
		p.GetContext().Push(ContextObjectKey)

		var key string
		for {
			_ = p.GetIndex() // Save rollback position if needed

			// Check for array at object key position
			if char, exists := p.GetCharAt(0); exists && char == '[' && key == "" {
				// Check if previous key's value is an array
				if len(obj) > 0 {
					var lastKey string
					for k := range obj {
						lastKey = k // Get any key (map iteration order is random)
					}
					if lastArr, ok := obj[lastKey].([]interface{}); ok {
						// Parse and merge arrays
						p.SetIndex(p.GetIndex() + 1)
						newArr, err := callParseArray(p)
						if err != nil {
							return nil, err
						}
						if newArrSlice, ok := newArr.([]interface{}); ok {
							obj[lastKey] = append(lastArr, newArrSlice...)
						}
						p.SkipWhitespaces()
						if char, exists := p.GetCharAt(0); exists && char == ',' {
							p.SetIndex(p.GetIndex() + 1)
						}
						p.SkipWhitespaces()
						continue
					}
				}
			}

			rawKey, err := callParseString(p)
			if err != nil {
				return nil, err
			}

			if strKey, ok := rawKey.(string); ok {
				key = strKey
			}

			if key == "" {
				p.SkipWhitespaces()
			}

			char, exists := p.GetCharAt(0)
			if key != "" || (key == "" && exists && (char == ':' || char == '}')) {
				// Empty keys trigger error in strict mode
				if key == "" && p.IsStrict() {
					return nil, errors.NewParseError(errors.ErrEmptyKey, p.GetIndex(), getContextAt(p, p.GetIndex()))
				}
				break
			}
		}

		// Check for duplicate keys in strict mode
		// This check should happen for all objects, regardless of nesting context
		if p.IsStrict() {
			if _, exists := obj[key]; exists {
				return nil, errors.NewParseError(errors.ErrDuplicateKey, p.GetIndex(), getContextAt(p, p.GetIndex()))
			}
		}

		p.SkipWhitespaces()

		// Check for end of object
		if char, exists := p.GetCharAt(0); !exists || char == '}' {
			continue
		}

		// Expect colon
		if char, exists := p.GetCharAt(0); !exists || char != ':' {
			if p.IsStrict() {
				return nil, errors.NewParseError(errors.ErrMissingColon, p.GetIndex(), getContextAt(p, p.GetIndex()))
			}
			p.GetLogger().Log("Missing colon after object key", p.GetIndex(), "")
		} else {
			p.SetIndex(p.GetIndex() + 1) // Skip colon
		}

		p.GetContext().Reset()
		p.GetContext().Push(ContextObjectValue)
		p.SkipWhitespaces()

		// Parse the value
		var value interface{}
		char, exists = p.GetCharAt(0)
		if exists && (char == ',' || char == '}') {
			p.GetLogger().Log("Found stray comma or brace, treating as empty value", p.GetIndex(), "")
			value = ""
		} else {
			var err error
			value, err = callParseJSON(p)
			if err != nil {
				return nil, err
			}
		}

		// Check for empty values in strict mode
		if value == "" && p.IsStrict() {
			if char, exists := p.GetCharAt(-1); !exists || !utils.IsStringDelimiter(char) {
				return nil, errors.NewParseError(errors.ErrEmptyValue, p.GetIndex(), getContextAt(p, p.GetIndex()))
			}
		}

		p.GetContext().Reset()
		obj[key] = value

		// Handle trailing commas and quotes
		if char, exists := p.GetCharAt(0); exists && (char == ',' || char == '\'' || char == '"') {
			p.SetIndex(p.GetIndex() + 1)
		}

		// Check for array closing while in object
		if char, exists := p.GetCharAt(0); exists && char == ']' && p.GetContext().Contains(ContextArray) {
			p.GetLogger().Log("Found array closing bracket in object, ending object", p.GetIndex(), "")
			p.SetIndex(p.GetIndex() - 1)
			break
		}

		p.SkipWhitespaces()
	}

	p.SetIndex(p.GetIndex() + 1) // Skip closing }

	// If object is empty but took more than 2 chars, try parsing as array
	if len(obj) == 0 && p.GetIndex()-startIndex > 2 {
		if p.IsStrict() {
			return nil, errors.NewParseError(errors.ErrEmptyObjectWithExtra, p.GetIndex(), getContextAt(p, p.GetIndex()))
		}
		p.GetLogger().Log("Empty object with extra characters, trying as array", p.GetIndex(), "")
		p.SetIndex(startIndex)
		return callParseArray(p)
	}

	// Check for additional key-value pairs after closing brace
	if !p.GetContext().IsEmpty() {
		// Handle extra closing brace
		if char, exists := p.GetCharAt(0); exists && char == '}' &&
			p.GetContext().Current() != ContextObjectKey &&
			p.GetContext().Current() != ContextObjectValue {
			p.GetLogger().Log("Skipping extra closing brace", p.GetIndex(), "")
			p.SetIndex(p.GetIndex() + 1)
		}
		return obj, nil
	}

	// Look for comma and more key-value pairs (object continuation)
	p.SkipWhitespaces()
	if char, exists := p.GetCharAt(0); !exists || char != ',' {
		return obj, nil
	}

	p.SetIndex(p.GetIndex() + 1)
	p.SkipWhitespaces()

	if char, exists := p.GetCharAt(0); !exists || !utils.IsStringDelimiter(char) {
		return obj, nil
	}

	if !p.IsStrict() {
		p.GetLogger().Log("Found continuation of object after closing brace", p.GetIndex(), "")
		additionalObj, err := callParseObject(p)
		if err != nil {
			return nil, err
		}

		if addMap, ok := additionalObj.(map[string]interface{}); ok {
			for k, v := range addMap {
				obj[k] = v
			}
		}
	}

	return obj, nil
}
