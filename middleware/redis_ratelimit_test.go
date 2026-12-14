package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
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

// S-065: a failed call followed by a successful one leaves the key with a TTL.
func TestWindowLimiter_FailureDoesNotLeaveKeyWithoutTTL(t *testing.T) {
	r := &flakyRedis{fakeRedis: newFakeRedis()}
	lim, err := NewWindowLimiter(r, WindowLimitConfig{Limit: 100, Window: time.Minute, Prefix: "t:"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lim.Allow(context.Background(), "ip"); err == nil {
		t.Fatal("first Allow should surface the Redis error")
	}
	if _, err := lim.Allow(context.Background(), "ip"); err != nil {
		t.Fatalf("second Allow: %v", err)
	}
	r.mu.Lock()
	ttl, ok := r.ttl["t:ip"]
	r.mu.Unlock()
	if !ok || ttl != time.Minute {
		t.Fatalf("key t:ip has no TTL after recovery (ttl=%v set=%v)", ttl, ok)
	}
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

// The script must increment and (re)apply the TTL in one round trip, including
// when the key exists without a TTL.
func TestIncrWindowScript_Contract(t *testing.T) {
	for _, want := range []string{"INCR", "PEXPIRE", "PTTL", "n == 1", "< 0"} {
		if !strings.Contains(IncrWindowScript, want) {
			t.Errorf("script missing %q:\n%s", want, IncrWindowScript)
		}
	}
}

type fakeEval struct {
	script string
	keys   []string
	args   []interface{}
	res    interface{}
	err    error
}

func (f *fakeEval) Eval(_ context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
	f.script, f.keys, f.args = script, keys, args
	return f.res, f.err
}

func TestScriptCounter_IncrWindow(t *testing.T) {
	ev := &fakeEval{res: int64(3)}
	c, err := NewScriptCounter(ev)
	if err != nil {
		t.Fatal(err)
	}
	n, err := c.IncrWindow(context.Background(), "rl:a", 1500*time.Millisecond)
	if err != nil || n != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if ev.script != IncrWindowScript || len(ev.keys) != 1 || ev.keys[0] != "rl:a" {
		t.Fatalf("script/keys: %q %v", ev.script, ev.keys)
	}
	if len(ev.args) != 1 || ev.args[0] != int64(1500) {
		t.Fatalf("args = %v, want window in ms", ev.args)
	}
	// Sub-millisecond windows still get a TTL.
	if _, err := c.IncrWindow(context.Background(), "k", time.Microsecond); err != nil || ev.args[0] != int64(1) {
		t.Fatalf("args = %v err=%v", ev.args, err)
	}
}

func TestScriptCounter_ResultTypesAndErrors(t *testing.T) {
	ev := &fakeEval{res: 5}
	c, _ := NewScriptCounter(ev)
	if n, err := c.IncrWindow(context.Background(), "k", time.Second); err != nil || n != 5 {
		t.Fatalf("int result: n=%d err=%v", n, err)
	}
	ev.res = "oops"
	if _, err := c.IncrWindow(context.Background(), "k", time.Second); err == nil {
		t.Fatal("unexpected result type must error")
	}
	ev.err = context.Canceled
	if _, err := c.IncrWindow(context.Background(), "k", time.Second); err == nil {
		t.Fatal("eval error must propagate")
	}
	if _, err := NewScriptCounter(nil); err == nil {
		t.Fatal("nil evaluator must be rejected")
	}
}
