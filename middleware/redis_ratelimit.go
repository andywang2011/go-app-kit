package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/andywang2011/go-app-kit/errcode"

	"github.com/gin-gonic/gin"
)

// RedisCounter is the minimal Redis surface for fixed-window rate limiting.
// Implementations typically wrap go-redis INCR + EXPIRE.
type RedisCounter interface {
	// Incr increments key by 1 and returns the new value.
	Incr(ctx context.Context, key string) (int64, error)
	// Expire sets a TTL on key. Idempotent if already set with the same TTL.
	Expire(ctx context.Context, key string, ttl time.Duration) error
}

// RedisRateLimit is a distributed rate limiter backed by RedisCounter.
type RedisRateLimit interface {
	// Allow reports whether one request under key is within limit for the window.
	Allow(ctx context.Context, key string) (bool, error)
	// Handler returns a gin middleware using keyFn (falls back to ClientIP).
	Handler(keyFn RateLimitKeyFunc) gin.HandlerFunc
}

// TokenBucketLimiter is a simple fixed-window counter (not a true token bucket).
// Each key may perform Limit requests per Window; the Redis key TTL is Window.
type TokenBucketLimiter struct {
	redis  RedisCounter
	limit  int64
	window time.Duration
	prefix string
}

// NewTokenBucketLimiter builds a Redis-backed fixed-window limiter.
// limit is max requests per window; window is the fixed window duration.
// prefix namespaces Redis keys (default "rl:").
func NewTokenBucketLimiter(redis RedisCounter, limit int64, window time.Duration, prefix string) (*TokenBucketLimiter, error) {
	if redis == nil {
		return nil, fmt.Errorf("%w: redis counter is required", ErrInvalidRate)
	}
	if limit <= 0 {
		return nil, fmt.Errorf("%w: limit must be positive, got %d", ErrInvalidRate, limit)
	}
	if window <= 0 {
		return nil, fmt.Errorf("%w: window must be positive", ErrInvalidRate)
	}
	if prefix == "" {
		prefix = "rl:"
	}
	return &TokenBucketLimiter{redis: redis, limit: limit, window: window, prefix: prefix}, nil
}

// Allow increments the fixed-window counter for key and returns whether under limit.
func (l *TokenBucketLimiter) Allow(ctx context.Context, key string) (bool, error) {
	if key == "" {
		key = "_"
	}
	rk := l.prefix + key
	n, err := l.redis.Incr(ctx, rk)
	if err != nil {
		return false, err
	}
	if n == 1 {
		if err := l.redis.Expire(ctx, rk, l.window); err != nil {
			return false, err
		}
	}
	return n <= l.limit, nil
}

// Handler returns gin middleware. On Redis errors the request is rejected (fail-closed).
func (l *TokenBucketLimiter) Handler(keyFn RateLimitKeyFunc) gin.HandlerFunc {
	if keyFn == nil {
		keyFn = ClientIPKey
	}
	return func(c *gin.Context) {
		key := keyFn(c)
		if key == "" {
			key = c.ClientIP()
		}
		ok, err := l.Allow(c.Request.Context(), key)
		if err != nil || !ok {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code": errcode.LibRateLimit.Code,
				"msg":  errcode.LibRateLimit.String(),
				"data": nil,
			})
			return
		}
		c.Next()
	}
}

var _ RedisRateLimit = (*TokenBucketLimiter)(nil)
