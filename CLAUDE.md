# go-app-kit AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-app-kit`：**本仓库 Gin 服务的内部应用框架**（请求上下文、统一响应/错误码、中间件），**不是通用开源库**：允许承载本仓库服务间共享的约定（`{code,msg,data}` 响应、错误码体系、header 名），但不放单个应用的业务码与配置 schema。
- 与框架无关、可开源的部分放 go-libs：`lifecycle`（优雅退出）、`archtest`（分层导入检查）、`ratelimit`（令牌桶 / 固定窗口）；kit 只保留 gin 适配。
- 不放：gRPC 拦截器、MCP 工具封装、x/sync 薄封装（singleflight）——应用直接用上游库或在应用内实现。
- 根 module 只依赖 gin + go-logging + go-libs + go-i18n，不含 viper / nacos / OTel / Prometheus（都在嵌套 module；nacos 在 bootstrap/nacos，bootstrap 本身也不含），也不含 grpc / MCP；被 demo-admin-api / demo-app-api 直接依赖（demo 的 `core.Context`、`errcode`、`Module` 全部来自这里）。
- 版本以 `git tag` / CHANGELOG 为准。

## Commands

```bash
go build ./... && go test ./...
go doc ./core   # 查子包 API，优先读 doc.go，不读实现
```

## 子包地图

| 子包 | 能力 | 关键点 |
|---|---|---|
| 根 `module.go` | `Module` 接口（Name/Enabled/Register） | demo 模块机制的事实源；Register 仅启动期调用一次 |
| `core` | `Context`（Success/Fail/FailWithErrCode/SetSubject）、`Subject`、`Handle`、deps | 业务 controller 唯一入口类型 |
| `errcode` | `ErrCode` 类型 + `AsErrCode` + 通用 Web*/Lib* 码 | 领域码（上传、内容审核、密码、验证码…）在应用侧 |
| `middleware` | recovery/logging/cors/安全头/限流/白名单/raw body/时区/`Metrics`（`HTTPMetrics` 接口，无指标库依赖） | `cache_raw_body_limit` 有上限约束 |
| `bootstrap`（嵌套 module） | 分层加载配置：`Load(ctx, LoadOptions{Sources…})`，内置 `Embedded`/`File`/`OptionalFile`，最后叠 `APP_<KEY>` 与 `APP_<KEY>_FILE`；校验 `LoadOptions.Validate`（`All/OneOf/Unless/Secrets`）；`Config.Current()` 返回只读 `Snapshot`，Watcher 源变化时原子替换；`bootstrap/logging` 为 viper→go-logging 桥。旧 `Run/RunContext` 已 Deprecated，只读本地 conf.yaml | 唯一可读进程 env / 用 viper 的地方；**不依赖 Nacos** |
| `bootstrap/nacos`（嵌套 module） | `nacos.FromEnv()` 作为 `bootstrap.Source` + `Watcher`；内容只在内存，不写工作目录；连接参数读 `NACOS_*`（`NACOS_PASSWORD_FILE` 可选） | 只有要 Nacos 的应用才引入 |
| `telemetry`（嵌套 module） | OTel 链路初始化（`LoadConfig(src)` 读 `app.otel.*`，src 可传 `viper.GetViper()`） | 带 OTel 依赖，不依赖 viper |
| `prom`（嵌套 module） | `middleware.HTTPMetrics` 的 Prometheus 实现（`New(reg)`，无全局注册） | 带 prometheus 依赖 |
| `def` | 语言码、header 名、request id | **不定义环境名**（应用自己的词汇） |

## 设计约束（doc.go 为事实源）

- 除 bootstrap 外：无 viper、不读环境变量、无 `log.Fatal`、无包级可变状态。
- kit 不按 app.env 分支：需要环境差异的行为做成显式选项（`core.WithErrorDetail`、`bootstrap.LoadOptions.Validate`）。
- 不 import demo-*；不映射具体业务错误码（Web*/Lib* 是通用码，业务码留在应用侧）。
- 中间件/Context 行为是 demo 契约：改 `Success/Fail` 响应结构、`AsErrCode` 语义、`Module` 接口 = 破坏性变更，必须 CHANGELOG + major 并评估两个 demo API 的全部调用点。

## 改库规则

- **影响面最大的库**：demo-admin-api / demo-app-api 全量依赖。改前 `grep -rn` 查 demo 调用方，列出受影响文件再动手。
- 公共 API 破坏性变更 → CHANGELOG + major；行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 多子包库：README 只列子包一行链接，API 文档写在各子包 doc.go。
- 测试：每子包独立测试 + `module_test.go`；middleware 用 gin httptest。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
