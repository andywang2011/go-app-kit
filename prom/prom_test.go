package prom_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andywang2011/go-app-kit/middleware"
	"github.com/andywang2011/go-app-kit/prom"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

func pathLabels(t *testing.T, reg *prometheus.Registry, name string) map[string]bool {
	t.Helper()
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, mf := range mfs {
		if mf.GetName() != name {
			continue
		}
		for _, m := range mf.GetMetric() {
			for _, l := range m.GetLabel() {
				if l.GetName() == "path" {
					out[l.GetValue()] = true
				}
			}
		}
	}
	return out
}

func engine(t *testing.T) (*gin.Engine, *prometheus.Registry) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	reg := prometheus.NewRegistry()
	m, err := prom.New(reg)
	if err != nil {
		t.Fatal(err)
	}
	e := gin.New()
	e.Use(middleware.Metrics(m))
	e.GET("/users/:id", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	return e, reg
}

func TestUnmatchedPathUsesFixedLabel(t *testing.T) {
	e, reg := engine(t)
	for _, p := range []string{"/zap-uniq-1", "/zap-uniq-2"} {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", p, w.Code)
		}
	}
	for _, metric := range []string{"http_requests_total", "http_request_duration_seconds"} {
		labels := pathLabels(t, reg, metric)
		if labels["/zap-uniq-1"] || labels["/zap-uniq-2"] {
			t.Errorf("%s: raw URL leaked into the path label: %v", metric, labels)
		}
		if !labels[middleware.UnmatchedPathLabel] {
			t.Errorf("%s: expected %q label, got %v", metric, middleware.UnmatchedPathLabel, labels)
		}
	}
}

func TestRegisteredRouteKeepsTemplate(t *testing.T) {
	e, reg := engine(t)
	for _, p := range []string{"/users/1", "/users/2"} {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusNoContent {
			t.Fatalf("%s: status %d", p, w.Code)
		}
	}
	labels := pathLabels(t, reg, "http_requests_total")
	if !labels["/users/:id"] || labels["/users/1"] || labels["/users/2"] {
		t.Fatalf("unexpected path labels: %v", labels)
	}
}

func TestDuplicateRegistrationReturnsError(t *testing.T) {
	reg := prometheus.NewRegistry()
	if _, err := prom.New(reg); err != nil {
		t.Fatal(err)
	}
	if _, err := prom.New(reg); err == nil {
		t.Fatal("second New on the same registry must fail")
	}
}
