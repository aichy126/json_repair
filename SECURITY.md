# 安全政策

## 支持的版本

当前支持以下版本的安全更新：

| 版本 | 支持状态          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |

## 报告安全漏洞

我们非常重视 json_repair 的安全性。如果您发现安全漏洞，请负责任地向我们披露。

### 如何报告

**请勿通过公开 issue 报告安全漏洞。**

相反，请通过以下方式之一报告：

1. **GitHub Security Advisory**（推荐）
   - 访问 https://github.com/aichy126/json_repair/security/advisories
   - 点击 "Report a vulnerability"
   - 填写详细信息

2. **电子邮件**
   - 发送邮件至项目维护者（可在 GitHub 个人资料中找到联系方式）
   - 主题包含 "[SECURITY]" 前缀

### 报告应包含的信息

为了帮助我们更好地理解和解决问题，请在报告中包含：

- 漏洞的类型（例如：缓冲区溢出、SQL 注入、跨站脚本等）
- 与漏洞相关的源文件的完整路径
- 受影响的源代码的位置（标签/分支/提交或直接 URL）
- 重现问题所需的任何特殊配置
- 重现问题的分步说明
- 概念验证或漏洞利用代码（如果可能）
- 问题的影响，包括攻击者如何利用该问题

### 响应时间

我们致力于：

- 在 **48 小时内**确认收到您的漏洞报告
- 在 **7 天内**提供问题评估和预计修复时间表
- 在修复可用后及时通知您

### 披露政策

- 我们要求在我们有机会解决问题之前不要公开披露
- 我们将与您合作，在修复发布后协调公开披露
- 我们会在安全公告中感谢报告者（除非您希望保持匿名）

## 安全最佳实践

使用 json_repair 时，请考虑以下安全最佳实践：

### 输入验证

```go
// 对于不受信任的输入，请考虑使用严格模式
result, err := json_repair.RepairJSON(untrustedInput,
    json_repair.WithStrictMode(true))
if err != nil {
    // 处理无效输入
    return err
}
```

### 资源限制

```go
// 对于大文件，考虑设置大小限制
const maxSize = 10 * 1024 * 1024 // 10MB
if len(input) > maxSize {
    return errors.New("input too large")
}
```

### 错误处理

```go
// 始终检查错误，避免使用修复失败的数据
result, err := json_repair.RepairJSON(input)
if err != nil {
    log.Printf("repair failed: %v", err)
    return err
}
```

## 已知限制

- 此库设计用于修复格式错误的 JSON，而不是防止恶意输入
- 对于非常大的输入（>500MB），可能会消耗大量内存
- 不应将其用作针对 DoS 攻击的主要防御措施

## 安全更新

安全更新将通过以下方式发布：

- GitHub Security Advisories
- 发布说明中的 CHANGELOG.md
- 如果严重程度较高，会在 README 中标注

## 联系我们

如有任何安全相关问题，请联系项目维护者。

---

感谢您帮助保持 json_repair 的安全！
