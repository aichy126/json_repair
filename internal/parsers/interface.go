package parsers

// ParserInterface defines the methods needed by all internal parsers.
// This allows the internal parsers to work with the main Parser without circular dependencies.
type ParserInterface interface {
	GetCharAt(offset int) (rune, bool)
	GetIndex() int
	SetIndex(idx int)
	GetContext() ContextInterface
	GetLogger() LoggerInterface
	IsStreamStable() bool
	IsStrict() bool
	GetInput() []rune
	SkipWhitespaces()
	ScrollWhitespaces(idx int) int
	SkipToCharacter(chars []rune, idx int) int
	ModifyInput(pos int, insert string)
}

// ContextInterface defines the context management methods.
type ContextInterface interface {
	Push(ct int)
	Pop() int
	Current() int
	IsEmpty() bool
	Contains(ct int) bool
	Reset()
	Depth() int
}

// LoggerInterface defines logging methods.
type LoggerInterface interface {
	Log(text string, offset int, context string)
	Entries() []LogEntry
}

// LogEntry represents a log entry.
type LogEntry struct {
	Text    string
	Context string
}

// Constants for context types
const (
	ContextObjectKey   = 0
	ContextObjectValue = 1
	ContextArray       = 2
)
