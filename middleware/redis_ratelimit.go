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

// WindowLimitConfig configures NewWindowLimiter.
type WindowLimitConfig struct {
	// Limit is the number of requests one key may make per Window.
	Limit int64
	// Window is the fixed window length.
	Window time.Duration
	// Prefix namespaces the counter keys; empty means "rl:".
	Prefix string
	// FailOpen lets requests through when the counter store fails. The default
	// (false) refuses them with 503: pick FailOpen for a coarse global limiter
	// whose outage must not take the API down, keep it false for limits that
	// guard credentials or costs (login, SMS).
	FailOpen bool
	// OnError, when set, receives every counter store error.
	OnError func(err error)
}

// WindowLimiter is a distributed fixed-window counter: each key may make Limit
// requests per Window; the counter key expires with the window.
type WindowLimiter struct {
	counter RedisCounter
	cfg     WindowLimitConfig
}

// NewWindowLimiter builds a fixed-window limiter over counter.
func NewWindowLimiter(counter RedisCounter, cfg WindowLimitConfig) (*WindowLimiter, error) {
	if counter == nil {
		return nil, fmt.Errorf("%w: redis counter is required", ErrInvalidRate)
	}
	if cfg.Limit <= 0 {
		return nil, fmt.Errorf("%w: limit must be positive, got %d", ErrInvalidRate, cfg.Limit)
	}
	if cfg.Window <= 0 {
		return nil, fmt.Errorf("%w: window must be positive", ErrInvalidRate)
	}
	if cfg.Prefix == "" {
		cfg.Prefix = "rl:"
	}
	return &WindowLimiter{counter: counter, cfg: cfg}, nil
}

// Allow increments the counter for key and reports whether it is within the limit.
func (l *WindowLimiter) Allow(ctx context.Context, key string) (bool, error) {
	if key == "" {
		key = "_"
	}
	n, err := l.counter.IncrWindow(ctx, l.cfg.Prefix+key, l.cfg.Window)
	if err != nil {
		return false, err
	}
	return n <= l.cfg.Limit, nil
}

// Handler returns gin middleware keyed by keyFn (nil or an empty key means the
// client IP). Over the limit it answers 429; a counter store error answers 503,
// or passes the request when FailOpen is set.
func (l *WindowLimiter) Handler(keyFn RateLimitKeyFunc) gin.HandlerFunc {
	if keyFn == nil {
		keyFn = ClientIPKey
	}
	return func(c *gin.Context) {
		key := keyFn(c)
		if key == "" {
			key = c.ClientIP()
		}
		ok, err := l.Allow(c.Request.Context(), key)
		if err != nil {
			if l.cfg.OnError != nil {
				l.cfg.OnError(err)
			}
			if l.cfg.FailOpen {
				c.Next()
				return
			}
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"code": errcode.WebNetworkBusy.Code,
				"msg":  core.Message(c, errcode.WebNetworkBusy),
				"data": nil,
			})
			return
		}
		if !ok {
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
