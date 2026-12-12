package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
)

// UnmatchedPathLabel is the path label for requests that match no route.
const UnmatchedPathLabel = "unmatched"

// HTTPMetrics receives one observation per finished request. Implementations
// (for example the go-app-kit/prom module) decide how to record it; the
// middleware package itself carries no metrics library.
type HTTPMetrics interface {
	ObserveRequest(method, path string, status int, d time.Duration)
}

// Metrics records every request into m. The path is the matched route
// template, or UnmatchedPathLabel when no route matched: the raw URL is
// attacker controlled and would create an unbounded number of series.
// A nil m returns a pass-through handler.
func Metrics(m HTTPMetrics) gin.HandlerFunc {
	if m == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		path := c.FullPath()
		if path == "" {
			path = UnmatchedPathLabel
		}
		m.ObserveRequest(c.Request.Method, path, c.Writer.Status(), time.Since(start))
	}
}
