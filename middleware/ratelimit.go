package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/andywang2011/go-app-kit/errcode"

	"github.com/gin-gonic/gin"
	"github.com/juju/ratelimit"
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

// RateLimitByKey returns a process-local per-key token-bucket limiter.
// Keys are isolated; each key gets its own bucket of size `rate` tokens/sec.
// This is still single-process: use TokenBucketLimiter / RedisRateLimit for multi-instance HA.
func RateLimitByKey(rate int64, keyFn RateLimitKeyFunc) (gin.HandlerFunc, error) {
	if rate <= 0 {
		return nil, fmt.Errorf("%w: rate must be positive, got %d", ErrInvalidRate, rate)
	}
	if keyFn == nil {
		return nil, fmt.Errorf("%w: key function is required", ErrInvalidRate)
	}
	interval := time.Duration(int64(time.Second) / rate)
	if interval <= 0 {
		interval = time.Nanosecond // rate above 1e9/s: ratelimit panics on a zero interval
	}

	var (
		mu      sync.Mutex
		buckets = make(map[string]*ratelimit.Bucket)
	)
	getBucket := func(key string) *ratelimit.Bucket {
		mu.Lock()
		defer mu.Unlock()
		if b, ok := buckets[key]; ok {
			return b
		}
		b := ratelimit.NewBucket(interval, rate)
		buckets[key] = b
		return b
	}

	return func(c *gin.Context) {
		key := keyFn(c)
		if key == "" {
			key = c.ClientIP()
		}
		if getBucket(key).TakeAvailable(1) <= 0 {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code": errcode.LibRateLimit.Code,
				"msg":  errcode.LibRateLimit.String(),
				"data": nil,
			})
			return
		}
		c.Next()
	}, nil
}

// ClientIPKey returns the request client IP for RateLimitByKey.
func ClientIPKey(c *gin.Context) string {
	return c.ClientIP()
}
