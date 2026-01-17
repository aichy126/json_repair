# JSON Repair - Go

[![Go Reference](https://pkg.go.dev/badge/github.com/aichy126/json_repair.svg)](https://pkg.go.dev/github.com/aichy126/json_repair)
[![Go Report Card](https://goreportcard.com/badge/github.com/aichy126/json_repair)](https://goreportcard.com/report/github.com/aichy126/json_repair)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

[English](README.md) | [中文](README.zh.md)

A Go library to repair and parse invalid JSON strings, commonly used to handle malformed JSON from LLM (Large Language Model) outputs.

This is a Go port of the Python [json_repair](https://github.com/mangiucugna/json_repair) library by Stefano Baccianella.

## ✨ Features

- 🔧 **Automatic Repair**: Fix common JSON syntax errors automatically
  - Missing or mismatched quotes (single/double)
  - Missing commas between elements
  - Missing closing brackets/braces
  - Unquoted object keys
- 💬 **Comment Support**: Handle and remove comments (`//`, `#`, `/* */`)
- 🚀 **LLM-Friendly**: Specially designed to handle AI-generated malformed JSON
- 🎯 **Strict Mode**: Optional validation mode that errors instead of repairing
- 📝 **Logging**: Track all repair actions for debugging
- 🌊 **Streaming Support**: Stream-stable mode for incomplete JSON
- 🔒 **Zero Dependencies**: Uses only Go standard library
- 🎨 **Format Control**: Customizable indentation and output formatting
- 🌍 **Unicode Safe**: Properly handles multi-byte characters

## 📦 Installation

```bash
go get github.com/aichy126/json_repair
```

### CLI Tool

```bash
# Install globally
go install github.com/aichy126/json_repair/cmd/json-repair@latest

# Or build from source
cd json_repair
go build -o json-repair ./cmd/json-repair
```

## 🚀 Quick Start

### Library Usage

```go
package main

import (
    "fmt"
    "github.com/aichy126/json_repair"
)

func main() {
    // Example 1: Fix missing closing brace
    input := `{"name": "John", "age": 30`
    result, err := json_repair.RepairJSON(input)
    if err != nil {
        panic(err)
    }
    fmt.Println(result)
    // Output: {"age":30,"name":"John"}

    // Example 2: Fix single quotes
    input = `{'name': 'John', 'age': 30}`
    result, err = json_repair.RepairJSON(input)
    fmt.Println(result)
    // Output: {"age":30,"name":"John"}

    // Example 3: Unmarshal directly to struct
    var data map[string]interface{}
    input = `{"name": "John", "age": 30`
    err = json_repair.Unmarshal([]byte(input), &data)
    if err != nil {
        panic(err)
    }
    fmt.Printf("Name: %s, Age: %.0f\n", data["name"], data["age"])
    // Output: Name: John, Age: 30
}
```

### CLI Usage

```bash
# Repair from file
json-repair input.json

# Repair from stdin
echo '{"name": "John", "age": 30' | json-repair

# Edit file in place
json-repair -i data.json

# Output to file
json-repair -o output.json input.json

# Compact output (no indentation)
json-repair --indent 0 input.json

# Strict mode (error on invalid JSON)
json-repair --strict input.json
```

See [CLI Examples](examples/cli/README.md) for more usage examples.

## 📖 API Reference

### Core Functions

#### `RepairJSON`

Repairs invalid JSON and returns the fixed version.

```go
func RepairJSON(input string, opts ...Option) (string, error)
```

**Parameters:**
- `input`: The JSON string to repair
- `opts`: Optional configuration options

**Returns:**
- Repaired JSON string
- Error if repair failed

**Example:**
```go
result, err := json_repair.RepairJSON(`{"name": "John"`,
    json_repair.WithIndent(2),
    json_repair.WithStrictMode(false),
)
```

#### `Unmarshal`

Repairs and unmarshals JSON into a Go value (similar to `json.Unmarshal`).

```go
func Unmarshal(input []byte, v interface{}, opts ...Option) error
```

**Parameters:**
- `input`: The JSON bytes to repair and unmarshal
- `v`: Pointer to the value to unmarshal into
- `opts`: Optional configuration options

**Example:**
```go
var data map[string]interface{}
err := json_repair.Unmarshal([]byte(`{"name": "John"`), &data)
```

#### `RepairJSONWithLog`

Repairs JSON and returns both the result and repair logs.

```go
func RepairJSONWithLog(input string, opts ...Option) (string, []LogEntry, error)
```

**Example:**
```go
result, logs, err := json_repair.RepairJSONWithLog(`{"name": "John"`)
for _, log := range logs {
    fmt.Printf("Repair: %s\n", log.Text)
}
```

#### `RepairReader`

Repairs JSON from an `io.Reader`.

```go
func RepairReader(r io.Reader, opts ...Option) (string, error)
```

**Example:**
```go
file, _ := os.Open("input.json")
defer file.Close()
result, err := json_repair.RepairReader(file)
```

#### `RepairFile`

Repairs JSON directly from a file.

```go
func RepairFile(filename string, opts ...Option) (string, error)
```

**Example:**
```go
result, err := json_repair.RepairFile("input.json")
```

### Configuration Options

All repair functions accept functional options for configuration:

#### `WithIndent(spaces int)`

Set indentation for output JSON (0 for compact).

```go
result, err := json_repair.RepairJSON(input, json_repair.WithIndent(4))
```

#### `WithStrictMode(enabled bool)`

Enable strict mode - errors on invalid JSON instead of repairing.

```go
result, err := json_repair.RepairJSON(input, json_repair.WithStrictMode(true))
```

#### `WithLogging(enabled bool)`

Enable logging of repair actions.

```go
result, err := json_repair.RepairJSON(input, json_repair.WithLogging(true))
```

#### `WithStreamStable(enabled bool)`

Enable stream-stable mode for incomplete streaming JSON.

```go
result, err := json_repair.RepairJSON(input, json_repair.WithStreamStable(true))
```

#### `WithEnsureASCII(enabled bool)`

Escape non-ASCII characters in output.

```go
result, err := json_repair.RepairJSON(input, json_repair.WithEnsureASCII(true))
```

#### `WithSkipValidation(enabled bool)`

Skip JSON validation and always use the repair parser.

```go
result, err := json_repair.RepairJSON(input, json_repair.WithSkipValidation(true))
```

## 🎯 Use Cases

### 1. LLM Output Handling

Large Language Models often generate malformed JSON. This library helps fix it:

```go
// LLM might return incomplete JSON
llmOutput := `{
  "response": "Here is the data",
  "data": {
    "users": [
      {"name": "Alice", "age": 30
      {"name": "Bob"
`

result, err := json_repair.RepairJSON(llmOutput)
// Successfully repairs and completes the JSON
```

### 2. Config File Recovery

Recover from corrupted configuration files:

```go
// Corrupted config with missing quotes and commas
config := `{
  server: "localhost"
  port: 8080
  debug: true
}`

var cfg map[string]interface{}
err := json_repair.Unmarshal([]byte(config), &cfg)
// cfg now contains properly parsed configuration
```

### 3. API Response Sanitization

Clean up malformed API responses:

```go
func handleAPIResponse(response string) (map[string]interface{}, error) {
    var data map[string]interface{}

    // Try standard unmarshal first
    if err := json.Unmarshal([]byte(response), &data); err != nil {
        // Fall back to repair
        return nil, json_repair.Unmarshal([]byte(response), &data)
    }

    return data, nil
}
```

### 4. Data Migration

Fix legacy JSON data with various formatting issues:

```go
func migrateData(oldFile string) error {
    // Read old malformed JSON
    repaired, err := json_repair.RepairFile(oldFile)
    if err != nil {
        return err
    }

    // Write properly formatted JSON
    return os.WriteFile("migrated.json", []byte(repaired), 0644)
}
```

## 🔍 What Gets Fixed

### Missing Quotes

```json
// Before
{name: "John", age: 30}

// After
{"name": "John", "age": 30}
```

### Single Quotes

```json
// Before
{'name': 'John', 'age': 30}

// After
{"name": "John", "age": 30}
```

### Missing Commas

```json
// Before
{"name": "John" "age": 30}

// After
{"name": "John", "age": 30}
```

### Missing Brackets

```json
// Before
{"user": {"name": "John", "age": 30}

// After
{"user": {"name": "John", "age": 30}}
```

### Comments

```json
// Before
{
  // User info
  "name": "John",  # Age in years
  "age": 30
}

// After
{"name": "John", "age": 30}
```

### LLM Code Blocks

```json
// Before
Here is the JSON:
```json
{"name": "John"}
```

// After
{"name": "John"}
```

## ⚙️ Advanced Usage

### Custom Logging

```go
result, logs, err := json_repair.RepairJSONWithLog(input,
    json_repair.WithLogging(true),
)

for _, entry := range logs {
    fmt.Printf("[%s] %s\n", entry.Context, entry.Text)
}
```

### Multiple Options

```go
result, err := json_repair.RepairJSON(input,
    json_repair.WithIndent(2),
    json_repair.WithLogging(true),
    json_repair.WithStrictMode(false),
)
```

### Stream Processing

```go
// For incomplete streaming JSON
partial := `{"name": "John", "items": [1, 2, 3`

result, err := json_repair.RepairJSON(partial,
    json_repair.WithStreamStable(true),
)
// Handles incomplete arrays and objects gracefully
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -v -run TestRepairJSON_BasicCases

# Run benchmarks
go test -bench=. -benchmem ./...
```

## 📊 Performance

The library is designed for performance:

- ✅ Zero allocations for valid JSON
- ✅ Efficient rune-based parsing for Unicode
- ✅ Minimal memory overhead
- ✅ Fast path for standard JSON

Benchmark results (on Apple M1):

```
BenchmarkRepairJSON_Valid-8       500000    2500 ns/op     0 B/op    0 allocs/op
BenchmarkRepairJSON_Invalid-8     100000   15000 ns/op  4096 B/op   10 allocs/op
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Credits

This is a Go port of the Python [json_repair](https://github.com/mangiucugna/json_repair) library by Stefano Baccianella.

## 📮 Contact

- GitHub: [@aichy126](https://github.com/aichy126)
- Project Link: [https://github.com/aichy126/json_repair](https://github.com/aichy126/json_repair)

## ⭐ Star History

If you find this project helpful, please consider giving it a star!

## 📚 Related Projects

- [json_repair (Python)](https://github.com/mangiucugna/json_repair) - Original Python implementation
- [encoding/json](https://pkg.go.dev/encoding/json) - Go standard library JSON package
