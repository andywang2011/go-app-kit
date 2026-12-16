# go-app-kit

In-house application framework for this repository's Gin services (context envelope, error codes, middleware). It carries the services' shared conventions and is not meant as a general-purpose library; framework-agnostic pieces (`lifecycle`, `archtest`, `ratelimit`) live in `go-libs`. Field encryption lives in `go-crypto/field`.
Packages: `def`, `core`, `errcode`, `middleware`; nested modules (own `go.mod`, same import prefix): `bootstrap` (layered config loading, with `bootstrap/logging`), `bootstrap/nacos` (optional Nacos source), `telemetry` (OpenTelemetry), `prom` (Prometheus). `locale` moved to `go-i18n/locale`; root `appkit` defines `Module`.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-app-kit.svg)](https://pkg.go.dev/github.com/andywang2011/go-app-kit)
[![test](https://github.com/andywang2011/go-app-kit/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-app-kit/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-app-kit@latest
```

## Quick start

```go
r := gin.New()

// Recovery first, then the request-scoped logger and the kit dependencies
// that build core.Context (i18n engine, error-detail policy).
r.Use(gin.HandlerFunc(kitmw.Recovery))
r.Use(kitmw.NewLogging(kitmw.LoggingConfig{}))
r.Use(kitmw.InjectCoreDeps(i18nEngine))
r.Use(kitmw.NewSecurityHeaders(kitmw.SecurityHeadersConfig{}))

// core.Handle turns a kit handler into a gin handler. The *core.Context it
// receives embeds *gin.Context and the request logger, and renders the
// {code,msg,data} envelope through Success / FailWithErrCode.
r.GET("/users/:id", core.Handle(func(c *core.Context) {
	u, err := users.Get(c, c.Param("id"))
	if err != nil {
		c.FailWithErrCode(errcode.WebNoRecord, nil)
		return
	}
	c.Success(u)
}))

if err := r.Run(":8080"); err != nil {
	return err
}
```

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-app-kit#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
