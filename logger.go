package json_repair

import (
	"fmt"
	"sync"
)

// SimpleLogger is a basic implementation of the Logger interface.
// It is safe for concurrent use.
type SimpleLogger struct {
	mu      sync.Mutex
	entries []LogEntry
	input   []rune
}

// NewSimpleLogger creates a new SimpleLogger.
func NewSimpleLogger(input []rune) *SimpleLogger {
	return &SimpleLogger{
		entries: make([]LogEntry, 0),
		input:   input,
	}
}

// Log records a repair action with the given text, offset, and context.
// This method is thread-safe.
func (l *SimpleLogger) Log(text string, offset int, context string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if context == "" {
		context = l.getContextAt(offset)
	}
	l.entries = append(l.entries, LogEntry{
		Text:    text,
		Context: context,
	})
}

// Entries returns all logged entries.
// This method is thread-safe and returns a copy of the entries.
func (l *SimpleLogger) Entries() []LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Return a copy to prevent external modification
	result := make([]LogEntry, len(l.entries))
	copy(result, l.entries)
	return result
}

// getContextAt extracts a context snippet around the given offset.
func (l *SimpleLogger) getContextAt(offset int) string {
	const window = 10
	start := offset - window
	if start < 0 {
		start = 0
	}
	end := offset + window
	if end > len(l.input) {
		end = len(l.input)
	}
	return string(l.input[start:end])
}

// NoopLogger is a logger that does nothing (for performance when logging is disabled).
type NoopLogger struct{}

// NewNoopLogger creates a new no-op logger.
func NewNoopLogger() *NoopLogger {
	return &NoopLogger{}
}

// Log does nothing.
func (l *NoopLogger) Log(text string, offset int, context string) {
	// No-op
}

// Entries returns an empty slice.
func (l *NoopLogger) Entries() []LogEntry {
	return nil
}

// LogContext is a helper for creating log messages with context.
func LogContext(text string, offset int, input []rune) string {
	const window = 10
	start := offset - window
	if start < 0 {
		start = 0
	}
	end := offset + window
	if end > len(input) {
		end = len(input)
	}
	return fmt.Sprintf("%s (at offset %d, context: %q)", text, offset, string(input[start:end]))
}
