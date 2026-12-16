package middleware_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/andywang2011/go-app-kit/core"
	kitmw "github.com/andywang2011/go-app-kit/middleware"
	"github.com/gin-gonic/gin"
)

// RateLimit shares one process-local bucket across every caller, so a single
// noisy client can starve the rest. It suits a global safety cap; per-client
// limiting needs RateLimitByKey.
func ExampleRateLimit() {
	gin.SetMode(gin.TestMode)

	limiter, err := kitmw.RateLimit(2) // 2 requests per second, burst 2
	if err != nil {
		panic(err)
	}

	r := gin.New()
	r.Use(limiter)
	r.GET("/ping", core.Handle(func(c *core.Context) { c.Success(nil) }))

	for i := 1; i <= 4; i++ {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ping", nil))
		fmt.Printf("request %d -> %d\n", i, w.Code)
	}

	// Output:
	// request 1 -> 200
	// request 2 -> 200
	// request 3 -> 429
	// request 4 -> 429
}

// RateLimitByKey gives each key its own bucket, so one client's burst does not
// affect another's. ClientIPKey keys by client IP; a signed-in service would
// key by account or API key instead.
func ExampleRateLimitByKey() {
	gin.SetMode(gin.TestMode)

	limiter, err := kitmw.RateLimitByKey(1, kitmw.ClientIPKey)
	if err != nil {
		panic(err)
	}

	r := gin.New()
	r.Use(limiter)
	r.GET("/ping", core.Handle(func(c *core.Context) { c.Success(nil) }))

	call := func(ip string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.RemoteAddr = ip + ":12345"
		r.ServeHTTP(w, req)
		return w.Code
	}

	fmt.Println("client A first:", call("192.0.2.1"))
	fmt.Println("client A again:", call("192.0.2.1"))
	fmt.Println("client B, own bucket:", call("192.0.2.2"))

	// Output:
	// client A first: 200
	// client A again: 429
	// client B, own bucket: 200
}

// The baseline security headers are sent on every response. HSTS is withheld
// on a plaintext hop unless TLSTermination declares that a trusted upstream
// terminated TLS, so a local HTTP run does not pin a browser to HTTPS.
func ExampleNewSecurityHeaders() {
	gin.SetMode(gin.TestMode)

	cfg := kitmw.DefaultSecurityHeadersConfig()
	cfg.Enabled = true
	cfg.HSTS = true

	r := gin.New()
	r.Use(core.Handle(kitmw.NewSecurityHeaders(cfg)))
	r.GET("/ping", core.Handle(func(c *core.Context) { c.Success(nil) }))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ping", nil))

	fmt.Println("X-Content-Type-Options:", w.Header().Get("X-Content-Type-Options"))
	fmt.Println("X-Frame-Options:", w.Header().Get("X-Frame-Options"))
	fmt.Println("HSTS on a plaintext hop:", w.Header().Get("Strict-Transport-Security") == "")

	// Output:
	// X-Content-Type-Options: nosniff
	// X-Frame-Options: DENY
	// HSTS on a plaintext hop: true
}
