package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/project-t/projectt/internal/metrics"
)

// Metrics returns a Middleware that records Prometheus metrics for each
// request: an http_requests_total counter (labelled by method, path, and
// status) and an http_request_duration_seconds histogram (labelled by method
// and path). The metrics are created from and registered with the provided
// MetricSet.
func Metrics(ms *metrics.MetricSet) Middleware {
	counter := ms.NewCounterVec(&metrics.CounterOpts{
		Name:   "http_requests_total",
		Help:   "Total number of HTTP requests.",
		Labels: []string{"method", "path", "status"},
	})
	histogram := ms.NewHistogramVec(&metrics.HistogramOpts{
		Name:   "http_request_duration_seconds",
		Help:   "Duration of HTTP requests in seconds.",
		Labels: []string{"method", "path"},
	})

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			duration := time.Since(start).Seconds()

			counter.WithLabelValues(r.Method, r.URL.Path, strconv.Itoa(rec.status)).Inc()
			histogram.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		})
	}
}
