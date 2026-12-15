---
name: go-app-kit-dev
description: >-
  Modify, extend, or fix the go-app-kit library (Gin HTTP service foundation:
  core.Context, errcode, middleware, lifecycle, bootstrap module, Module
  interface). Use when the user asks to change go-app-kit itself or when a
  demo-admin-api / demo-app-api defect traces back to kit behavior. Not for
  writing demo-* business code that merely uses the kit.
---

# go-app-kit 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- **影响面最大**：demo-admin-api / demo-app-api 全量依赖（core.Context 响应契约、errcode.AsErrCode、Module、middleware）。改前 grep demo 调用方并列出受影响文件。
- 除嵌套 module bootstrap、bootstrap/nacos（可读 env、用 viper；Nacos 只在 bootstrap/nacos）外：无 viper / 不读 env / 无 Fatal / 无包级可变状态。
- 不定义、不判断环境名：环境差异做成显式选项（如 `core.WithErrorDetail`、`bootstrap.LoadOptions.Validate`）。
- 禁 import demo-*；禁把业务错误码塞进 errcode（通用 Web*/Lib* 之外不加）。
- `Success/Fail/FailWithErrCode` 响应结构、`Module` 接口、`AsErrCode` 语义 = demo 契约，改动即破坏性变更 → CHANGELOG + major + 提醒打 tag。
- 多子包库文档归属：API 写各子包 doc.go，README 只列子包链接。

## 流程

1. 定位子包（`go doc ./core` 等），读 doc.go 约束；确认是 kit 缺陷还是 demo 用法问题。
2. 实现 + 每子包测试（middleware 用 gin httptest；bootstrap 覆盖 Validator / Source 合并 / reload；bootstrap/nacos 用 fake Client）。
3. 同步 doc.go / example_test.go / CHANGELOG.md；行为变更评估两个 demo 的调用点。
4. `go build ./... && go test ./...`。
5. 提醒人打 tag；说明 demo 侧需要跟进的适配点。

## Done checklist

- [ ] demo 调用方影响已列出
- [ ] 契约类改动已标破坏性 + major 建议
- [ ] 测试与文档同步；已提醒打 tag
