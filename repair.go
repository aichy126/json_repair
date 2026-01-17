package json_repair

import (
	"encoding/json"
	"io"
	"os"
)

// RepairJSON repairs invalid JSON and returns the fixed JSON string.
//
// Example:
//
//	input := `{"name": "John", "age": 30`
//	result, err := RepairJSON(input)
//	// result: `{"name": "John", "age": 30}`
func RepairJSON(input string, opts ...Option) (string, error) {
	config := DefaultConfig()
	for _, opt := range opts {
		opt(config)
	}

	// Try standard json.Unmarshal first if not skipped
	// However, in strict mode, we need to use our parser to enforce strict validation
	// (e.g., duplicate key detection) which the standard library doesn't do
	if !config.SkipValidation && !config.Strict {
		var dummy interface{}
		if err := json.Unmarshal([]byte(input), &dummy); err == nil {
			// Valid JSON, just reformat if needed
			return formatJSON(dummy, config)
		}
	}

	// Parse and repair
	parser := NewParser(input, config)
	result, err := parser.Parse()
	if err != nil {
		return "", err
	}

	return formatJSON(result, config)
}

// Unmarshal repairs JSON and unmarshals it into the provided value.
// It works like json.Unmarshal but repairs the JSON first.
//
// Example:
//
//	var data map[string]interface{}
//	err := Unmarshal([]byte(`{"name": "John", "age": 30`), &data)
func Unmarshal(input []byte, v interface{}, opts ...Option) error {
	repaired, err := RepairJSON(string(input), opts...)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(repaired), v)
}

// RepairJSONWithLog repairs JSON and returns both the result and a log of repairs.
//
// Example:
//
//	result, logs, err := RepairJSONWithLog(input)
//	for _, log := range logs {
//	    fmt.Printf("[%s] %s\n", log.Context, log.Text)
//	}
func RepairJSONWithLog(input string, opts ...Option) (string, []LogEntry, error) {
	config := DefaultConfig()
	config.Logging = true
	for _, opt := range opts {
		opt(config)
	}

	parser := NewParser(input, config)
	result, err := parser.Parse()
	if err != nil {
		return "", nil, err
	}

	formatted, err := formatJSON(result, config)
	if err != nil {
		return "", nil, err
	}

	return formatted, parser.logger.Entries(), nil
}

// RepairReader reads from an io.Reader, repairs the JSON, and returns the result.
func RepairReader(r io.Reader, opts ...Option) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return RepairJSON(string(data), opts...)
}

// RepairFile reads a file, repairs the JSON, and returns the result.
func RepairFile(filename string, opts ...Option) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	return RepairReader(file, opts...)
}

// formatJSON formats the parsed JSON value according to the config.
func formatJSON(value interface{}, config *Config) (string, error) {
	var data []byte
	var err error

	if config.Indent > 0 {
		data, err = json.MarshalIndent(value, "", string(make([]byte, config.Indent)))
	} else {
		data, err = json.Marshal(value)
	}

	if err != nil {
		return "", err
	}

	result := string(data)

	// Handle EnsureASCII
	if !config.EnsureASCII {
		// json.Marshal always escapes non-ASCII, so we need to unescape
		// For simplicity, we'll just use the default behavior
		// A full implementation would unescape unicode sequences
	}

	return result, nil
}
