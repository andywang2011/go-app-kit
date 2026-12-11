package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/errcode"

	"github.com/gin-gonic/gin"
)

// IncrWindowScript is the Lua script a RedisCounter must run so the counter
// increment and its TTL are applied in one atomic round trip: INCR, then
// PEXPIRE when the key is new or has no TTL (for example after an earlier
// failure). KEYS[1] is the key, ARGV[1] the window in milliseconds; it returns
// the new counter value.
const IncrWindowScript = `local n = redis.call('INCR', KEYS[1])
if n == 1 or redis.call('PTTL', KEYS[1]) < 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return n`

// RedisCounter is the minimal Redis surface for fixed-window rate limiting.
type RedisCounter interface {
	// IncrWindow atomically increments key by 1 and guarantees it has a TTL of
	// window (set when the key is new or has none), returning the new value.
	// It must be a single round trip, see IncrWindowScript and NewScriptCounter.
	IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error)
}

// ScriptEvaluator runs a Lua script on Redis (for example go-redis Eval).
type ScriptEvaluator interface {
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error)
}

type scriptCounter struct{ eval ScriptEvaluator }

// NewScriptCounter returns a RedisCounter that runs IncrWindowScript through eval.
func NewScriptCounter(eval ScriptEvaluator) (RedisCounter, error) {
	if eval == nil {
		return nil, fmt.Errorf("%w: script evaluator is required", ErrInvalidRate)
	}
	return &scriptCounter{eval: eval}, nil
}

func (c *scriptCounter) IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error) {
	ms := window.Milliseconds()
	if ms < 1 {
		ms = 1
	}
	res, err := c.eval.Eval(ctx, IncrWindowScript, []string{key}, ms)
	if err != nil {
		return 0, err
	}
	switch v := res.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("middleware: unexpected rate limit script result %T", res)
	}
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
	n, err := l.redis.IncrWindow(ctx, rk, l.window)
	if err != nil {
		return false, err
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
				"msg":  core.Message(c, errcode.LibRateLimit),
				"data": nil,
			})
			return
		}
		c.Next()
	}
}

var _ RedisRateLimit = (*TokenBucketLimiter)(nil)
