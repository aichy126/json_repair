package json_repair

import (
	"github.com/aichy126/json_repair/internal/parsers"
	"github.com/aichy126/json_repair/internal/utils"
)

// Ensure Parser implements ParserInterface
var _ parsers.ParserInterface = (*Parser)(nil)

// Parser is the core JSON repair parser.
// It maintains the parsing state and provides methods for traversing and repairing JSON.
type Parser struct {
	input        []rune    // The input JSON as a slice of runes (Unicode-safe)
	index        int       // Current position in the input
	context      *Context  // Context stack for tracking parsing location
	logger       Logger    // Logger for repair actions (can be no-op)
	streamStable bool      // If true, keeps repair stable for streaming JSON
	strict       bool      // If true, raises errors instead of repairing structural issues
}

// NewParser creates a new Parser instance.
func NewParser(input string, config *Config) *Parser {
	runes := []rune(input)
	var logger Logger
	if config.Logging {
		logger = NewSimpleLogger(runes)
	} else {
		logger = NewNoopLogger()
	}

	p := &Parser{
		input:        runes,
		index:        0,
		context:      NewContext(),
		logger:       logger,
		streamStable: config.StreamStable,
		strict:       config.Strict,
	}

	// Initialize parser functions
	parsers.ParseString = func(pi parsers.ParserInterface) (interface{}, error) {
		return parsers.ParseStringImpl(pi)
	}
	parsers.ParseArray = func(pi parsers.ParserInterface) (interface{}, error) {
		return parsers.ParseArrayImpl(pi)
	}
	parsers.ParseObject = func(pi parsers.ParserInterface) (interface{}, error) {
		return parsers.ParseObjectImpl(pi)
	}
	parsers.SetParseJSONGlobal(func(pi parsers.ParserInterface) (interface{}, error) {
		// This is a bit tricky - we need to call parseJSON on the actual Parser
		if actualParser, ok := pi.(*Parser); ok {
			return actualParser.parseJSON()
		}
		return nil, nil
	})

	return p
}

// Parse is the main entry point for parsing JSON.
// It returns the parsed JSON value and any error encountered.
func (p *Parser) Parse() (JSONValue, error) {
	json, err := p.parseJSON()
	if err != nil {
		return nil, err
	}

	// Check if there's more content after the first JSON element
	if p.index < len(p.input) {
		p.logger.Log("The parser returned early, checking if there's more JSON elements", p.index, "")

		// If there are multiple top-level elements in strict mode, error out
		if p.strict {
			p.logger.Log("Multiple top-level JSON elements found in strict mode, raising an error", p.index, "")
			return nil, NewParseError(ErrMultipleTopLevel, p.index, p.getContextAt(p.index))
		}

		// Otherwise, try to parse additional elements
		jsonArray := []interface{}{json}
		for p.index < len(p.input) {
			p.context = NewContext() // Reset context for next element
			j, err := p.parseJSON()
			if err != nil {
				// Move forward and try again
				p.index++
				continue
			}

			if j != nil {
				// Check if this is an update to the previous element
				if len(jsonArray) > 0 && utils.IsSameObject(jsonArray[len(jsonArray)-1], j) {
					jsonArray[len(jsonArray)-1] = j // Replace with updated version
				} else {
					if !utils.IsStrictlyEmpty(jsonArray[len(jsonArray)-1]) {
						jsonArray = append(jsonArray, j)
					} else {
						jsonArray[len(jsonArray)-1] = j
					}
				}
			}
		}

		// If only one element, return it directly
		if len(jsonArray) == 1 {
			p.logger.Log("There were no more elements, returning the element without the array", p.index, "")
			return jsonArray[0], nil
		}
		return jsonArray, nil
	}

	return json, nil
}

// parseJSON dispatches to the appropriate parser based on the current character.
func (p *Parser) parseJSON() (JSONValue, error) {
	for {
		char, exists := p.getCharAt(0)
		if !exists {
			return "", nil
		}

		// Object starts with '{'
		if char == '{' {
			p.index++
			return parsers.ParseObject(p)
		}

		// Array starts with '['
		if char == '[' {
			p.index++
			return parsers.ParseArray(p)
		}

		// String starts with a quote or (in repair mode) alphanumeric
		if !p.context.IsEmpty() && (utils.IsStringDelimiter(char) || utils.IsAlpha(char)) {
			return parsers.ParseString(p)
		}

		// Number starts with digit, minus, or dot
		if !p.context.IsEmpty() && (utils.IsDigit(char) || char == '-' || char == '.') {
			return parsers.ParseNumber(p)
		}

		// Comment starts with '#' or '/'
		if char == '#' || char == '/' {
			return parsers.ParseComment(p)
		}

		// If nothing matches, skip this character and continue
		p.index++
	}
}

// GetCharAt returns the character at the current index plus the given offset.
// Returns the rune and true if it exists, or 0 and false if out of bounds.
func (p *Parser) GetCharAt(offset int) (rune, bool) {
	idx := p.index + offset
	if idx < 0 || idx >= len(p.input) {
		return 0, false
	}
	return p.input[idx], true
}

// getCharAt is a private helper that wraps GetCharAt.
func (p *Parser) getCharAt(offset int) (rune, bool) {
	return p.GetCharAt(offset)
}

// SkipWhitespaces advances the index past all whitespace characters.
func (p *Parser) SkipWhitespaces() {
	for p.index < len(p.input) {
		if !utils.IsWhitespace(p.input[p.index]) {
			break
		}
		p.index++
	}
}

// ScrollWhitespaces returns the offset from the current index to the next non-whitespace character.
// It does not modify the index.
func (p *Parser) ScrollWhitespaces(idx int) int {
	offset := idx
	pos := p.index + offset
	for pos < len(p.input) {
		if !utils.IsWhitespace(p.input[pos]) {
			break
		}
		offset++
		pos++
	}
	return offset
}

// SkipToCharacter advances from (index + idx) until it hits an unescaped target character.
// Returns the offset from the current index to that position, or the distance to the end if not found.
func (p *Parser) SkipToCharacter(chars []rune, idx int) int {
	// Create a map for faster lookup
	targets := make(map[rune]bool)
	for _, c := range chars {
		targets[c] = true
	}

	i := p.index + idx
	n := len(p.input)
	backslashes := 0 // Count of consecutive backslashes before current char

	for i < n {
		ch := p.input[i]

		if ch == '\\' {
			backslashes++
			i++
			continue
		}

		// If this is a target character and not escaped (even number of backslashes)
		if targets[ch] && (backslashes%2 == 0) {
			return i - p.index
		}

		// Reset backslash count for non-backslash characters
		backslashes = 0
		i++
	}

	// Not found; return distance to end
	return n - p.index
}

// GetContext returns the current parsing context (implements ParserInterface).
func (p *Parser) GetContext() parsers.ContextInterface {
	return &contextAdapter{p.context}
}

// GetLogger returns the logger (implements ParserInterface).
func (p *Parser) GetLogger() parsers.LoggerInterface {
	return &loggerAdapter{p.logger}
}

// GetInput returns the input as a slice of runes.
func (p *Parser) GetInput() []rune {
	return p.input
}

// GetIndex returns the current parsing index.
func (p *Parser) GetIndex() int {
	return p.index
}

// SetIndex sets the current parsing index.
func (p *Parser) SetIndex(idx int) {
	p.index = idx
}

// IsStreamStable returns whether stream-stable mode is enabled.
func (p *Parser) IsStreamStable() bool {
	return p.streamStable
}

// IsStrict returns whether strict mode is enabled.
func (p *Parser) IsStrict() bool {
	return p.strict
}

// ModifyInput modifies the input at a specific position (used for inserting characters during repair).
func (p *Parser) ModifyInput(pos int, insert string) {
	if pos < 0 || pos > len(p.input) {
		return
	}
	insertRunes := []rune(insert)
	newInput := make([]rune, 0, len(p.input)+len(insertRunes))
	newInput = append(newInput, p.input[:pos]...)
	newInput = append(newInput, insertRunes...)
	newInput = append(newInput, p.input[pos:]...)
	p.input = newInput
}

// getContextAt returns a context snippet around the given offset.
func (p *Parser) getContextAt(offset int) string {
	const window = 10
	start := offset - window
	if start < 0 {
		start = 0
	}
	end := offset + window
	if end > len(p.input) {
		end = len(p.input)
	}
	return string(p.input[start:end])
}
