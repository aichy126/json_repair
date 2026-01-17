# Changelog

本文档记录了项目的所有重要变更。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### 修复
- 修复了对象解析器中重复键检测逻辑错误
- 修复了 StringDelimiters 定义，正确支持弯引号（U+201C, U+201D）
- 统一了错误定义，避免导入循环
- 添加了并发安全保护（sync.Once 和 sync.Mutex）

### 改进
- 重构错误处理到 internal/errors 包
- 为 SimpleLogger 添加线程安全支持
- 为全局解析函数引用添加 sync.Once 保护

## [1.0.0] - 2026-01-17

### 新增
- 完整的 JSON 修复功能，从 Python 版本移植
- 核心解析器实现
  - 字符串解析器（支持单/双引号、转义序列、Unicode）
  - 对象解析器（支持缺失引号、冒号修复、重复键检测）
  - 数组解析器（智能对象检测）
  - 数字解析器（整数、浮点数、科学计数法）
  - 注释处理器（//、#、/* */）
  - 布尔值和 null 解析

- 公共 API
  - `RepairJSON()` - 主修复函数
  - `Unmarshal()` - 类似 json.Unmarshal 的接口
  - `RepairJSONWithLog()` - 带日志的修复
  - `RepairReader()` - 从 io.Reader 修复
  - `RepairFile()` - 从文件修复

- 配置选项（函数式选项模式）
  - `WithIndent()` - 设置缩进
  - `WithStrictMode()` - 严格模式
  - `WithLogging()` - 启用日志
  - `WithStreamStable()` - 流式稳定模式
  - `WithEnsureASCII()` - ASCII 转义
  - `WithSkipValidation()` - 跳过验证

- CLI 工具
  - 支持从文件/stdin 读取
  - 支持输出到文件/stdout
  - 就地编辑功能（-i）
  - 自定义格式化选项（--indent）
  - 严格模式（--strict）

- 文档
  - 完整的英文 README
  - 完整的中文 README
  - CLI 使用示例
  - API 文档和代码示例

- 开源规范
  - MIT 许可证
  - 贡献指南（CONTRIBUTING.md）
  - 行为准则（CODE_OF_CONDUCT.md）
  - 安全政策（SECURITY.md）
  - .gitignore 配置

### 技术特性
- 零外部依赖（仅使用 Go 标准库）
- Unicode 安全（使用 []rune 处理多字节字符）
- 接口驱动设计（避免循环依赖）
- 并发安全的日志记录
- 错误位置上下文信息

### 测试
- 基本功能测试
- API 集成测试
- 测试覆盖率：44.5%

## 致谢

本项目是 Stefano Baccianella 的 Python [json_repair](https://github.com/mangiucugna/json_repair) 库的 Go 语言移植版本。

---

[Unreleased]: https://github.com/aichy126/json_repair/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/aichy126/json_repair/releases/tag/v1.0.0
