// Package prom records go-app-kit HTTP request metrics (rate, errors,
// duration) into a Prometheus registry. It implements middleware.HTTPMetrics.
//
// Metrics are created per New call and registered on the registerer you pass,
// so there is no package-level state and tests can use their own registry.
package prom

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// HTTP records request count and latency.
type HTTP struct {
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
}

// New creates the collectors and registers them on reg (use
// prometheus.DefaultRegisterer for the process default). It returns an error
// when registration fails, for example on a duplicate registration.
func New(reg prometheus.Registerer) (*HTTP, error) {
	h := &HTTP{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests processed.",
		}, []string{"method", "path", "status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
	}
	for _, c := range []prometheus.Collector{h.requests, h.duration} {
		if err := reg.Register(c); err != nil {
			return nil, err
		}
	}
	return h, nil
}

// ObserveRequest implements middleware.HTTPMetrics.
func (h *HTTP) ObserveRequest(method, path string, status int, d time.Duration) {
	h.requests.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
	h.duration.WithLabelValues(method, path).Observe(d.Seconds())
}

// MustNew is New for process start-up code: it panics when registration fails.
func MustNew(reg prometheus.Registerer) *HTTP {
	h, err := New(reg)
	if err != nil {
		panic(err)
	}
	return h
}
