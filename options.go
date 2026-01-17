package json_repair

// WithLogging enables or disables logging of repair actions.
func WithLogging(enabled bool) Option {
	return func(c *Config) {
		c.Logging = enabled
	}
}

// WithStrictMode enables or disables strict mode.
// In strict mode, structural problems raise errors instead of being repaired.
func WithStrictMode(enabled bool) Option {
	return func(c *Config) {
		c.Strict = enabled
	}
}

// WithStreamStable enables stream-stable mode for LLM streaming output.
// This keeps repair results stable for incomplete JSON.
func WithStreamStable(enabled bool) Option {
	return func(c *Config) {
		c.StreamStable = enabled
	}
}

// WithSkipValidation skips the initial json.Unmarshal validation check.
func WithSkipValidation(enabled bool) Option {
	return func(c *Config) {
		c.SkipValidation = enabled
	}
}

// WithEnsureASCII ensures non-ASCII characters are escaped.
func WithEnsureASCII(enabled bool) Option {
	return func(c *Config) {
		c.EnsureASCII = enabled
	}
}

// WithIndent sets the number of spaces for JSON indentation.
// A value of 0 means no indentation (compact output).
func WithIndent(spaces int) Option {
	return func(c *Config) {
		c.Indent = spaces
	}
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Logging:        false,
		StreamStable:   false,
		Strict:         false,
		EnsureASCII:    false,
		Indent:         0,
		SkipValidation: false,
	}
}
