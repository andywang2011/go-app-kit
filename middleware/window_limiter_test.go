package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type fakeRedis struct {
	mu   sync.Mutex
	vals map[string]int64
	ttl  map[string]time.Duration
}

func newFakeRedis() *fakeRedis {
	return &fakeRedis{vals: map[string]int64{}, ttl: map[string]time.Duration{}}
}

func (f *fakeRedis) IncrWindow(_ context.Context, key string, window time.Duration) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vals[key]++
	if _, ok := f.ttl[key]; !ok {
		f.ttl[key] = window
	}
	return f.vals[key], nil
}

func TestWindowLimiterAllow(t *testing.T) {
	r := newFakeRedis()
	lim, err := NewWindowLimiter(r, WindowLimitConfig{Limit: 2, Window: time.Minute, Prefix: "t:"})
	if err != nil {
		t.Fatal(err)
	}
	ok, err := lim.Allow(context.Background(), "a")
	if err != nil || !ok {
		t.Fatalf("1: ok=%v err=%v", ok, err)
	}
	ok, err = lim.Allow(context.Background(), "a")
	if err != nil || !ok {
		t.Fatalf("2: ok=%v err=%v", ok, err)
	}
	ok, err = lim.Allow(context.Background(), "a")
	if err != nil || ok {
		t.Fatalf("3 should deny: ok=%v err=%v", ok, err)
	}
	if r.ttl["t:a"] != time.Minute {
		t.Fatalf("ttl=%v", r.ttl["t:a"])
	}
	// Isolated keys.
	ok, err = lim.Allow(context.Background(), "b")
	if err != nil || !ok {
		t.Fatalf("b: ok=%v err=%v", ok, err)
	}
}

func TestWindowLimiterHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	lim, err := NewWindowLimiter(newFakeRedis(), WindowLimitConfig{Limit: 1, Window: time.Minute, Prefix: ""})
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.Use(lim.Handler(func(c *gin.Context) string { return c.GetHeader("X-Client") }))
	r.GET("/t", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	req := httptest.NewRequest(http.MethodGet, "/t", nil)
	req.Header.Set("X-Client", "c1")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req)
	if w1.Code != http.StatusNoContent {
		t.Fatalf("first=%d", w1.Code)
	}
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("second=%d", w2.Code)
	}
}

func TestNewWindowLimiterValidation(t *testing.T) {
	if _, err := NewWindowLimiter(nil, WindowLimitConfig{Limit: 1, Window: time.Second, Prefix: ""}); err == nil {
		t.Fatal("nil redis")
	}
	if _, err := NewWindowLimiter(newFakeRedis(), WindowLimitConfig{Limit: 0, Window: time.Second, Prefix: ""}); err == nil {
		t.Fatal("bad limit")
	}
	if _, err := NewWindowLimiter(newFakeRedis(), WindowLimitConfig{Limit: 1, Window: 0, Prefix: ""}); err == nil {
		t.Fatal("bad window")
	}
}

// flakyRedis fails the first call before touching state, like a Redis blip.
type flakyRedis struct {
	*fakeRedis
	failed bool
}

func (f *flakyRedis) IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error) {
	if !f.failed {
		f.failed = true
		return 0, context.DeadlineExceeded
	}
	return f.fakeRedis.IncrWindow(ctx, key, window)
}

func TestWindowLimiter_HandlerRejectsOnRedisError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := &flakyRedis{fakeRedis: newFakeRedis()}
	lim, _ := NewWindowLimiter(r, WindowLimitConfig{Limit: 100, Window: time.Minute, Prefix: ""})
	e := gin.New()
	e.Use(lim.Handler(nil))
	e.GET("/t", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/t", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("fail-closed 503 expected, got %d", w.Code)
	}
}

func TestWindowLimiter_FailOpenAndOnError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var seen int
	lim, _ := NewWindowLimiter(&flakyRedis{fakeRedis: newFakeRedis()}, WindowLimitConfig{
		Limit: 1, Window: time.Minute, FailOpen: true, OnError: func(error) { seen++ },
	})
	e := gin.New()
	e.Use(lim.Handler(nil))
	e.GET("/t", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/t", nil))
	if w.Code != http.StatusNoContent || seen != 1 {
		t.Fatalf("fail-open: code=%d errors seen=%d", w.Code, seen)
	}
}
