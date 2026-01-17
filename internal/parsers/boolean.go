package parsers

import "strings"

// ParseBooleanOrNull attempts to parse a boolean (true, false) or null value.
// Returns the parsed value or an empty string if parsing fails.
func ParseBooleanOrNull(p ParserInterface) (interface{}, error) {
	char, exists := p.GetCharAt(0)
	if !exists {
		return "", nil
	}

	// Map of expected values
	valueMap := map[rune]struct {
		expected string
		value    interface{}
	}{
		't': {"true", true},
		'f': {"false", false},
		'n': {"null", nil},
		'T': {"true", true},
		'F': {"false", false},
		'N': {"null", nil},
	}

	entry, ok := valueMap[char]
	if !ok {
		return "", nil
	}

	startIndex := p.GetIndex()
	expected := entry.expected
	i := 0

	// Match each character (case-insensitive)
	for i < len(expected) {
		c, exists := p.GetCharAt(0)
		if !exists {
			break
		}

		if strings.ToLower(string(c)) != string(expected[i]) {
			break
		}

		i++
		p.SetIndex(p.GetIndex() + 1)
	}

	// Check if we matched the entire expected string
	if i == len(expected) {
		return entry.value, nil
	}

	// Reset if we didn't match
	p.SetIndex(startIndex)
	return "", nil
}
