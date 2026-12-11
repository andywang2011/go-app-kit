package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andywang2011/go-app-kit/def"
	"github.com/andywang2011/go-app-kit/errcode"
	"github.com/andywang2011/go-app-kit/locale"
	libI18n "github.com/andywang2011/go-i18n"

	"github.com/gin-gonic/gin"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
)

func init() { gin.SetMode(gin.TestMode) }

func newTestContext() (*Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	gc, _ := gin.CreateTestContext(w)
	gc.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	return &Context{Context: gc}, w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("unmarshal %q: %v", w.Body.String(), err)
	}
	return m
}

func TestContextSuccess(t *testing.T) {
	c, w := newTestContext()
	c.Success(gin.H{"ok": true})
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	m := decode(t, w)
	if m["code"].(float64) != 200 || m["msg"] != "success" {
		t.Fatalf("body = %v", m)
	}
}

func TestContextFailHidesDetailInProduction(t *testing.T) {
	c, w := newTestContext()
	c.Env = def.EnvProduction
	c.Fail(40100, "bad", "secret detail", nil)
	m := decode(t, w)
	if _, ok := m["detail"]; ok {
		t.Fatalf("detail must be hidden in production: %v", m)
	}

	c2, w2 := newTestContext()
	c2.Env = def.EnvDevelopment
	c2.Fail(40100, "bad", "shown detail", nil)
	m2 := decode(t, w2)
	if m2["detail"] != "shown detail" {
		t.Fatalf("detail must be shown in dev: %v", m2)
	}
}

// S-048: only an explicit development environment may expose the debug detail.
func TestContextFailHidesDetailUnlessDevelopment(t *testing.T) {
	for _, env := range []string{"", "prod", "Production", "staging", "testing", "unknown"} {
		c, w := newTestContext()
		c.Env = env
		c.Fail(40001, "bad", "sql: secret-row", nil)
		m := decode(t, w)
		if _, ok := m["detail"]; ok {
			t.Errorf("env %q: detail must be hidden: %v", env, m)
		}
		if m["msg"] != "bad" {
			t.Errorf("env %q: msg = %v", env, m["msg"])
		}
	}
}

func TestContextFailWithErrCode_EmptyEnvHidesDetail(t *testing.T) {
	c, w := newTestContext()
	c.FailWithErrCode(errcode.WebInvalidParam.WithDetail("sql: secret-row"), nil)
	if body := w.Body.String(); strings.Contains(body, "secret-row") {
		t.Fatalf("detail leaked with empty Env: %s", body)
	}
}

func TestContextFailWithErrCode(t *testing.T) {
	c, w := newTestContext()
	c.FailWithErrCode(errcode.WebTokenExpired, nil)
	m := decode(t, w)
	if int(m["code"].(float64)) != errcode.WebTokenExpired.Code {
		t.Fatalf("code = %v", m["code"])
	}

	c2, w2 := newTestContext()
	c2.FailWithErrCode(nil, nil)
	m2 := decode(t, w2)
	if int(m2["code"].(float64)) != 500 {
		t.Fatalf("nil errcode should map to 500: %v", m2)
	}
}

func TestContextFailWithErrCode_UsesLocaleFromContext(t *testing.T) {
	dir := t.TempDir()
	key := errcode.WebTokenExpired.Key
	if key == "" {
		t.Skip("WebTokenExpired has empty Key")
	}
	content := `[{"id":"` + key + `","translation":"` + "\u4ee4\u724c\u5df2\u8fc7\u671f" + `"}]`
	if err := os.WriteFile(filepath.Join(dir, "zh.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	eng, err := libI18n.NewEngine(libI18n.Config{Dir: dir, DefaultLang: "en"})
	if err != nil {
		t.Fatal(err)
	}

	c, w := newTestContext()
	SetCoreDepsOnGin(c.Context, eng, def.EnvDevelopment)
	c.Request = c.Request.WithContext(locale.WithLocale(c.Request.Context(), "zh"))
	c.Localizer = goi18n.NewLocalizer(eng.Bundle, "en", "en") // stale localizer; FromContext should win
	c.FailWithErrCode(errcode.WebTokenExpired, nil)
	m := decode(t, w)
	if m["msg"] != "\u4ee4\u724c\u5df2\u8fc7\u671f" {
		t.Fatalf("msg = %v (Language=%q)", m["msg"], c.Language)
	}
}

type fakeSubject struct {
	id  int
	typ string
	ct  string
}

func (f fakeSubject) ID() int            { return f.id }
func (f fakeSubject) Type() string       { return f.typ }
func (f fakeSubject) ClientType() string { return f.ct }

func TestContextSubject(t *testing.T) {
	c, _ := newTestContext()
	if c.Subject() != nil {
		t.Fatal("subject should start nil")
	}
	c.SetSubject(fakeSubject{id: 7, typ: "member", ct: "web"})
	s := c.Subject()
	if s == nil || s.ID() != 7 || s.Type() != "member" || s.ClientType() != "web" {
		t.Fatalf("subject = %+v", s)
	}
}

// compile-time check that fakeSubject satisfies Subject.
var _ Subject = fakeSubject{}
