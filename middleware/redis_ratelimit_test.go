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

func (f *fakeRedis) Incr(_ context.Context, key string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vals[key]++
	return f.vals[key], nil
}

func (f *fakeRedis) Expire(_ context.Context, key string, ttl time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ttl[key] = ttl
	return nil
}

func TestTokenBucketLimiterAllow(t *testing.T) {
	r := newFakeRedis()
	lim, err := NewTokenBucketLimiter(r, 2, time.Minute, "t:")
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

func TestTokenBucketLimiterHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	lim, err := NewTokenBucketLimiter(newFakeRedis(), 1, time.Minute, "")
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

func TestNewTokenBucketLimiterValidation(t *testing.T) {
	if _, err := NewTokenBucketLimiter(nil, 1, time.Second, ""); err == nil {
		t.Fatal("nil redis")
	}
	if _, err := NewTokenBucketLimiter(newFakeRedis(), 0, time.Second, ""); err == nil {
		t.Fatal("bad limit")
	}
	if _, err := NewTokenBucketLimiter(newFakeRedis(), 1, 0, ""); err == nil {
		t.Fatal("bad window")
	}
}
