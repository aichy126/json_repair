package parsers

import (
	"strconv"
	"strings"

	"github.com/aichy126/json_repair/internal/utils"
)

// ParseNumber parses a number from the current position.
// It supports integers, floats, scientific notation, and handles underscore separators.
func ParseNumber(p ParserInterface) (interface{}, error) {
	var numberStr strings.Builder
	char, exists := p.GetCharAt(0)
	isArray := p.GetContext().Current() == ContextArray

	for exists && utils.IsNumberChar(char) && (!isArray || char != ',') {
		if char != '_' {
			numberStr.WriteRune(char)
		}
		p.SetIndex(p.GetIndex() + 1)
		char, exists = p.GetCharAt(0)
	}

	numStr := numberStr.String()
	if numStr == "" {
		return "", nil
	}

	// Check if the number ends with an invalid character
	lastChar := rune(numStr[len(numStr)-1])
	if lastChar == '-' || lastChar == 'e' || lastChar == 'E' || lastChar == '/' || lastChar == ',' {
		// Remove the invalid ending character and roll back
		numStr = numStr[:len(numStr)-1]
		p.SetIndex(p.GetIndex() - 1)
	} else if char != 0 && utils.IsAlpha(char) {
		// This was actually a string, not a number
		p.SetIndex(p.GetIndex() - len([]rune(numStr)))
		return callParseString(p)
	}

	// If the number contains a comma, return it as a string (currency format)
	if strings.Contains(numStr, ",") {
		return numStr, nil
	}

	// Try to parse as float or int
	if strings.Contains(numStr, ".") || strings.Contains(numStr, "e") || strings.Contains(numStr, "E") {
		f, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			return numStr, nil // Return as string if parsing fails
		}
		return f, nil
	}

	i, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return numStr, nil // Return as string if parsing fails
	}
	return i, nil
}
