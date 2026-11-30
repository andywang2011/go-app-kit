package core

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andywang2011/go-app-kit/def"
	"github.com/andywang2011/go-app-kit/locale"

	"github.com/gin-gonic/gin"
)

func TestResolveLanguage_LanguageHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set(def.Language, "ja")
	if got := resolveLanguage(c); got != "ja" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveLanguage_AcceptLanguageFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if got := resolveLanguage(c); got != "zh" {
		t.Fatalf("got %q want zh", got)
	}
}

func TestResolveLanguage_Default(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	if got := resolveLanguage(c); got != locale.DefaultLocale {
		t.Fatalf("got %q want %q", got, locale.DefaultLocale)
	}
}

func TestHandle_StoresLocaleOnRequestContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var gotLang string
	var gotLocale string
	r := gin.New()
	r.GET("/", Handle(func(c *Context) {
		gotLang = c.Language
		gotLocale = locale.FromContext(c.Request.Context())
		c.Success(nil)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Language", "ko")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if gotLang != "ko" || gotLocale != "ko" {
		t.Fatalf("lang=%q locale=%q", gotLang, gotLocale)
	}
}
