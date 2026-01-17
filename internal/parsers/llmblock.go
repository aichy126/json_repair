package parsers

// ParseLLMBlock extracts JSON enclosed in ```json ... ``` code blocks.
// Returns false if no valid JSON block is found.
func ParseLLMBlock(p ParserInterface) (interface{}, bool) {
	// Check if we have ```json at the current position
	input := p.GetInput()
	idx := p.GetIndex()

	if idx+7 > len(input) {
		return nil, false
	}

	// Check for ```json prefix
	prefix := string(input[idx : idx+7])
	if prefix != "```json" {
		return nil, false
	}

	// Look for closing ```
	closingIdx := p.SkipToCharacter([]rune{'`'}, 7)
	if closingIdx+3 > len(input) {
		return nil, false
	}

	// Check if we have three backticks for closing
	if idx+closingIdx+3 <= len(input) {
		closing := string(input[idx+closingIdx : idx+closingIdx+3])
		if closing == "```" {
			// Move past ```json
			p.SetIndex(idx + 7)
			// Parse the JSON content
			result, err := parseJSONHelper(p)
			if err != nil {
				return nil, false
			}
			return result, true
		}
	}

	return nil, false
}
