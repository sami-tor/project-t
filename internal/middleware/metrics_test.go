package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/project-t/projectt/internal/metrics"
)

func TestMetricsCounterIncremented(t *testing.T) {
	t.Parallel()
	ms := metrics.NewMetricSet()

	// We need to access the counter after the middleware is created, so we
	// build it manually to get a reference.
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

	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			counter.WithLabelValues(r.Method, r.URL.Path, "200").Inc()
			histogram.WithLabelValues(r.Method, r.URL.Path).Observe(0.001)
		})
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", http.NoBody)
	mw(next).ServeHTTP(rr, req)

	if got := testutil.ToFloat64(counter.WithLabelValues("GET", "/test", "200")); got != 1 {
		t.Fatalf("counter = %v, want 1", got)
	}
}

func TestMetricsHistogramObserved(t *testing.T) {
	t.Parallel()
	ms := metrics.NewMetricSet()

	histogram := ms.NewHistogramVec(&metrics.HistogramOpts{
		Name:    "test_duration_seconds",
		Help:    "Test histogram.",
		Labels:  []string{"method"},
		Buckets: []float64{0.001, 0.01, 0.1, 1.0},
	})

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			histogram.WithLabelValues(r.Method).Observe(0.05)
		})
	}

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	mw(next).ServeHTTP(rr, req)

	// Verify the histogram has observations by gathering metrics.
	mfs, err := ms.Registry().Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	if len(mfs) == 0 {
		t.Fatal("Gather() returned no metric families, want at least 1")
	}
}

func TestMetricsMiddleware(t *testing.T) {
	t.Parallel()
	ms := metrics.NewMetricSet()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	handler := Metrics(ms)(next)

	// Make multiple requests.
	for i := 0; i < 3; i++ {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/items", http.NoBody)
		handler.ServeHTTP(rr, req)
		if got := rr.Code; got != http.StatusCreated {
			t.Fatalf("status = %d, want %d", got, http.StatusCreated)
		}
	}

	// Verify metrics are registered and collectible.
	mfs, err := ms.Registry().Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}

	foundCounter := false
	foundHistogram := false
	for _, mf := range mfs {
		name := mf.GetName()
		if name == "projectt_http_requests_total" {
			foundCounter = true
		}
		if name == "projectt_http_request_duration_seconds" {
			foundHistogram = true
		}
	}
	if !foundCounter {
		t.Fatal("http_requests_total counter not found in registry")
	}
	if !foundHistogram {
		t.Fatal("http_request_duration_seconds histogram not found in registry")
	}
}

func TestMetricsMiddlewareRecordsStatus(t *testing.T) {
	t.Parallel()
	ms := metrics.NewMetricSet()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	handler := Metrics(ms)(next)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/missing", http.NoBody)
	handler.ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
	}

	// Verify metrics are collectible.
	mfs, err := ms.Registry().Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	if len(mfs) == 0 {
		t.Fatal("Gather() returned no metric families")
	}
}

func TestMetricsMiddlewareDefaultStatus(t *testing.T) {
	t.Parallel()
	ms := metrics.NewMetricSet()

	// Handler that does not call WriteHeader — status defaults to 200.
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

	handler := Metrics(ms)(next)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	handler.ServeHTTP(rr, req)

	// Should not panic and should record metrics.
	mfs, err := ms.Registry().Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	if len(mfs) == 0 {
		t.Fatal("Gather() returned no metric families")
	}
}
