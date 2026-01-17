package parsers

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/aichy126/json_repair/internal/utils"
)

// ParseStringImpl is the actual implementation
func ParseStringImpl(p ParserInterface) (interface{}, error) {
	return parseStringInternal(p)
}

// parseStringInternal parses a string value, handling missing quotes, escaping, and various edge cases.
// This is the most complex parser as it needs to repair many common LLM output issues.
func parseStringInternal(p ParserInterface) (interface{}, error) {
	// Check for comments
	char, exists := p.GetCharAt(0)
	if exists && (char == '#' || char == '/') {
		return ParseComment(p)
	}

	// Check for boolean/null values first
	if exists && (char == 't' || char == 'T' || char == 'f' || char == 'F' || char == 'n' || char == 'N') {
		if p.GetContext().Current() != ContextObjectKey {
			result, err := ParseBooleanOrNull(p)
			if err == nil && result != "" {
				return result, nil
			}
		}
	}

	// Skip any leading non-delimiter, non-alphanumeric characters
	for exists && !utils.IsStringDelimiter(char) && !utils.IsAlphaNumeric(char) {
		p.SetIndex(p.GetIndex() + 1)
		char, exists = p.GetCharAt(0)
	}

	if !exists {
		return "", nil
	}

	// Determine delimiters and check for missing quotes
	missingQuotes := false
	leftDelim := '"'
	rightDelim := '"'

	if char == '\'' {
		leftDelim = '\''
		rightDelim = '\''
	} else if char == '"' {
		leftDelim = '"'
		rightDelim = '"'
	} else if utils.IsAlphaNumeric(char) {
		// Missing opening quote
		p.GetLogger().Log("String missing opening quote", p.GetIndex(), "")
		missingQuotes = true
	}

	if !missingQuotes {
		p.SetIndex(p.GetIndex() + 1) // Skip opening delimiter

		// Check for LLM code block
		if char, exists := p.GetCharAt(0); exists && char == '`' {
			if result, ok := ParseLLMBlock(p); ok {
				return result, nil
			}
		}

		// Handle doubled quotes (e.g., ""value"")
		if nextChar, exists := p.GetCharAt(0); exists && nextChar == leftDelim {
			// Check if this is truly doubled or just empty string
			if isEmptyString(p, leftDelim) {
				p.SetIndex(p.GetIndex() + 1)
				return "", nil
			}
			// Skip one quote for doubled quotes
			p.SetIndex(p.GetIndex() + 1)
		}
	}

	// Build the string content
	var result strings.Builder
	unmatched := false

	for {
		char, exists := p.GetCharAt(0)
		if !exists {
			// Handle stream stable mode for unclosed strings
			if p.IsStreamStable() && result.Len() > 0 {
				resultStr := result.String()
				if strings.HasSuffix(resultStr, "\\") {
					result.Reset()
					result.WriteString(resultStr[:len(resultStr)-1])
				}
			}
			break
		}

		// Check for string termination based on context
		if missingQuotes && shouldTerminateString(p, char) {
			break
		}

		// Check for proper string ending
		if char == rightDelim && (result.Len() == 0 || !strings.HasSuffix(result.String(), "\\")) {
			// Check if this is truly the end or a nested quote
			if shouldAcceptDelimiter(p, char, rightDelim, missingQuotes) {
				break
			}
			// This is a nested/escaped quote, include it
			unmatched = !unmatched
			result.WriteRune(char)
			p.SetIndex(p.GetIndex() + 1)
			continue
		}

		// Handle escape sequences
		if char == '\\' {
			if processEscapeSequence(p, &result, rightDelim) {
				continue
			}
		}

		// Handle context-specific termination
		if handleContextTermination(p, char, &result, rightDelim) {
			break
		}

		result.WriteRune(char)
		p.SetIndex(p.GetIndex() + 1)
	}

	// Clean up the result
	finalResult := result.String()
	if !p.IsStreamStable() && (missingQuotes || strings.HasSuffix(finalResult, "\n")) {
		finalResult = strings.TrimRight(finalResult, " \t\n\r")
	}

	// Move past closing delimiter if present
	if char, exists := p.GetCharAt(0); exists && char == rightDelim {
		p.SetIndex(p.GetIndex() + 1)
	} else if !p.IsStreamStable() {
		p.GetLogger().Log("String missing closing quote", p.GetIndex(), "")
	}

	return finalResult, nil
}

// isEmptyString checks if we have an empty string (e.g., "" in object key position)
func isEmptyString(p ParserInterface, delim rune) bool {
	ctx := p.GetContext().Current()
	next, exists := p.GetCharAt(1)
	if !exists {
		return false
	}

	if ctx == ContextObjectKey && next == ':' {
		return true
	}
	if ctx == ContextObjectValue && (next == ',' || next == '}') {
		return true
	}
	if ctx == ContextArray && (next == ',' || next == ']') {
		return true
	}
	return false
}

// shouldTerminateString determines if we should stop parsing the string based on context
func shouldTerminateString(p ParserInterface, char rune) bool {
	ctx := p.GetContext().Current()

	switch ctx {
	case ContextObjectKey:
		return char == ':' || utils.IsWhitespace(char)
	case ContextObjectValue:
		return char == ',' || char == '}'
	case ContextArray:
		return char == ']' || char == ','
	}
	return false
}

// shouldAcceptDelimiter determines if a delimiter truly ends the string
func shouldAcceptDelimiter(p ParserInterface, char, rightDelim rune, missingQuotes bool) bool {
	// For missing quotes in object value context, check if this is the start of next key
	if missingQuotes && p.GetContext().Current() == ContextObjectValue {
		// Look ahead to see if there's a key pattern
		idx := 1
		for {
			c, exists := p.GetCharAt(idx)
			if !exists || c == rightDelim {
				break
			}
			idx++
		}

		// Check for : after the next delimiter
		if c, exists := p.GetCharAt(idx + 1); exists {
			offset := idx + 1
			for utils.IsWhitespace(c) && exists {
				offset++
				c, exists = p.GetCharAt(offset)
			}
			if exists && c == ':' {
				// This delimiter starts the next key
				return false
			}
		}
	}

	return true
}

// processEscapeSequence handles escape sequences in strings
func processEscapeSequence(p ParserInterface, result *strings.Builder, rightDelim rune) bool {
	p.SetIndex(p.GetIndex() + 1) // Skip backslash
	char, exists := p.GetCharAt(0)
	if !exists {
		return false
	}

	// Standard escape sequences
	escapeMap := map[rune]rune{
		't':  '\t',
		'n':  '\n',
		'r':  '\r',
		'b':  '\b',
		'f':  '\f',
		'\\': '\\',
		'/':  '/',
	}

	if mapped, ok := escapeMap[char]; ok {
		result.WriteRune(mapped)
		p.SetIndex(p.GetIndex() + 1)
		return true
	}

	// Quote escaping
	if char == rightDelim || char == '\'' || char == '"' {
		result.WriteRune(char)
		p.SetIndex(p.GetIndex() + 1)
		return true
	}

	// Unicode escape \uXXXX
	if char == 'u' {
		if hexCode, ok := readHexEscape(p, 4); ok {
			result.WriteRune(hexCode)
			return true
		}
	}

	// Hex escape \xXX
	if char == 'x' {
		if hexCode, ok := readHexEscape(p, 2); ok {
			result.WriteRune(hexCode)
			return true
		}
	}

	// Invalid escape - keep the backslash
	result.WriteRune('\\')
	return false
}

// readHexEscape reads a hexadecimal escape sequence
func readHexEscape(p ParserInterface, digits int) (rune, bool) {
	p.SetIndex(p.GetIndex() + 1) // Skip 'u' or 'x'

	var hexDigits strings.Builder
	for i := 0; i < digits; i++ {
		char, exists := p.GetCharAt(0)
		if !exists || !utils.IsHexDigit(char) {
			return 0, false
		}
		hexDigits.WriteRune(char)
		p.SetIndex(p.GetIndex() + 1)
	}

	// Parse hex string
	val, err := strconv.ParseInt(hexDigits.String(), 16, 32)
	if err != nil {
		return 0, false
	}

	if !utf8.ValidRune(rune(val)) {
		return 0, false
	}

	return rune(val), true
}

// handleContextTermination handles special termination cases based on context
func handleContextTermination(p ParserInterface, char rune, result *strings.Builder, rightDelim rune) bool {
	ctx := p.GetContext().Current()

	// Handle end of object value
	if ctx == ContextObjectValue && char == '}' {
		// Check if object is really ending
		idx := 1
		for {
			c, exists := p.GetCharAt(idx)
			if !exists {
				return true
			}
			if !utils.IsWhitespace(c) {
				break
			}
			idx++
		}
	}

	// Handle end of array
	if !p.IsStreamStable() && char == ']' && p.GetContext().Contains(ContextArray) {
		// Check if array is really ending
		if result.Len() > 0 && !strings.HasSuffix(result.String(), string(rightDelim)) {
			offset := p.SkipToCharacter([]rune{rightDelim}, 0)
			if _, exists := p.GetCharAt(offset); !exists {
				return true
			}
		}
	}

	return false
}
