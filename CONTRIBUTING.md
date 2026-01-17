# Contributing to JSON Repair

首先，感谢您考虑为 JSON Repair 做出贡献！正是像您这样的人使得 JSON Repair 成为一个优秀的工具。

## 开发设置

1. Fork 并克隆仓库
```bash
git clone https://github.com/YOUR_USERNAME/json_repair.git
cd json_repair
```

2. 确保安装了 Go 1.21 或更高版本
```bash
go version
```

3. 运行测试确保一切正常
```bash
go test ./...
```

## 如何贡献

### 报告 Bug

如果您发现 bug，请创建一个 issue 并包含：
- 问题的清晰描述
- 重现步骤
- 预期行为
- 实际行为
- Go 版本和操作系统信息

### 提出新功能

在开始开发新功能之前，请先创建一个 issue 讨论：
- 功能的用例
- 为什么现有功能无法满足需求
- 提议的实现方案

### Pull Request 流程

1. 创建一个功能分支
```bash
git checkout -b feature/amazing-feature
```

2. 进行您的更改

3. 添加或更新测试
   - 所有新代码都应该有测试
   - 保持测试覆盖率 > 85%

4. 确保所有测试通过
```bash
go test ./...
go test -race ./...
```

5. 格式化代码
```bash
gofmt -w .
```

6. 运行 linter
```bash
golangci-lint run ./...
```

7. 提交您的更改
```bash
git commit -m 'feat: add amazing feature'
```

8. 推送到您的 fork
```bash
git push origin feature/amazing-feature
```

9. 创建 Pull Request

## 代码规范

- 遵循 Go 代码规范和最佳实践
- 所有导出的函数、类型和变量都需要有 Go Doc 注释
- 使用有意义的变量名和函数名
- 保持函数简短和单一职责
- 错误处理要明确，不要忽略错误

## 提交消息规范

我们使用 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

- `feat:` 新功能
- `fix:` Bug 修复
- `docs:` 文档更新
- `test:` 添加或更新测试
- `refactor:` 重构代码
- `perf:` 性能优化
- `chore:` 构建过程或辅助工具的变动

示例：
```
feat: add support for JSONC format
fix: correct duplicate key detection in strict mode
docs: update README with new examples
test: add tests for array parser
```

## 测试

- 使用表驱动测试
- 测试边界条件
- 测试错误处理
- 包含性能基准测试（如适用）

示例：
```go
func TestParseString(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {"single_quotes", `'hello'`, `"hello"`},
        {"double_quotes", `"hello"`, `"hello"`},
        // ...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := ParseString(tt.input)
            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
            if result != tt.expected {
                t.Errorf("got %q, want %q", result, tt.expected)
            }
        })
    }
}
```

## 问题和支持

如果您有问题或需要帮助：
- 查看现有的 issues
- 阅读文档
- 创建新的 issue

## 许可证

通过贡献代码，您同意您的贡献将在 MIT 许可证下发布。

---

再次感谢您的贡献！🎉
