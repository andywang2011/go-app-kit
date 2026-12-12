# go-app-kit AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-app-kit`：**Gin HTTP 服务公共底座**（请求上下文、统一响应/错误码、中间件、进程启动、日志链路对接、字段加密）。
- 根 module 依赖 go-logging + go-libs + go-i18n（含 `locale`）+ go-nacos，不含 grpc / OTel / Prometheus；被 demo-admin-api / demo-app-api 直接依赖（demo 的 `core.Context`、`errcode`、`Module` 全部来自这里）。
- 已发布 v0.2.0（demo 侧当前用 v0.3.0 线，以各 demo go.mod 为准）。

## Commands

```bash
go build ./... && go test ./...
go doc ./core   # 查子包 API，优先读 doc.go，不读实现
```

## 子包地图

| 子包 | 能力 | 关键点 |
|---|---|---|
| 根 `module.go` | `Module` 接口（Name/Enabled/Register）、`Closer` | demo 模块机制的事实源；Register 仅启动期调用一次 |
| `core` | `Context`（Success/Fail/FailWithErrCode/SetSubject）、`Subject`、`Handle`、deps | 业务 controller 唯一入口类型 |
| `errcode` | `ErrCode` 类型 + `AsErrCode` + Web*/Lib*/user 码 | demo 侧 errcode 包是其薄门面 |
| `middleware` | recovery/logging/cors/安全头/限流/白名单/raw body/时区/`Metrics`（`HTTPMetrics` 接口，无指标库依赖） | `cache_raw_body_limit` 有上限约束 |
| `bootstrap` | 进程启动与 graceful shutdown、nacos 接入、secrets 校验、viper | **文档化例外**：可读进程 env（NACOS_* 经可注入 `Getenv`）、可用 viper（仅 bootstrap 层）；go-nacos 本身不读 env |
| `config` | 配置加载辅助 | |
| `logging` | go-logging 对接封装 | |
| `grpcx`（嵌套 module） | gRPC unary 拦截器 | 带 grpc 依赖，只有 RPC 服务才引入 |
| `telemetry`（嵌套 module） | OTel 链路初始化（读 viper `app.otel.*`） | 带 OTel 依赖 |
| `prom`（嵌套 module） | `middleware.HTTPMetrics` 的 Prometheus 实现（`New(reg)`，无全局注册） | 带 prometheus 依赖 |
| `singleflight` / `def` | 进程内合并请求、公共常量 | |

## 设计约束（doc.go 为事实源）

- 除 bootstrap 外：无 viper、不读环境变量、无 `log.Fatal`、无包级单例。
- 不 import demo-*；不映射具体业务错误码（Web*/Lib* 是通用码，业务码留在应用侧）。
- 中间件/Context 行为是 demo 契约：改 `Success/Fail` 响应结构、`AsErrCode` 语义、`Module` 接口 = 破坏性变更，必须 CHANGELOG + major 并评估两个 demo API 的全部调用点。

## 改库规则

- **影响面最大的库**：demo-admin-api / demo-app-api 全量依赖。改前 `grep -rn` 查 demo 调用方，列出受影响文件再动手。
- 公共 API 破坏性变更 → CHANGELOG + major；行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 多子包库：README 只列子包一行链接，API 文档写在各子包 doc.go。
- 测试：每子包独立测试 + `module_test.go`；middleware 用 gin httptest。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
