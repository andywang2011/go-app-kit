# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.8.2] - 2026-12-16

### Documentation

- Added runnable `Example*` coverage for the response envelope and the middleware: `core.Context.Success` and `FailWithErrCode` now print the exact `{code,msg,data}` body a client receives — note that success is code 200, not 0 — and `errcode` documents `AsErrCode` through wrapped errors plus the fact that `WithDetail` copies rather than mutating the shared sentinel. `middleware` covers the shared versus per-key rate-limit buckets and the HSTS-on-plaintext rule.
- The README Quick start now shows a running server — middleware order, `core.Handle`, the response envelope — instead of ending at `httptest.NewRecorder`.
- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- Added the missing English godoc on `middleware.BodyLogWriter.Write`, so every exported identifier in this module is documented on pkg.go.dev.
- Added the Keep a Changelog preamble.

## [bootstrap/v0.2.0, bootstrap/nacos/v0.1.0] - 2026-12-15

Nested modules only: `bootstrap/v0.2.0` (breaking; go-logging v0.6.0, viper v1.21.0) and the new `bootstrap/nacos/v0.1.0` (bootstrap v0.2.0, go-nacos v0.5.1). The root module is unchanged apart from doc.go/README.

### Added

- `bootstrap.Load(ctx, LoadOptions)`: layered configuration. Sources are merged in order (`Embedded` for defaults compiled in with `go:embed`, `File`, `OptionalFile` for a mounted file such as a Kubernetes ConfigMap, or any `Source`), then every key can be overridden by `APP_<KEY>` or read from the file named by `APP_<KEY>_FILE` (mounted secrets; setting both is an error, an unreadable file fails startup). `LoadOptions.EnvPrefix` changes `APP`.
- `bootstrap.Config` / `Snapshot`: the validated configuration as an immutable snapshot, safe for concurrent reads. A source that implements `Watcher` triggers a rebuild of all layers; the new snapshot goes live only when `Validate` passes, and `OnReload` receives the result. By default the first snapshot is also copied into the global viper (once, never on reload) for code that still calls `viper.Get*`; `SkipGlobalViper` turns this off.
- `bootstrap.Source`, `bootstrap.Watcher`, `bootstrap.ParseYAML` for custom sources.
- New nested module `github.com/andywang2011/go-app-kit/bootstrap/nacos`: `nacos.FromEnv()` / `nacos.New(Options)` is a `bootstrap.Source` and `Watcher` for one Nacos data id. Connection settings come from `NACOS_SERVER`, `NACOS_PORT`, `NACOS_NAMESPACE`, `NACOS_DATA_ID`, `NACOS_GROUP` (default `DEFAULT_GROUP`), `NACOS_USERNAME`, `NACOS_PASSWORD` or `NACOS_PASSWORD_FILE`, `NACOS_SCHEME`, `NACOS_GRPC_PORT`, `NACOS_TLS_CA_FILE`. The downloaded YAML is kept in memory and is never written to the working directory.

### Changed (breaking)

- `bootstrap` no longer depends on go-nacos: its module graph drops the Nacos SDK and the Alibaba Cloud KMS / gRPC / Prometheus chain (indirect requirements 70 → 15), and fsnotify.
- `Run` / `RunContext` / `Options` / `DefaultOptions` are deprecated and kept only so existing callers compile. `RunContext` reads `<ConfigDir>/conf.yaml` (no longer any `conf.*` extension) with the `APP_*` overrides into the global viper, validates it and does **not** watch the file. Unless Nacos is skipped (`SkipNacos`, `SkipNacosFlag == "Y"` or `NACOS_SKIP=Y`) it returns `ErrNacosMoved`. `ConfigPath`, `MetaPaths` and `OnNacosChange` are ignored.
- Nacos data id and group now come from `NACOS_DATA_ID` / `NACOS_GROUP`; the per-namespace meta file (`config/nacos.yaml`) is no longer read.

### Removed

- `SyncFromNacos`, `SyncFromNacosContext`, `NacosOptions`, `NacosClient`, `NacosClientFactory`, `Options.ClientFactory`, `NacosConfigFromEnv`, `NacosSkipped`, `NacosNamespace` and the `EnvNacos*` constants except `EnvNacosSkip` (use `bootstrap/nacos`).
- `SetupViperFromPath`, `DefaultRelationPath`, `ApplyEnvOverrides` (use `Load`; environment overrides are always applied).
- Local config file watching (fsnotify). Mounted files change by rolling restart; live changes come from a `Watcher` source.

### Migration

```go
//go:embed config/config.yaml
var defaults []byte

cfg, err := bootstrap.Load(ctx, bootstrap.LoadOptions{
	Sources: []bootstrap.Source{
		bootstrap.Embedded("config.yaml", defaults),
		bootstrap.OptionalFile(os.Getenv("APP_CONFIG_FILE")),
		// nacos.FromEnv(), // only in builds that use Nacos
	},
	Validate: configValidator,
})
```

## [0.8.1] - 2026-12-15

Requires go-i18n v0.4.1. Nested modules: `bootstrap/v0.1.1` (go-nacos v0.5.1), `telemetry/v0.2.1`, `prom/v0.1.4` (go-app-kit v0.8.1).

### Removed

- Dependency `github.com/pkg/errors` (archived upstream). `middleware.Recovery` now logs `runtime/debug.Stack()` for every panic value; before, only `error` panics carried a stack trace.

### Changed

- Dependencies refreshed with `go get -u` + `go mod tidy` (no API change). Root: indirect `bytedance/sonic` v1.16.0, `quic-go` v0.66.0, `golang.org/x/{crypto,net,sys,text}` latest. `telemetry`: OpenTelemetry v1.47.0 → v1.48.0, `grpc` v1.86.0. `prom`: `prometheus/common` v0.74.0. `bootstrap`: Nacos SDK transitive deps (Alibaba Cloud tea/openapi, `grpc` v1.86.0, `prometheus/client_golang` v1.25.0); the module graph is smaller (5 unused indirect modules dropped).

## [0.8.0] - 2026-12-14

### Changed (BREAKING)

- `bootstrap` is a nested module (`github.com/andywang2011/go-app-kit/bootstrap`) and `logging` moved into it as `bootstrap/logging`. The root module no longer requires go-nacos (nacos-sdk, Aliyun KMS, gRPC, ...), viper or fsnotify: 32 indirect requirements instead of ~95.
- The kit no longer knows environment names. `def.EnvProduction` / `EnvDevelopment` / `EnvTesting` / `EnvStaging` are removed; define them in the application.
  - `core.Context.Env` → `ExposeErrorDetail`; `SetCoreDepsOnGin` / `middleware.InjectCoreDeps` drop the env argument; turn detail on with `core.WithErrorDetail(env == "development")`. The default still hides it.
  - `bootstrap`: `ValidateAppEnv`, `ValidateSecrets`, `DefaultProdSecretKeys`, `Options.SecretKeys` are removed; pass `Options.Validate`, built from `All`, `OneOf`, `Unless`, `Secrets(placeholders, SecretRule...)`. It runs at startup and before every reload. The placeholder list keeps only generic values; pass your template's sample values to `Secrets`. `SetupViperFromPath(dir, validate)`.
  - The Nacos plain-http warning is printed for every environment, not only `production`.
  - `middleware.NewAccessWhitelist(cfg)` drops the unused env argument.
- `errcode`: domain codes moved to the applications: `WebCacheTokenFailed`, `WebUserInfoFailed`, `WebMobileFailed`, `TextGreenCheckFail`, `ImageGreenCheckFail`, `FileTypeError`, `UploadLimitError` and the whole of `user.go` (`WebUserLocked`, `WebPasswordExpire`, `WebInvalidPassword`, `WebOldPasswordInvalid`, `WebCaptchaInvalid`, `WebUserNotExist`, `WebLoginFailed`). Codes and keys are unchanged in the demos.
- `middleware.Logging` no longer uses package state: `SetSkipBodyPaths` and the built-in demo upload paths are gone; use `NewLogging(LoggingConfig{SkipBodyPaths, MaxBodyBytes})` (`Logging` is the zero config). A request body is printed only when it is JSON within `MaxBodyBytes` (default 16 KiB), after redaction; larger bodies become a size note. The 5 MB `LibBodyTooBig` check in Logging is removed: `CacheRawBody` limits size.
- `middleware.TokenBucketLimiter` / `NewTokenBucketLimiter` / `RedisRateLimit` → `WindowLimiter` / `NewWindowLimiter(counter, WindowLimitConfig{Limit, Window, Prefix, FailOpen, OnError})` (it is a fixed window). A counter store error now answers 503 `WebNetworkBusy` (was 429) or passes with `FailOpen`, and is reported to `OnError`.
- `middleware.SetTimeZoneNamed` → `NewTimeZone(name) (handler, error)`: an unknown zone fails at startup.
- `middleware.DefaultCORSConfig` allows only standard headers plus `Language` and `X-Request-Id`; append application headers (`Authorization-Token`, ...) yourself.
- Removed the `config` package (no users; it encoded one application's `app.*` schema) and `appkit.Closer` (nothing called it; use `lifecycle`).

- `lifecycle` and `archtest` moved to `github.com/andywang2011/go-libs/lifecycle` and `.../archtest` (unchanged API). The token bucket and the Redis fixed-window core moved to `go-libs/ratelimit` (`Bucket`, `Keyed`, `Window`, `Counter`, `NewScriptCounter`, `IncrWindowScript`); `middleware.RateLimit` / `RateLimitByKey` / `WindowLimiter` are thin gin adapters over it, and `RedisCounter`, `ScriptEvaluator`, `NewScriptCounter`, `IncrWindowScript` are no longer in `middleware`. Requires the go-libs release with these packages.
- Removed `tz` (no users).
- Removed `singleflight` (use `golang.org/x/sync/singleflight` directly), `mcpx` and `internal/panicsafe` (MCP tool panic wrapping now lives in demo-mcp-server), and the `grpcx` nested module (the deadline check now lives in demo-rpc-server). `errcode` drops the gRPC mapping: `GRPCCode`, `WithGRPCCode` and the `GRPC*` constants.
- `telemetry.LoadConfig(src Source)` takes the config source (`viper.GetViper()` satisfies it); the telemetry module no longer depends on viper.
- `def.AuthorizationToken` removed: the kit never read it; applications define their own auth header names.
- go-app-kit is documented as this repository's in-house framework rather than a general-purpose library.

### Fixed

- `middleware.Recovery` re-panics `http.ErrAbortHandler` instead of turning a deliberate abort into a logged 500.
- `core.Message` passes `ErrCode.Args` to the translation.
- `lifecycle.Application.Shutdown` joins the closer errors with `errors.Join`, so `errors.Is(err, context.DeadlineExceeded)` works.
- `middleware.CORS` / `SecurityHeaders` are built once instead of per request.

## [0.7.0] - 2026-12-13

### Changed (BREAKING)

- `config.LoadAccessWhitelistConfig` is removed so `config` no longer imports `middleware` (it is documented as pure config with no service dependencies). Nothing in this repo used it; build `middleware.AccessWhitelistConfig` from viper in the application.

## [0.6.2] - 2026-12-12

### Changed

- `middleware` rate limiting uses a small built-in token bucket instead of `github.com/juju/ratelimit`, which is LGPL-3.0 (with a linking exception that license scanners do not recognise). No behaviour change: a bucket starts full, gains one token per interval and is capped at its capacity. One dependency fewer.

## [0.6.1] - 2026-12-12

## [0.6.0] - 2026-12-12

### Changed (BREAKING)

- `grpcx` and `telemetry` are now nested modules (`github.com/andywang2011/go-app-kit/grpcx`, `.../telemetry`); import paths are unchanged, but the root module no longer requires `google.golang.org/grpc` or OpenTelemetry. Services that use them must `go get` the nested modules.
- `middleware.PrometheusRED` is replaced by `middleware.Metrics(HTTPMetrics)`. The Prometheus implementation is the new nested module `github.com/andywang2011/go-app-kit/prom` (`prom.New(registerer)` / `prom.MustNew`), which registers on a registerer you pass instead of the global default at import time. The root module no longer requires `prometheus/client_golang`.
- `locale` moved to `github.com/andywang2011/go-i18n/locale`.

### Changed

- `archtest` docs and `DefaultServiceRules` no longer describe themselves as demo-specific.
- `go` directive 1.27.5; tests that carried review ids were renamed; `examples`, CoC and CONTRIBUTING removed.

### Removed (BREAKING)

- `middleware.SetTimeZone` (it read `APP_TIMEZONE` on every request). Use `middleware.SetTimeZoneNamed(name)`; it now resolves the zone once at construction.
- The `bootstrap` Nacos path no longer relies on go-nacos reading the environment: `NACOS_*` lookup moved into `bootstrap` (`NacosConfigFromEnv`, `NacosSkipped`, `NacosNamespace`, constants `EnvNacos*`) with an injectable `Getenv` on `Options` / `NacosOptions`. Requires the go-nacos release without `Env*` / `ShouldSkip`.

### Changed

- Uses `go-logging/redact` (`redact.Redactor`, `redact.NewDefaultRedactor`, `redact.SpreadMaps`) and `logging.Config.MaskFields` (renamed from `AESFields`). Requires the go-logging release that contains the `redact` subpackage.

## [0.5.1] - 2026-12-12

### Security

- Requires `go-nacos` v0.3.1 and `golang.org/x/net` 0.64.0 (GO-2026-7051). The `go` directive is now 1.27.5.

## [0.5.0] - 2026-12-11

### Fixed (P2 review items)

- Keyed rate limiter buckets are dropped once idle and capped at 100,000 keys (B81).
- Rate limit responses carry the translated message instead of the i18n key (B84). New `core.Message`.
- A client `X-Request-Id` is only used when it matches `[A-Za-z0-9._:-]{1,128}` (B56).
- `InjectCoreDeps` accepts `core.WithDefaultLanguage` for requests without a language header (B65).

### Changed (config reload)

- S-063: a warning is logged when a `production` config is downloaded from Nacos over plain http.
- S-064: `SetupViperFromPath` uses its own file watcher: a changed file is validated on the side and loaded only when it passes (no window with the bad config live, no rollback). **Behaviour change:** hooks set with `viper.OnConfigChange` are not called.

### Fixed (CORS)

- Default `Access-Control-Allow-Headers` includes `X-Requested-With` and `X-Reauth-Token`, which the admin console sends cross-origin.

### Added

- `lifecycle.Serve` (S-095): runs HTTP servers until a stop signal or a listener failure, drains them with `DrainTimeout` (default 30s), then closes dependencies with a separate, fresh `DepsTimeout` context (default 15s); a second signal calls `Exit(1)`; a listener failure takes the same graceful path and is returned in `Result.ListenErr` instead of `log.Fatal`. `lifecycle.CloseBounded` / `CloseTimeoutError` bound closers that take no context (`sql.DB.Close`, Kafka, ...) by a deadline.

### Changed

- **Breaking (0.x):** `middleware.RedisCounter` is now the single method `IncrWindow(ctx, key, window)` instead of `Incr` + `Expire` (S-065). The two-call form left a key without a TTL when `Expire` failed (or the process died in between), so the key counted up and returned 429 forever. Run the new exported `IncrWindowScript` (INCR, then PEXPIRE when the key is new or has no TTL) in one round trip, or wrap any Lua-capable client with `NewScriptCounter(ScriptEvaluator)`.

### Security

- `bootstrap.ValidateSecrets` matches placeholders case-insensitively and requires `jwt.secret` and `security.blind_index_key` to be at least 32 characters (SEC-008).
- `locale.ParseAcceptLanguage` honours q values (I18-001).
- **Breaking:** `errcode.ErrCode.HTTPStatus` / `WithHTTPStatus` are removed: the error envelope is always HTTP 200 and they had no effect (ARC-001).
- **Breaking:** `middleware.LoggerDisableEncrypt` / `LoggerEnableEncrypt` are removed and `app.aes.disabled` is ignored: log masking cannot be switched off (SEC-007).
- `grpcx.MapError` and `mcpx.ErrMap` no longer send the text of a plain (non-`ErrCode`, non-status) error to the caller; they return `internal error` (S-048). `grpcx.UnaryErrorMapper` logs the original. Behavior change: callers that relied on the text must return an `ErrCode` or a gRPC status error.
- `bootstrap.IsPlaceholderSecret` (and so `ValidateSecrets`) treats a value wrapped in angle brackets, such as the template's `<... openssl rand -hex 32 ...>` hint, as a placeholder (S-013). Outside development a config copied verbatim from the repository template no longer passes for `jwt.secret`, `security.blind_index_key` or custom keys.
- **Breaking (0.x):** `middleware.AccessWhitelist` (S-011). `NewAccessWhitelist` now returns `(*AccessWhitelist, error)`. `Enabled=true` is enforced in every environment, production included (it used to be skipped in production); `Enabled=false` never blocks, in every environment (testing used to enforce regardless). Entries are parsed as CIDRs (`10.0.0.0/8`, `2001:db8::/32`) or single IPs (treated as /32 or /128) and matched with `net/netip` instead of string equality; an invalid entry, an enabled whitelist with an empty list, or `Required=true` with `Enabled=false` makes the constructor return `ErrAccessWhitelistConfig`. New `AccessWhitelistConfig.Required` (viper `access_whitelist.required`), `AccessWhitelist.Enabled()`. A disabled whitelist writes one warning at construction.
- `middleware.PrometheusRED` labels requests that match no route with the fixed `path="unmatched"` instead of the raw URL path (S-066), so scanners can no longer create unbounded `http_requests_total` / `http_request_duration_seconds` series. Dashboards or alerts that selected raw 404 paths must use `path="unmatched"`.
- `errcode.ErrCode.PublicMessage()` added (S-048): Msg, then Key, never Detail. `grpcx.MapError` and `mcpx.ErrMap` now return `PublicMessage()` to callers instead of `Error()` (which still prefers Detail and remains for logs). Behavior change: gRPC status messages and MCP tool text no longer carry `WithDetail` / `WithErr` text.
- `core.Context.Fail` includes the `detail` field only when `Env == def.EnvDevelopment`; an empty or unrecognised Env (for example `prod`, or a missing `InjectCoreDeps`) now hides it. Previously only the exact string `production` hid it.
- Panic recovery no longer returns the stack (S-049). `grpcx.UnaryRecovery` answers `codes.Internal` with the fixed message `internal error`; `mcpx.Wrap` returns the text `internal error`. The panic value (only when it is JSON, redacted) and the stack go to the log. New `grpcx.UnaryRecoveryWithReporter`, `grpcx.PanicReporter` and `mcpx.WrapWithReporter` let callers supply their own reporter. Behavior change: callers that parsed `panic: ...` out of the response will no longer see it.
- `bootstrap.SetupViperFromPath` validates `app.env` and secrets before it starts the file watcher, and every reload is validated again (S-064). A reload that fails `ValidateAppEnv` / `ValidateSecrets` is rejected and the previous valid config is read back into viper; previously the callback only logged a line.
- Access-log redaction tests cover verification codes (`code`, `otp`) and OAuth `client_secret`; behavior comes from go-logging (S-047), so release go-logging first.

## [0.4.4] - 2026-11-30


### Added

- `lifecycle` — Application closer registry (`Register` / `Shutdown` LIFO, aggregated errors).
- `locale` — context locale helpers (`WithLocale` / `FromContext`) and `ParseAcceptLanguage` (en/zh/ja/ko).
- `tz` — context `*time.Location` helpers (`WithLocation` / `FromContext`, default UTC).
- `errcode` — additive `HTTPStatus()` / `GRPCCode()` (int32, grpc/codes mapping without importing grpc) plus `WithHTTPStatus` / `WithGRPCCode`.
- `archtest` — reusable layering import checks (`Options`, `Run`, `DefaultServiceRules`).
- `grpcx` — unary recovery, errcode→status mapper, deadline stub interceptors.
- `mcpx` — MCP-agnostic `ToolResult`, `ErrMap`, panic-safe `Wrap`.
- `middleware.RateLimitByKey` / `ClientIPKey` for per-client process-local rate limiting.
- `middleware.RedisRateLimit` / `RedisCounter` / `TokenBucketLimiter` — Redis fixed-window limiter with injectable Incr/Expire (multi-instance stub).
- `middleware.SetTimeZoneNamed` and UTC default for `SetTimeZone` (`APP_TIMEZONE` override).

### Changed

- Removed `fieldcrypt` compatibility alias directory; import `github.com/andywang2011/go-crypto/field` directly.
- `SetTimeZone` default zone is UTC instead of Asia/Shanghai.
- `core.Handle` resolves language from `Language`, then `Accept-Language` via `locale.ParseAcceptLanguage`, defaulting to `locale.DefaultLocale` (`en`); stores locale on `Request.Context()`.
- `core.Context.FailWithErrCode` prefers `locale.FromContext` when `Localizer` is present and rebuilds the localizer from the i18n engine when available.

## [0.4.3] - 2026-11-30

### Changed

- `fieldcrypt` is now a deprecated compatibility alias that forwards to `github.com/andywang2011/go-crypto/field`. Prefer importing `go-crypto/field` directly.
- Pin `github.com/andywang2011/go-crypto@v0.2.0` and `github.com/andywang2011/go-libs@v0.2.2` in `go.mod` / `go.sum` (removes the temporary `replace => ../go-crypto`).

## [0.4.2] - 2026-11-29

### Changed

- Changelog-only tag; `go.mod` was not updated. Use `v0.4.3` instead.

## [0.4.0] - 2026-11-28

### Added

- `fieldcrypt.KeyProvider` with `LocalKEKProvider` for envelope encryption.
- Envelope ciphertext prefix `env1:` (random DEK wrapped by KEK); legacy `v1:`/`vN:` labels still decrypt when Keys are configured.

### Changed

- When `Config.KeyProvider` is set, `Encrypt` writes `env1:` blobs; without a provider, behaviour remains key-versioned AES-GCM.
- Go toolchain floor `1.27.4` (govulncheck / GO-2026-6859).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

## [0.1.0]

- Initial release: Gin `core.Context`, shared errcodes, middleware stack, bootstrap/config loaders, logging and fieldcrypt helpers.
