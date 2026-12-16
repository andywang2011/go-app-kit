# go-app-kit AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-app-kit`: **the in-house application framework for this repository's Gin services** — request context, unified responses and error codes, middleware. It is **not a general-purpose open-source library**. It may carry conventions shared between this repository's services (the `{code,msg,data}` response, the error-code scheme, header names), but not any single application's business codes or config schema.
- Framework-agnostic pieces that can stand alone live in go-libs: `lifecycle` (graceful shutdown), `archtest` (layered import checks), `ratelimit` (token bucket and fixed window). The kit keeps only the gin adaptation.
- Out of scope: gRPC interceptors, MCP tool wrappers, and thin wrappers over x/sync such as singleflight. Applications use the upstream library directly or implement it themselves.
- The root module depends only on gin, go-logging, go-libs and go-i18n. It carries no viper, Nacos, OpenTelemetry or Prometheus — those live in nested modules, with Nacos specifically in `bootstrap/nacos` rather than `bootstrap` itself — and no grpc or MCP. demo-admin-api and demo-app-api depend on it directly: their `core.Context`, `errcode` and `Module` all come from here.
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc ./core   # read a subpackage's API from doc.go rather than the implementation
```

## Subpackage map

| Subpackage | Capability | Key point |
|---|---|---|
| root `module.go` | The `Module` interface (Name / Enabled / Register) | The source of truth for demo's module mechanism; Register is called once, at startup |
| `core` | `Context` (Success / Fail / FailWithErrCode / SetSubject), `Subject`, `Handle`, deps | The only entry type a business controller uses |
| `errcode` | The `ErrCode` type, `AsErrCode`, and the generic Web* / Lib* codes | Domain codes — upload, content moderation, password, captcha and so on — stay on the application side |
| `middleware` | recovery, logging, CORS, security headers, rate limiting, allowlists, raw body, time zone, and `Metrics` (the `HTTPMetrics` interface, with no metrics-library dependency) | `cache_raw_body_limit` is bounded |
| `bootstrap` (nested module) | Layered config loading: `Load(ctx, LoadOptions{Sources…})` with built-in `Embedded`, `File` and `OptionalFile` sources, then `APP_<KEY>` and `APP_<KEY>_FILE` on top; validation via `LoadOptions.Validate` (`All` / `OneOf` / `Unless` / `Secrets`); `Config.Current()` returns a read-only `Snapshot`, replaced atomically when a Watcher source changes; `bootstrap/logging` bridges viper to go-logging. The old `Run` / `RunContext` are deprecated and read only a local `conf.yaml` | The only place allowed to read process env or use viper; **does not depend on Nacos** |
| `bootstrap/nacos` (nested module) | `nacos.FromEnv()` as a `bootstrap.Source` plus `Watcher`; content stays in memory and is never written to the working directory; connection parameters come from `NACOS_*` (`NACOS_PASSWORD_FILE` optional) | Pulled in only by an application that actually uses Nacos |
| `telemetry` (nested module) | OpenTelemetry trace setup (`LoadConfig(src)` reads `app.otel.*`; `src` may be `viper.GetViper()`) | Carries the OTel dependencies, but does not depend on viper |
| `prom` (nested module) | The Prometheus implementation of `middleware.HTTPMetrics` (`New(reg)`, no global registration) | Carries the prometheus dependency |
| `def` | Language codes, header names, request id | **Defines no environment names** — that vocabulary belongs to the application |

## Design constraints (doc.go is the source of truth)

- Outside `bootstrap`: no viper, no environment reads, no `log.Fatal`, no package-level mutable state.
- The kit never branches on `app.env`. Behaviour that differs by environment is expressed as an explicit option, such as `core.WithErrorDetail` or `bootstrap.LoadOptions.Validate`.
- Never import demo-*. Never map a specific business error code: Web* and Lib* are generic, and business codes stay on the application side.
- Middleware and Context behaviour is a contract with demo. Changing the `Success` / `Fail` response structure, the `AsErrCode` semantics or the `Module` interface is a breaking change: CHANGELOG plus a major version, and every call site in both demo APIs must be assessed.

## Rules for changing this library

- **The library with the widest blast radius**: demo-admin-api and demo-app-api depend on all of it. `grep -rn` the demo callers and list the affected files before touching anything.
- A breaking change to the public API → CHANGELOG plus a major version. A behaviour change → CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Multi-package library: the README lists each subpackage as a one-line link, and the API documentation lives in each subpackage's `doc.go`.
- Tests: each subpackage has its own, plus `module_test.go`; middleware uses gin's httptest.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
