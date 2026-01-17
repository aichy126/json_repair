package json_repair

// ContextType represents the type of parsing context.
type ContextType int

const (
	// ContextObjectKey indicates we are parsing an object key.
	ContextObjectKey ContextType = iota
	// ContextObjectValue indicates we are parsing an object value.
	ContextObjectValue
	// ContextArray indicates we are parsing an array.
	ContextArray
)

// String returns a string representation of the context type.
func (ct ContextType) String() string {
	switch ct {
	case ContextObjectKey:
		return "ObjectKey"
	case ContextObjectValue:
		return "ObjectValue"
	case ContextArray:
		return "Array"
	default:
		return "Unknown"
	}
}

// Context manages the parsing context stack to track where we are in the JSON structure.
// This helps the parser make intelligent repair decisions based on the current location.
type Context struct {
	stack   []ContextType
	current ContextType
	empty   bool
}

// NewContext creates a new context manager.
func NewContext() *Context {
	return &Context{
		stack: make([]ContextType, 0, 8), // Pre-allocate for typical nesting depth
		empty: true,
	}
}

// Push adds a new context type to the stack.
func (c *Context) Push(ct ContextType) {
	c.stack = append(c.stack, ct)
	c.current = ct
	c.empty = false
}

// Pop removes the most recent context type from the stack.
// Returns the popped context type.
func (c *Context) Pop() ContextType {
	if len(c.stack) == 0 {
		c.empty = true
		c.current = 0
		return 0
	}

	popped := c.stack[len(c.stack)-1]
	c.stack = c.stack[:len(c.stack)-1]

	if len(c.stack) == 0 {
		c.empty = true
		c.current = 0
	} else {
		c.current = c.stack[len(c.stack)-1]
	}

	return popped
}

// Current returns the current context type.
func (c *Context) Current() ContextType {
	return c.current
}

// IsEmpty returns true if the context stack is empty.
func (c *Context) IsEmpty() bool {
	return c.empty
}

// Contains returns true if the given context type exists in the stack.
func (c *Context) Contains(ct ContextType) bool {
	for _, t := range c.stack {
		if t == ct {
			return true
		}
	}
	return false
}

// Reset clears the context stack.
func (c *Context) Reset() {
	if len(c.stack) > 0 {
		c.Pop()
	}
}

// Depth returns the current depth of the context stack.
func (c *Context) Depth() int {
	return len(c.stack)
}
