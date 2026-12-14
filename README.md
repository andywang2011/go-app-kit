# go-app-kit

Shared HTTP application kit for Gin services (context envelope, error codes, middleware, lifecycle). Field encryption lives in `go-crypto/field`.

Packages: `def`, `core`, `errcode`, `middleware`, `singleflight`, `lifecycle`, `tz`, `archtest`, `mcpx`; nested modules (own `go.mod`, same import prefix): `bootstrap` (viper + Nacos startup, with `bootstrap/logging`), `grpcx` (gRPC), `telemetry` (OpenTelemetry), `prom` (Prometheus). `locale` moved to `go-i18n/locale`; root `appkit` defines `Module`.

## Install

```bash
go get github.com/andywang2011/go-app-kit@latest
```

## Quick start

```go
gin.SetMode(gin.TestMode)
r := gin.New()
r.Use(kitmw.Recovery)
r.GET("/ping", core.Handle(func(c *core.Context) {
	c.Success(gin.H{"ok": true})
}))

w := httptest.NewRecorder()
req := httptest.NewRequest("GET", "/ping", nil)
r.ServeHTTP(w, req)
fmt.Println(w.Code)
```

## Examples

Runnable examples are in `example_test.go` and render on pkg.go.dev.

## License

MIT — see [LICENSE](LICENSE).
