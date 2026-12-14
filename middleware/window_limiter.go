package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/andywang2011/go-libs/ratelimit"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/errcode"

	"github.com/gin-gonic/gin"
)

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

// WindowLimiter is the gin adapter of ratelimit.Window: each key may make
// Limit requests per Window across every instance sharing the counter.
type WindowLimiter struct {
	window *ratelimit.Window
	cfg    WindowLimitConfig
}

// NewWindowLimiter builds a fixed-window limiter over counter.
//
// counter is the shared store; for Redis use ratelimit.NewScriptCounter over a
// client with Eval.
func NewWindowLimiter(counter ratelimit.Counter, cfg WindowLimitConfig) (*WindowLimiter, error) {
	w, err := ratelimit.NewWindow(counter, ratelimit.WindowConfig{Limit: cfg.Limit, Window: cfg.Window, Prefix: cfg.Prefix})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRate, err)
	}
	return &WindowLimiter{window: w, cfg: cfg}, nil
}

// Allow counts one request for key and reports whether it is within the limit.
func (l *WindowLimiter) Allow(ctx context.Context, key string) (bool, error) {
	return l.window.Allow(ctx, key)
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
			abortRateLimited(c)
			return
		}
		c.Next()
	}
}
