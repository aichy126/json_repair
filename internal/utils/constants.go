package utils

// StringDelimiters are the valid delimiters for JSON strings.
// Includes: normal double quote, single quote, left curly quote, right curly quote
var StringDelimiters = []rune{'"', '\'', '\u201C', '\u201D'}

// IsStringDelimiter returns true if the rune is a valid string delimiter.
func IsStringDelimiter(r rune) bool {
	for _, d := range StringDelimiters {
		if r == d {
			return true
		}
	}
	return false
}

// IsWhitespace returns true if the rune is a whitespace character.
func IsWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

// IsDigit returns true if the rune is a digit (0-9).
func IsDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

// IsAlpha returns true if the rune is an alphabetic character (a-z, A-Z).
func IsAlpha(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// IsAlphaNumeric returns true if the rune is alphanumeric.
func IsAlphaNumeric(r rune) bool {
	return IsAlpha(r) || IsDigit(r)
}

// IsHexDigit returns true if the rune is a hexadecimal digit (0-9, a-f, A-F).
func IsHexDigit(r rune) bool {
	return IsDigit(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

// NumberChars are characters that can appear in numbers.
var NumberChars = map[rune]bool{
	'0': true, '1': true, '2': true, '3': true, '4': true,
	'5': true, '6': true, '7': true, '8': true, '9': true,
	'-': true, '.': true, 'e': true, 'E': true,
	'/': true, ',': true, '_': true,
}

// IsNumberChar returns true if the rune can be part of a number.
func IsNumberChar(r rune) bool {
	return NumberChars[r]
}
