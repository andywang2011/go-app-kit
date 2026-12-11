package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

// pathLabels returns every distinct "path" label of metric family name.
func pathLabels(t *testing.T, name string) map[string]bool {
	t.Helper()
	mfs, err := prometheus.DefaultGatherer.Gather()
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

func newPromEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(PrometheusRED())
	e.GET("/users/:id", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	return e
}

// S-066: unregistered paths must share one fixed label, never the raw URL.
func TestPrometheusRED_UnmatchedPathUsesFixedLabel(t *testing.T) {
	e := newPromEngine()
	for _, p := range []string{"/zap-uniq-1", "/zap-uniq-2"} {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", p, w.Code)
		}
	}
	for _, metric := range []string{"http_requests_total", "http_request_duration_seconds"} {
		labels := pathLabels(t, metric)
		for _, raw := range []string{"/zap-uniq-1", "/zap-uniq-2"} {
			if labels[raw] {
				t.Errorf("%s: raw URL %q leaked into the path label (labels=%v)", metric, raw, labels)
			}
		}
		if !labels["unmatched"] {
			t.Errorf("%s: expected path label \"unmatched\", got %v", metric, labels)
		}
	}
}

func TestPrometheusRED_RegisteredRouteKeepsTemplate(t *testing.T) {
	e := newPromEngine()
	for _, p := range []string{"/users/1", "/users/2"} {
		w := httptest.NewRecorder()
		e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusNoContent {
			t.Fatalf("%s: status %d", p, w.Code)
		}
	}
	labels := pathLabels(t, "http_requests_total")
	if !labels["/users/:id"] {
		t.Fatalf("route template missing: %v", labels)
	}
	if labels["/users/1"] || labels["/users/2"] {
		t.Fatalf("concrete ids leaked: %v", labels)
	}
}
