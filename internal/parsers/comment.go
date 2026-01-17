package parsers

// ParseComment skips over comments in the JSON input.
// Supports three comment styles: # (line), // (line), and /* */ (block).
func ParseComment(p ParserInterface) (interface{}, error) {
	char, exists := p.GetCharAt(0)
	if !exists {
		return "", nil
	}

	// Determine termination characters based on context
	terminationChars := []rune{'\n', '\r'}
	ctx := p.GetContext()

	if ctx.Contains(ContextArray) {
		terminationChars = append(terminationChars, ']')
	}
	if ctx.Contains(ContextObjectValue) {
		terminationChars = append(terminationChars, '}')
	}
	if ctx.Contains(ContextObjectKey) {
		terminationChars = append(terminationChars, ':')
	}

	// Create termination map for faster lookup
	isTermination := make(map[rune]bool)
	for _, r := range terminationChars {
		isTermination[r] = true
	}

	// Handle line comment starting with #
	if char == '#' {
		p.GetLogger().Log("Found line comment starting with #, ignoring", p.GetIndex(), "")
		for {
			c, exists := p.GetCharAt(0)
			if !exists || isTermination[c] {
				break
			}
			p.SetIndex(p.GetIndex() + 1)
		}
	} else if char == '/' {
		nextChar, exists := p.GetCharAt(1)
		if !exists {
			p.SetIndex(p.GetIndex() + 1)
			if ctx.IsEmpty() {
				return parseJSONHelper(p)
			}
			return "", nil
		}

		// Handle line comment starting with //
		if nextChar == '/' {
			p.GetLogger().Log("Found line comment starting with //, ignoring", p.GetIndex(), "")
			p.SetIndex(p.GetIndex() + 2) // Skip both slashes
			for {
				c, exists := p.GetCharAt(0)
				if !exists || isTermination[c] {
					break
				}
				p.SetIndex(p.GetIndex() + 1)
			}
		} else if nextChar == '*' {
			// Handle block comment starting with /*
			p.GetLogger().Log("Found block comment starting with /*, ignoring", p.GetIndex(), "")
			p.SetIndex(p.GetIndex() + 2) // Skip /*

			for {
				c, exists := p.GetCharAt(0)
				if !exists {
					p.GetLogger().Log("Reached end-of-string while parsing block comment; unclosed block comment", p.GetIndex(), "")
					break
				}

				// Check for */
				if c == '*' {
					next, hasNext := p.GetCharAt(1)
					if hasNext && next == '/' {
						p.SetIndex(p.GetIndex() + 2) // Skip */
						break
					}
				}

				p.SetIndex(p.GetIndex() + 1)
			}
		} else {
			// Standalone '/' character
			p.SetIndex(p.GetIndex() + 1)
		}
	}

	// If context is empty, continue parsing
	if ctx.IsEmpty() {
		return parseJSONHelper(p)
	}

	return "", nil
}

// Helper to call parseJSON from other parsers
func parseJSONHelper(p ParserInterface) (interface{}, error) {
	return callParseJSON(p)
}
