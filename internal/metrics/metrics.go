package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/project-t/projectt/internal/constants"
)

// MetricSet holds a self-contained Prometheus registry and provides convenience
// constructors for counters and histograms. All collectors created through the
// MetricSet are automatically registered with its private registry, which keeps
// services isolated from the global default registry and prevents
// duplicate-registration panics across tests.
type MetricSet struct {
	registry *prometheus.Registry
}

// NewMetricSet creates an empty MetricSet with a fresh non-global registry.
func NewMetricSet() *MetricSet {
	return &MetricSet{
		registry: prometheus.NewRegistry(),
	}
}

// Registry returns the underlying Prometheus registry. Callers can use it to
// expose metrics via promhttp.HandlerFor.
func (m *MetricSet) Registry() *prometheus.Registry {
	return m.registry
}

// Handler returns an http.Handler that exposes the registered metrics in the
// Prometheus text exposition format.
func (m *MetricSet) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

// CounterOpts holds the options for creating a counter vector.
type CounterOpts struct {
	Namespace string
	Subsystem string
	Name      string
	Help      string
	Labels    []string
}

// NewCounterVec creates a *prometheus.CounterVec from the given options,
// registers it with the MetricSet registry, and returns it. It panics if
// registration fails (e.g. duplicate collector), which indicates a programming
// error.
func (m *MetricSet) NewCounterVec(opts *CounterOpts) *prometheus.CounterVec {
	if opts.Namespace == "" {
		opts.Namespace = constants.MetricNamespace
	}
	cv := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: opts.Namespace,
			Subsystem: opts.Subsystem,
			Name:      opts.Name,
			Help:      opts.Help,
		},
		opts.Labels,
	)
	m.registry.MustRegister(cv)
	return cv
}

// HistogramOpts holds the options for creating a histogram vector.
type HistogramOpts struct {
	Namespace string
	Subsystem string
	Name      string
	Help      string
	Labels    []string
	Buckets   []float64
}

// NewHistogramVec creates a *prometheus.HistogramVec from the given options,
// registers it with the MetricSet registry, and returns it. It panics if
// registration fails (e.g. duplicate collector), which indicates a programming
// error.
func (m *MetricSet) NewHistogramVec(opts *HistogramOpts) *prometheus.HistogramVec {
	if opts.Namespace == "" {
		opts.Namespace = constants.MetricNamespace
	}
	if len(opts.Buckets) == 0 {
		opts.Buckets = prometheus.DefBuckets
	}
	hv := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: opts.Namespace,
			Subsystem: opts.Subsystem,
			Name:      opts.Name,
			Help:      opts.Help,
			Buckets:   opts.Buckets,
		},
		opts.Labels,
	)
	m.registry.MustRegister(hv)
	return hv
}
