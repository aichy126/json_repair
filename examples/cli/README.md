# CLI Tool Examples

This document provides examples of using the `json-repair` CLI tool.

## Installation

```bash
# Build from source
cd /path/to/json_repair
go build -o json-repair ./cmd/json-repair

# Or install globally
go install github.com/aichy126/json_repair/cmd/json-repair@latest
```

## Basic Usage

### 1. Repair JSON from File

```bash
# Output to stdout
json-repair input.json

# Output to file
json-repair -o output.json input.json
```

### 2. Repair JSON from stdin

```bash
# From pipe
echo '{"name": "John", "age": 30' | json-repair

# From file via cat
cat invalid.json | json-repair

# From heredoc
json-repair << 'EOF'
{
  'name': 'John',
  'age': 30
}
EOF
```

### 3. Edit File In-Place

```bash
# Repair and overwrite the original file
json-repair -i data.json
```

## Common Scenarios

### Fix Missing Closing Brackets

```bash
$ echo '{"name": "John", "age": 30' | json-repair
{
  "age": 30,
  "name": "John"
}
```

### Convert Single Quotes to Double Quotes

```bash
$ echo "{'name': 'John', 'age': 30}" | json-repair
{
  "age": 30,
  "name": "John"
}
```

### Fix Missing Quotes on Keys

```bash
$ echo '{name: "John", age: 30}' | json-repair
{
  "age": 30,
  "name": "John"
}
```

### Fix Arrays

```bash
$ echo '[1, 2, 3' | json-repair
[
  1,
  2,
  3
]
```

## Output Formatting

### Compact Output (No Indentation)

```bash
$ json-repair --indent 0 input.json
{"age":30,"name":"John"}
```

### Custom Indentation

```bash
# 4 spaces
$ json-repair --indent 4 input.json
{
    "age": 30,
    "name": "John"
}

# 2 spaces (default)
$ json-repair --indent 2 input.json
{
  "age": 30,
  "name": "John"
}
```

## Advanced Options

### Strict Mode

In strict mode, the tool will error on invalid JSON instead of attempting to repair it:

```bash
$ json-repair --strict input.json
Error repairing file: invalid JSON structure
```

### Process Multiple Files

```bash
# Using a loop
for file in *.json; do
  json-repair -i "$file"
done

# Or create repaired versions
for file in *.json; do
  json-repair -o "repaired_$file" "$file"
done
```

## Integration Examples

### Git Pre-commit Hook

```bash
#!/bin/bash
# .git/hooks/pre-commit

# Repair all JSON files before commit
for file in $(git diff --cached --name-only --diff-filter=ACM | grep '\.json$'); do
  json-repair -i "$file"
  git add "$file"
done
```

### CI/CD Pipeline

```yaml
# .github/workflows/validate-json.yml
name: Validate JSON

on: [push, pull_request]

jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      - name: Install json-repair
        run: go install github.com/aichy126/json_repair/cmd/json-repair@latest
      - name: Validate JSON files
        run: |
          for file in $(find . -name '*.json'); do
            json-repair --strict "$file" || exit 1
          done
```

### Shell Script Processing

```bash
#!/bin/bash
# repair-llm-output.sh

# Capture LLM output and repair it
llm_output=$(curl -X POST https://api.example.com/generate \
  -H "Content-Type: application/json" \
  -d '{"prompt": "Generate a user object"}')

# Repair the JSON
repaired=$(echo "$llm_output" | json-repair)

# Use the repaired JSON
echo "$repaired" | jq '.name'
```

## Troubleshooting

### Flag Order Matters

⚠️ **Important**: In Go's flag package, options must come **before** positional arguments.

```bash
# ✅ Correct
json-repair -o output.json input.json

# ❌ Wrong
json-repair input.json -o output.json
```

### Check Version

```bash
$ json-repair --version
json-repair version 1.0.0
```

### Get Help

```bash
$ json-repair --help
json-repair - Repair and format invalid JSON

Usage:
  json-repair [options] [file]

Options:
  -ensure-ascii
        escape non-ASCII characters
  -help
        show help message
  -i    edit file in place
  -indent int
        number of spaces for indentation (0 for compact) (default 2)
  -o string
        output file (default: stdout)
  -strict
        strict mode - error on invalid JSON instead of repairing
  -version
        show version information
```

## Performance Tips

For large files:

```bash
# Use compact output to reduce file size
json-repair --indent 0 -o output.json large-input.json

# Process in parallel (requires GNU parallel)
find . -name '*.json' | parallel json-repair -i {}
```

## See Also

- [Main README](../../README.md)
- [API Documentation](../../README.md#api-reference)
- [Go Package Documentation](https://pkg.go.dev/github.com/aichy126/json_repair)
