package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestNewMetricSet(t *testing.T) {
	t.Parallel()
	ms := NewMetricSet()
	if ms == nil {
		t.Fatal("NewMetricSet() = nil, want non-nil")
	}
	if ms.Registry() == nil {
		t.Fatal("Registry() = nil, want non-nil")
	}
}

func TestNewCounterVec(t *testing.T) {
	t.Parallel()
	ms := NewMetricSet()
	cv := ms.NewCounterVec(&CounterOpts{
		Name:   "test_counter_total",
		Help:   "A test counter.",
		Labels: []string{"method"},
	})
	if cv == nil {
		t.Fatal("NewCounterVec() = nil, want non-nil")
	}
	cv.WithLabelValues("GET").Inc()
	cv.WithLabelValues("GET").Inc()
	cv.WithLabelValues("POST").Inc()

	if got := testutil.ToFloat64(cv.WithLabelValues("GET")); got != 2 {
		t.Fatalf("counter GET = %v, want 2", got)
	}
	if got := testutil.ToFloat64(cv.WithLabelValues("POST")); got != 1 {
		t.Fatalf("counter POST = %v, want 1", got)
	}
}

func TestNewCounterVecDefaultNamespace(t *testing.T) {
	t.Parallel()
	ms := NewMetricSet()
	cv := ms.NewCounterVec(&CounterOpts{
		Name:   "ns_test_counter_total",
		Help:   "A test counter with default namespace.",
		Labels: []string{},
	})
	if cv == nil {
		t.Fatal("NewCounterVec() = nil, want non-nil")
	}
	cv.WithLabelValues().Inc()
	if got := testutil.ToFloat64(cv.WithLabelValues()); got != 1 {
		t.Fatalf("counter = %v, want 1", got)
	}
}

func TestNewHistogramVec(t *testing.T) {
	t.Parallel()
	ms := NewMetricSet()
	hv := ms.NewHistogramVec(&HistogramOpts{
		Name:    "test_histogram_seconds",
		Help:    "A test histogram.",
		Labels:  []string{"method"},
		Buckets: []float64{0.1, 0.5, 1.0},
	})
	if hv == nil {
		t.Fatal("NewHistogramVec() = nil, want non-nil")
	}
	hv.WithLabelValues("GET").Observe(0.05)
	hv.WithLabelValues("GET").Observe(0.3)

	// Verify the histogram is registered and collectible.
	mfs, err := ms.Registry().Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	if len(mfs) == 0 {
		t.Fatal("Gather() returned no metrics, want at least 1")
	}
}

func TestNewHistogramVecDefaultBuckets(t *testing.T) {
	t.Parallel()
	ms := NewMetricSet()
	hv := ms.NewHistogramVec(&HistogramOpts{
		Name:   "default_buckets_seconds",
		Help:   "A test histogram with default buckets.",
		Labels: []string{},
	})
	if hv == nil {
		t.Fatal("NewHistogramVec() = nil, want non-nil")
	}
	hv.WithLabelValues().Observe(0.2)
}

func TestHandler(t *testing.T) {
	t.Parallel()
	ms := NewMetricSet()
	ms.NewCounterVec(&CounterOpts{
		Name:   "handler_test_total",
		Help:   "A test counter for handler.",
		Labels: []string{},
	}).WithLabelValues().Inc()

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody)
	ms.Handler().ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if rr.Body.Len() == 0 {
		t.Fatal("body is empty, want non-empty metrics output")
	}
}

func TestMetricSetIsolated(t *testing.T) {
	t.Parallel()
	ms1 := NewMetricSet()
	ms2 := NewMetricSet()

	ms1.NewCounterVec(&CounterOpts{
		Name:   "isolated_test_total",
		Help:   "A test counter in ms1.",
		Labels: []string{},
	})

	// Registering the same name in ms2 should not panic because registries are
	// isolated.
	ms2.NewCounterVec(&CounterOpts{
		Name:   "isolated_test_total",
		Help:   "A test counter in ms2.",
		Labels: []string{},
	})
}
