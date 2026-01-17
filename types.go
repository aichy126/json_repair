package json_repair

// JSONValue represents any valid JSON value type.
// It can be one of: map[string]interface{}, []interface{}, string, float64, int, bool, or nil.
type JSONValue = interface{}

// LogEntry represents a single repair action logged during JSON repair.
type LogEntry struct {
	// Text describes the repair action taken
	Text string `json:"text"`
	// Context shows a snippet of the JSON around the repair location
	Context string `json:"context"`
}

// Config holds all configuration options for JSON repair.
type Config struct {
	// Logging enables logging of repair actions
	Logging bool
	// StreamStable keeps the repair results stable for streaming JSON (e.g., from LLM)
	StreamStable bool
	// Strict raises errors for structural problems instead of repairing them
	Strict bool
	// EnsureASCII escapes non-ASCII characters in the output
	EnsureASCII bool
	// Indent specifies the number of spaces for indentation (0 means no indentation)
	Indent int
	// SkipValidation skips the initial json.Unmarshal validation check
	SkipValidation bool
}

// Option is a functional option for configuring JSON repair.
type Option func(*Config)

// Logger interface for logging repair actions.
type Logger interface {
	Log(text string, offset int, context string)
	Entries() []LogEntry
}
