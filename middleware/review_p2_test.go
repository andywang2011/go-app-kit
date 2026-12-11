package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/def"
	libI18n "github.com/andywang2011/go-i18n"
	"github.com/gin-gonic/gin"
)

func serveP2(h []gin.HandlerFunc, header http.Header) *httptest.ResponseRecorder {
	r := gin.New()
	r.GET("/", append(h, func(c *gin.Context) { c.String(200, c.GetString(def.XRequestID)) })...)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for k, v := range header {
		req.Header[k] = v
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// B56: a request id from the client is kept only when it is short and plain.
func TestB56_RequestIDValidated(t *testing.T) {
	for _, bad := range []string{strings.Repeat("a", 129), "a b", `x"}`, "id\u202e"} {
		got := serveP2([]gin.HandlerFunc{SetV}, http.Header{def.XRequestID: {bad}}).Body.String()
		if got == bad || got == "" {
			t.Errorf("%q kept as %q", bad, got)
		}
	}
	if got := serveP2([]gin.HandlerFunc{SetV}, http.Header{def.XRequestID: {"req-1.a:b_c"}}).Body.String(); got != "req-1.a:b_c" {
		t.Errorf("valid id replaced: %q", got)
	}
}

func p2Engine(t *testing.T) *libI18n.Engine {
	t.Helper()
	dir := t.TempDir()
	for lang, text := range map[string]string{"en": "busy", "zh": "\u7e41\u5fd9"} {
		if err := os.WriteFile(filepath.Join(dir, lang+".json"), []byte(`[{"id":"web.lib_rate_limit","translation":"`+text+`"}]`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e, err := libI18n.NewEngine(libI18n.Config{Dir: dir, DefaultLang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// B84 + B65: the 429 message is translated, in the configured default language
// when the request names none.
func TestB84_RateLimitMessageLocalized(t *testing.T) {
	rl, err := RateLimitByKey(1, ClientIPKey)
	if err != nil {
		t.Fatal(err)
	}
	chain := []gin.HandlerFunc{InjectCoreDeps(p2Engine(t), "development", core.WithDefaultLanguage("zh")), rl}
	serveP2(chain, nil)
	w := serveP2(chain, nil)
	if w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), "\u7e41\u5fd9") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}

// B81: idle buckets are dropped, so the map does not grow with every new key.
func TestB81_IdleBucketsEvicted(t *testing.T) {
	b := newBucketSet(1000, time.Millisecond, 10)
	for i := range 100 {
		b.get(strings.Repeat("k", i+1))
		if i%10 == 9 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if n := b.size(); n > 10 {
		t.Fatalf("%d buckets kept, cap 10", n)
	}
}
