package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/def"

	"github.com/gin-gonic/gin"
)

func newWhitelistRouter(t *testing.T, env string, cfg AccessWhitelistConfig, trusted []string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := r.SetTrustedProxies(trusted); err != nil {
		t.Fatal(err)
	}
	r.Use(core.Handle(newWL(t, env, cfg).Handle))
	r.GET("/t", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	return r
}

func doWhitelistReq(r *gin.Engine, remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/t", nil)
	req.RemoteAddr = remoteAddr
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	r.ServeHTTP(w, req)
	return w
}

func TestAccessWhitelist_ForgedXFFCannotBypass(t *testing.T) {
	cfg := AccessWhitelistConfig{Enabled: true, CIDRs: []string{"10.0.0.1"}}
	// No trusted proxies: forwarded headers must be ignored.
	r := newWhitelistRouter(t, def.EnvTesting, cfg, nil)

	w := doWhitelistReq(r, "203.0.113.9:1234", map[string]string{
		"X-Forwarded-For":          "10.0.0.1",
		"X-Original-Forwarded-For": "10.0.0.1",
	})
	if w.Code == http.StatusNoContent {
		t.Fatal("forged X-Forwarded-For bypassed whitelist")
	}
}

func TestAccessWhitelist_AllowsWhitelistedRemoteIP(t *testing.T) {
	cfg := AccessWhitelistConfig{Enabled: true, CIDRs: []string{"10.0.0.1"}}
	r := newWhitelistRouter(t, def.EnvTesting, cfg, nil)

	w := doWhitelistReq(r, "10.0.0.1:1234", nil)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d want 204", w.Code)
	}
}

func TestAccessWhitelist_TrustedProxyXFFHonored(t *testing.T) {
	cfg := AccessWhitelistConfig{Enabled: true, CIDRs: []string{"10.0.0.1"}}
	r := newWhitelistRouter(t, def.EnvTesting, cfg, []string{"192.0.2.1"})

	w := doWhitelistReq(r, "192.0.2.1:1234", map[string]string{"X-Forwarded-For": "10.0.0.1"})
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d want 204 via trusted proxy", w.Code)
	}
}

func TestAccessWhitelist_UntrustedProxyXFFIgnored(t *testing.T) {
	cfg := AccessWhitelistConfig{Enabled: true, CIDRs: []string{"10.0.0.1"}}
	r := newWhitelistRouter(t, def.EnvTesting, cfg, []string{"192.0.2.1"})

	w := doWhitelistReq(r, "198.51.100.7:1234", map[string]string{"X-Forwarded-For": "10.0.0.1"})
	if w.Code == http.StatusNoContent {
		t.Fatal("XFF from untrusted peer bypassed whitelist")
	}
}

func TestAccessWhitelist_EnabledEnforcedInEveryEnv(t *testing.T) {
	cfg := AccessWhitelistConfig{Enabled: true, CIDRs: []string{"10.0.0.1"}}
	for _, env := range []string{def.EnvProduction, def.EnvStaging, def.EnvTesting, def.EnvDevelopment, "dev", ""} {
		r := newWhitelistRouter(t, env, cfg, nil)
		if w := doWhitelistReq(r, "203.0.113.9:1", nil); w.Code == http.StatusNoContent {
			t.Fatalf("env=%q: non-whitelisted IP was allowed", env)
		}
		if w := doWhitelistReq(r, "10.0.0.1:1", nil); w.Code != http.StatusNoContent {
			t.Fatalf("env=%q: whitelisted IP status=%d want 204", env, w.Code)
		}
	}
}

func TestAccessWhitelist_DisabledDoesNotBlock(t *testing.T) {
	off := AccessWhitelistConfig{Enabled: false}
	for _, env := range []string{def.EnvProduction, def.EnvStaging, def.EnvTesting, def.EnvDevelopment} {
		if w := doWhitelistReq(newWhitelistRouter(t, env, off, nil), "203.0.113.9:1", nil); w.Code != http.StatusNoContent {
			t.Fatalf("env=%q disabled status=%d want 204", env, w.Code)
		}
	}
}

func TestAccessWhitelist_CIDRMatching(t *testing.T) {
	cfg := AccessWhitelistConfig{Enabled: true, CIDRs: []string{"10.0.0.0/8", "192.0.2.7", "2001:db8::/32", "2001:db9::1"}}
	r := newWhitelistRouter(t, def.EnvProduction, cfg, nil)
	allowed := []string{"10.1.2.3:1", "10.255.255.255:1", "192.0.2.7:1", "[2001:db8::5]:1", "[2001:db9::1]:1"}
	denied := []string{"11.0.0.1:1", "192.0.2.8:1", "[2001:dba::1]:1", "[2001:db9::2]:1"}
	for _, addr := range allowed {
		if w := doWhitelistReq(r, addr, nil); w.Code != http.StatusNoContent {
			t.Errorf("%s status=%d want 204", addr, w.Code)
		}
	}
	for _, addr := range denied {
		if w := doWhitelistReq(r, addr, nil); w.Code == http.StatusNoContent {
			t.Errorf("%s was allowed", addr)
		}
	}
}

// newWL builds the middleware, failing the test on a constructor error.
func newWL(t *testing.T, env string, cfg AccessWhitelistConfig) *AccessWhitelist {
	t.Helper()
	m, err := NewAccessWhitelist(env, cfg)
	if err != nil {
		t.Fatalf("NewAccessWhitelist: %v", err)
	}
	return m
}

func TestNewAccessWhitelist_RejectsBadConfig(t *testing.T) {
	cases := map[string]AccessWhitelistConfig{
		"not an ip":          {Enabled: true, CIDRs: []string{"nope"}},
		"bad mask":           {Enabled: true, CIDRs: []string{"10.0.0.0/33"}},
		"bad mask v6":        {Enabled: true, CIDRs: []string{"2001:db8::/129"}},
		"empty entry":        {Enabled: true, CIDRs: []string{"10.0.0.1", "  "}},
		"bad entry disabled": {Enabled: false, CIDRs: []string{"10.0.0.0/99"}},
		"enabled but empty":  {Enabled: true},
		"required disabled":  {Enabled: false, Required: true, CIDRs: []string{"10.0.0.1"}},
	}
	for name, cfg := range cases {
		m, err := NewAccessWhitelist(def.EnvProduction, cfg)
		if err == nil || m != nil {
			t.Errorf("%s: want error, got m=%v err=%v", name, m, err)
			continue
		}
		if !errors.Is(err, ErrAccessWhitelistConfig) {
			t.Errorf("%s: err=%v is not ErrAccessWhitelistConfig", name, err)
		}
	}
}

func TestNewAccessWhitelist_AcceptsValidConfig(t *testing.T) {
	cfg := AccessWhitelistConfig{Enabled: true, Required: true, CIDRs: []string{" 10.0.0.1 ", "10.1.2.3/8", "::1"}}
	m, err := NewAccessWhitelist(def.EnvProduction, cfg)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if !m.Enabled() {
		t.Fatal("Enabled() = false")
	}
	if !m.allows("10.9.9.9") || !m.allows("::1") || !m.allows("::ffff:10.0.0.1") {
		t.Fatal("expected masked /8, ::1 and v4-mapped match")
	}
	var nilWL *AccessWhitelist
	if nilWL.Enabled() {
		t.Fatal("nil receiver must report disabled")
	}
	off, err := NewAccessWhitelist("dev", AccessWhitelistConfig{})
	if err != nil || off.Enabled() {
		t.Fatalf("disabled config: enabled=%v err=%v", off.Enabled(), err)
	}
	if off.allows("not-an-ip") {
		t.Fatal("garbage IP must not match")
	}
}
