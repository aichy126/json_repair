# JSON Repair - Go

[![Go Reference](https://pkg.go.dev/badge/github.com/aichy126/json_repair.svg)](https://pkg.go.dev/github.com/aichy126/json_repair)
[![Go Report Card](https://goreportcard.com/badge/github.com/aichy126/json_repair)](https://goreportcard.com/report/github.com/aichy126/json_repair)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

[English](README.md) | [中文](README.zh.md)

一个用于修复和解析无效 JSON 字符串的 Go 语言库，常用于处理来自 LLM（大语言模型）输出的格式错误的 JSON。

这是 Stefano Baccianella 开发的 Python 版 [json_repair](https://github.com/mangiucugna/json_repair) 库的 Go 语言移植版本。

## ✨ 功能特性

- 🔧 **自动修复**：自动修复常见的 JSON 语法错误
  - 缺失或不匹配的引号（单引号/双引号）
  - 元素之间缺失逗号
  - 缺失的闭合括号
  - 对象键缺少引号
- 💬 **注释支持**：处理并移除注释（`//`、`#`、`/* */`）
- 🚀 **LLM 友好**：专门设计用于处理 AI 生成的格式错误 JSON
- 🎯 **严格模式**：可选的验证模式，遇到错误时报错而非修复
- 📝 **日志记录**：跟踪所有修复操作，便于调试
- 🌊 **流式支持**：流式稳定模式，用于处理不完整的 JSON
- 🔒 **零依赖**：仅使用 Go 标准库
- 🎨 **格式控制**：可自定义缩进和输出格式
- 🌍 **Unicode 安全**：正确处理多字节字符

## 📦 安装

```bash
go get github.com/aichy126/json_repair
```

### CLI 工具

```bash
# 全局安装
go install github.com/aichy126/json_repair/cmd/json-repair@latest

# 或从源码构建
cd json_repair
go build -o json-repair ./cmd/json-repair
```

## 🚀 快速开始

### 库使用

```go
package main

import (
    "fmt"
    "github.com/aichy126/json_repair"
)

func main() {
    // 示例 1: 修复缺失的闭合大括号
    input := `{"name": "John", "age": 30`
    result, err := json_repair.RepairJSON(input)
    if err != nil {
        panic(err)
    }
    fmt.Println(result)
    // 输出: {"age":30,"name":"John"}

    // 示例 2: 修复单引号
    input = `{'name': 'John', 'age': 30}`
    result, err = json_repair.RepairJSON(input)
    fmt.Println(result)
    // 输出: {"age":30,"name":"John"}

    // 示例 3: 直接解析到结构体
    var data map[string]interface{}
    input = `{"name": "John", "age": 30`
    err = json_repair.Unmarshal([]byte(input), &data)
    if err != nil {
        panic(err)
    }
    fmt.Printf("姓名: %s, 年龄: %.0f\n", data["name"], data["age"])
    // 输出: 姓名: John, 年龄: 30
}
```

### CLI 使用

```bash
# 从文件修复
json-repair input.json

# 从标准输入修复
echo '{"name": "John", "age": 30' | json-repair

# 就地编辑文件
json-repair -i data.json

# 输出到文件
json-repair -o output.json input.json

# 紧凑输出（无缩进）
json-repair --indent 0 input.json

# 严格模式（遇到无效 JSON 时报错）
json-repair --strict input.json
```

查看 [CLI 示例](examples/cli/README.md) 获取更多使用示例。

## 📖 API 参考

### 核心函数

#### `RepairJSON`

修复无效的 JSON 并返回修复后的版本。

```go
func RepairJSON(input string, opts ...Option) (string, error)
```

**参数：**
- `input`：要修复的 JSON 字符串
- `opts`：可选的配置选项

**返回值：**
- 修复后的 JSON 字符串
- 修复失败时的错误

**示例：**
```go
result, err := json_repair.RepairJSON(`{"name": "John"`,
    json_repair.WithIndent(2),
    json_repair.WithStrictMode(false),
)
```

#### `Unmarshal`

修复并解析 JSON 到 Go 值（类似 `json.Unmarshal`）。

```go
func Unmarshal(input []byte, v interface{}, opts ...Option) error
```

**参数：**
- `input`：要修复和解析的 JSON 字节
- `v`：指向要解析到的值的指针
- `opts`：可选的配置选项

**示例：**
```go
var data map[string]interface{}
err := json_repair.Unmarshal([]byte(`{"name": "John"`), &data)
```

#### `RepairJSONWithLog`

修复 JSON 并返回结果和修复日志。

```go
func RepairJSONWithLog(input string, opts ...Option) (string, []LogEntry, error)
```

**示例：**
```go
result, logs, err := json_repair.RepairJSONWithLog(`{"name": "John"`)
for _, log := range logs {
    fmt.Printf("修复: %s\n", log.Text)
}
```

#### `RepairReader`

从 `io.Reader` 修复 JSON。

```go
func RepairReader(r io.Reader, opts ...Option) (string, error)
```

**示例：**
```go
file, _ := os.Open("input.json")
defer file.Close()
result, err := json_repair.RepairReader(file)
```

#### `RepairFile`

直接从文件修复 JSON。

```go
func RepairFile(filename string, opts ...Option) (string, error)
```

**示例：**
```go
result, err := json_repair.RepairFile("input.json")
```

### 配置选项

所有修复函数都接受函数式选项进行配置：

#### `WithIndent(spaces int)`

设置输出 JSON 的缩进（0 表示紧凑）。

```go
result, err := json_repair.RepairJSON(input, json_repair.WithIndent(4))
```

#### `WithStrictMode(enabled bool)`

启用严格模式 - 遇到无效 JSON 时报错而非修复。

```go
result, err := json_repair.RepairJSON(input, json_repair.WithStrictMode(true))
```

#### `WithLogging(enabled bool)`

启用修复操作的日志记录。

```go
result, err := json_repair.RepairJSON(input, json_repair.WithLogging(true))
```

#### `WithStreamStable(enabled bool)`

为不完整的流式 JSON 启用流式稳定模式。

```go
result, err := json_repair.RepairJSON(input, json_repair.WithStreamStable(true))
```

#### `WithEnsureASCII(enabled bool)`

在输出中转义非 ASCII 字符。

```go
result, err := json_repair.RepairJSON(input, json_repair.WithEnsureASCII(true))
```

#### `WithSkipValidation(enabled bool)`

跳过 JSON 验证，始终使用修复解析器。

```go
result, err := json_repair.RepairJSON(input, json_repair.WithSkipValidation(true))
```

## 🎯 使用场景

### 1. LLM 输出处理

大语言模型经常生成格式错误的 JSON。这个库可以帮助修复：

```go
// LLM 可能返回不完整的 JSON
llmOutput := `{
  "response": "这是数据",
  "data": {
    "users": [
      {"name": "Alice", "age": 30
      {"name": "Bob"
`

result, err := json_repair.RepairJSON(llmOutput)
// 成功修复并补全 JSON
```

### 2. 配置文件恢复

从损坏的配置文件中恢复：

```go
// 缺少引号和逗号的损坏配置
config := `{
  server: "localhost"
  port: 8080
  debug: true
}`

var cfg map[string]interface{}
err := json_repair.Unmarshal([]byte(config), &cfg)
// cfg 现在包含正确解析的配置
```

### 3. API 响应清理

清理格式错误的 API 响应：

```go
func handleAPIResponse(response string) (map[string]interface{}, error) {
    var data map[string]interface{}

    // 首先尝试标准解析
    if err := json.Unmarshal([]byte(response), &data); err != nil {
        // 失败时回退到修复
        return nil, json_repair.Unmarshal([]byte(response), &data)
    }

    return data, nil
}
```

### 4. 数据迁移

修复具有各种格式问题的旧版 JSON 数据：

```go
func migrateData(oldFile string) error {
    // 读取旧的格式错误的 JSON
    repaired, err := json_repair.RepairFile(oldFile)
    if err != nil {
        return err
    }

    // 写入正确格式化的 JSON
    return os.WriteFile("migrated.json", []byte(repaired), 0644)
}
```

## 🔍 修复内容

### 缺失引号

```json
// 修复前
{name: "John", age: 30}

// 修复后
{"name": "John", "age": 30}
```

### 单引号

```json
// 修复前
{'name': 'John', 'age': 30}

// 修复后
{"name": "John", "age": 30}
```

### 缺失逗号

```json
// 修复前
{"name": "John" "age": 30}

// 修复后
{"name": "John", "age": 30}
```

### 缺失括号

```json
// 修复前
{"user": {"name": "John", "age": 30}

// 修复后
{"user": {"name": "John", "age": 30}}
```

### 注释

```json
// 修复前
{
  // 用户信息
  "name": "John",  # 年龄（单位：岁）
  "age": 30
}

// 修复后
{"name": "John", "age": 30}
```

### LLM 代码块

```json
// 修复前
这是 JSON：
```json
{"name": "John"}
```

// 修复后
{"name": "John"}
```

## ⚙️ 高级用法

### 自定义日志

```go
result, logs, err := json_repair.RepairJSONWithLog(input,
    json_repair.WithLogging(true),
)

for _, entry := range logs {
    fmt.Printf("[%s] %s\n", entry.Context, entry.Text)
}
```

### 多个选项

```go
result, err := json_repair.RepairJSON(input,
    json_repair.WithIndent(2),
    json_repair.WithLogging(true),
    json_repair.WithStrictMode(false),
)
```

### 流式处理

```go
// 用于不完整的流式 JSON
partial := `{"name": "John", "items": [1, 2, 3`

result, err := json_repair.RepairJSON(partial,
    json_repair.WithStreamStable(true),
)
// 优雅地处理不完整的数组和对象
```

## 🧪 测试

```bash
# 运行所有测试
go test ./...

# 运行带覆盖率的测试
go test -cover ./...

# 运行特定测试
go test -v -run TestRepairJSON_BasicCases

# 运行基准测试
go test -bench=. -benchmem ./...
```

## 📊 性能

该库专为性能而设计：

- ✅ 有效 JSON 的零分配
- ✅ 基于 rune 的高效 Unicode 解析
- ✅ 最小的内存开销
- ✅ 标准 JSON 的快速路径

基准测试结果（在 Apple M1 上）：

```
BenchmarkRepairJSON_Valid-8       500000    2500 ns/op     0 B/op    0 allocs/op
BenchmarkRepairJSON_Invalid-8     100000   15000 ns/op  4096 B/op   10 allocs/op
```

## 🤝 贡献

欢迎贡献！请随时提交 Pull Request。

1. Fork 仓库
2. 创建您的特性分支（`git checkout -b feature/amazing-feature`）
3. 提交您的更改（`git commit -m '添加一些很棒的功能'`）
4. 推送到分支（`git push origin feature/amazing-feature`）
5. 打开一个 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件。

## 🙏 致谢

这是 Stefano Baccianella 开发的 Python 版 [json_repair](https://github.com/mangiucugna/json_repair) 库的 Go 语言移植版本。

## 📮 联系方式

- GitHub: [@aichy126](https://github.com/aichy126)
- 项目链接: [https://github.com/aichy126/json_repair](https://github.com/aichy126/json_repair)

## ⭐ Star 历史

如果您觉得这个项目有帮助，请考虑给它一个 star！

## 📚 相关项目

- [json_repair (Python)](https://github.com/mangiucugna/json_repair) - 原始 Python 实现
- [encoding/json](https://pkg.go.dev/encoding/json) - Go 标准库 JSON 包
