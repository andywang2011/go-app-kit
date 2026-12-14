package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/errcode"

	"github.com/andywang2011/go-libs/ratelimit"
	"github.com/gin-gonic/gin"
)

// ErrInvalidRate is returned (wrapped) by RateLimit when rate is not positive.
var ErrInvalidRate = errors.New("middleware: invalid rate limit")

// RateLimitKeyFunc derives a rate-limit key from the request (e.g. client IP).
type RateLimitKeyFunc func(c *gin.Context) string

// RateLimit returns a process-local token-bucket rate limiter allowing up to
// rate requests per second (burst = rate). Prefer RateLimitByKey in production
// so one client cannot exhaust the shared bucket.
func RateLimit(rate int64) (gin.HandlerFunc, error) {
	return RateLimitByKey(rate, func(*gin.Context) string { return "_global_" })
}

// RateLimitByKey returns a process-local per-key token-bucket limiter
// (ratelimit.Keyed): each key gets rate requests per second (burst = rate).
// Use WindowLimiter for a limit shared by several instances.
func RateLimitByKey(rate int64, keyFn RateLimitKeyFunc) (gin.HandlerFunc, error) {
	if keyFn == nil {
		return nil, fmt.Errorf("%w: key function is required", ErrInvalidRate)
	}
	keyed, err := ratelimit.NewKeyed(rate, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRate, err)
	}
	return func(c *gin.Context) {
		key := keyFn(c)
		if key == "" {
			key = c.ClientIP()
		}
		if !keyed.Allow(key) {
			abortRateLimited(c)
			return
		}
		c.Next()
	}, nil
}

func abortRateLimited(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"code": errcode.LibRateLimit.Code,
		"msg":  core.Message(c, errcode.LibRateLimit),
		"data": nil,
	})
}

// ClientIPKey returns the request client IP for RateLimitByKey.
func ClientIPKey(c *gin.Context) string {
	return c.ClientIP()
}
