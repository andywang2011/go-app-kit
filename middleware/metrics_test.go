package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type recorderMetrics struct {
	method, path string
	status       int
	d            time.Duration
}

func (r *recorderMetrics) ObserveRequest(method, path string, status int, d time.Duration) {
	r.method, r.path, r.status, r.d = method, path, status, d
}

func TestMetricsObservesTemplateAndStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := &recorderMetrics{}
	e := gin.New()
	e.Use(Metrics(rec))
	e.GET("/a/:id", func(c *gin.Context) { c.Status(http.StatusTeapot) })

	e.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/a/7", nil))
	if rec.method != "GET" || rec.path != "/a/:id" || rec.status != http.StatusTeapot {
		t.Fatalf("got %+v", rec)
	}
	e.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/nope", nil))
	if rec.path != UnmatchedPathLabel || rec.status != http.StatusNotFound {
		t.Fatalf("got %+v", rec)
	}
}

func TestMetricsNilIsPassThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(Metrics(nil))
	e.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("status %d", w.Code)
	}
}
