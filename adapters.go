package json_repair

import "github.com/aichy126/json_repair/internal/parsers"

// contextAdapter adapts Context to ContextInterface
type contextAdapter struct {
	ctx *Context
}

func (c *contextAdapter) Push(ct int) {
	c.ctx.Push(ContextType(ct))
}

func (c *contextAdapter) Pop() int {
	return int(c.ctx.Pop())
}

func (c *contextAdapter) Current() int {
	return int(c.ctx.Current())
}

func (c *contextAdapter) IsEmpty() bool {
	return c.ctx.IsEmpty()
}

func (c *contextAdapter) Contains(ct int) bool {
	return c.ctx.Contains(ContextType(ct))
}

func (c *contextAdapter) Reset() {
	c.ctx.Reset()
}

func (c *contextAdapter) Depth() int {
	return c.ctx.Depth()
}

// loggerAdapter adapts Logger to LoggerInterface
type loggerAdapter struct {
	logger Logger
}

func (l *loggerAdapter) Log(text string, offset int, context string) {
	l.logger.Log(text, offset, context)
}

func (l *loggerAdapter) Entries() []parsers.LogEntry {
	entries := l.logger.Entries()
	result := make([]parsers.LogEntry, len(entries))
	for i, e := range entries {
		result[i] = parsers.LogEntry{
			Text:    e.Text,
			Context: e.Context,
		}
	}
	return result
}
