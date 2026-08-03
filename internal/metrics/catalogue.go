package metrics

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/project-t/projectt/internal/constants"
)

// Catalogue holds the standard metric instances defined per
// docs/15-observability.md §15.2.2. It is created via NewCatalogue and
// registered with a MetricSet so that all services expose the same base
// metrics with consistent names and labels.
type Catalogue struct {
	// HTTPRequestsTotal counts total HTTP requests (gateway RPS).
	HTTPRequestsTotal *prometheus.CounterVec
	// HTTPRequestDurationSeconds records HTTP request latency.
	HTTPRequestDurationSeconds *prometheus.HistogramVec
	// EnrichRequestsTotal counts enrichment requests.
	EnrichRequestsTotal *prometheus.CounterVec
	// EnrichDurationSeconds records end-to-end enrichment latency.
	EnrichDurationSeconds *prometheus.HistogramVec
	// ProviderQueryDurationSeconds records per-provider query latency.
	ProviderQueryDurationSeconds *prometheus.HistogramVec
	// ProviderErrorsTotal counts per-provider errors.
	ProviderErrorsTotal *prometheus.CounterVec
	// ProviderCircuitOpen is a gauge for circuit breaker state.
	ProviderCircuitOpen *prometheus.GaugeVec
	// ProviderRateLimitedTotal counts rate-limit hits.
	ProviderRateLimitedTotal *prometheus.CounterVec
	// DBOpenConnections tracks DB connection pool usage.
	DBOpenConnections *prometheus.GaugeVec
	// DBQueryDurationSeconds records DB query latency.
	DBQueryDurationSeconds *prometheus.HistogramVec
	// CacheHitTotal counts cache hits.
	CacheHitTotal *prometheus.CounterVec
	// CacheMissTotal counts cache misses.
	CacheMissTotal *prometheus.CounterVec
}

// GaugeOpts holds the options for creating a gauge vector.
type GaugeOpts struct {
	Namespace string
	Subsystem string
	Name      string
	Help      string
	Labels    []string
}

// NewGaugeVec creates a *prometheus.GaugeVec from the given options, registers
// it with the MetricSet registry, and returns it. It panics on duplicate
// registration, which indicates a programming error.
func (m *MetricSet) NewGaugeVec(opts *GaugeOpts) *prometheus.GaugeVec {
	if opts.Namespace == "" {
		opts.Namespace = constants.MetricNamespace
	}
	gv := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: opts.Namespace,
			Subsystem: opts.Subsystem,
			Name:      opts.Name,
			Help:      opts.Help,
		},
		opts.Labels,
	)
	m.registry.MustRegister(gv)
	return gv
}

// NewCatalogue creates and registers the standard metric catalogue with the
// given MetricSet. All metrics use the project-t namespace and include
// "service" and "tenant_id" labels where meaningful.
func NewCatalogue(ms *MetricSet, serviceSlug string) *Catalogue {
	serviceLabel := []string{"service", "tenant_id"}

	return &Catalogue{
		HTTPRequestsTotal: ms.NewCounterVec(&CounterOpts{
			Name:   "http_requests_total",
			Help:   "Total number of HTTP requests.",
			Labels: append([]string{"method", "path", "status"}, serviceLabel...),
		}),
		HTTPRequestDurationSeconds: ms.NewHistogramVec(&HistogramOpts{
			Name:   "http_request_duration_seconds",
			Help:   "Duration of HTTP requests in seconds.",
			Labels: append([]string{"method", "path"}, serviceLabel...),
		}),
		EnrichRequestsTotal: ms.NewCounterVec(&CounterOpts{
			Name:   "enrich_requests_total",
			Help:   "Total number of enrichment requests.",
			Labels: serviceLabel,
		}),
		EnrichDurationSeconds: ms.NewHistogramVec(&HistogramOpts{
			Name:   "enrich_duration_seconds",
			Help:   "End-to-end enrichment latency in seconds.",
			Labels: serviceLabel,
		}),
		ProviderQueryDurationSeconds: ms.NewHistogramVec(&HistogramOpts{
			Name:   "provider_query_duration_seconds",
			Help:   "Per-provider query latency in seconds.",
			Labels: append([]string{"provider"}, serviceLabel...),
		}),
		ProviderErrorsTotal: ms.NewCounterVec(&CounterOpts{
			Name:   "provider_errors_total",
			Help:   "Total number of per-provider errors.",
			Labels: append([]string{"provider"}, serviceLabel...),
		}),
		ProviderCircuitOpen: ms.NewGaugeVec(&GaugeOpts{
			Name:   "provider_circuit_open",
			Help:   "Circuit breaker state (1=open, 0=closed).",
			Labels: append([]string{"provider"}, serviceLabel...),
		}),
		ProviderRateLimitedTotal: ms.NewCounterVec(&CounterOpts{
			Name:   "provider_rate_limited_total",
			Help:   "Total number of rate-limit hits.",
			Labels: append([]string{"provider"}, serviceLabel...),
		}),
		DBOpenConnections: ms.NewGaugeVec(&GaugeOpts{
			Name:   "db_open_connections",
			Help:   "Number of open DB connections.",
			Labels: serviceLabel,
		}),
		DBQueryDurationSeconds: ms.NewHistogramVec(&HistogramOpts{
			Name:   "db_query_duration_seconds",
			Help:   "DB query latency in seconds.",
			Labels: serviceLabel,
		}),
		CacheHitTotal: ms.NewCounterVec(&CounterOpts{
			Name:   "cache_hit_total",
			Help:   "Total number of cache hits.",
			Labels: append([]string{"layer"}, serviceLabel...),
		}),
		CacheMissTotal: ms.NewCounterVec(&CounterOpts{
			Name:   "cache_miss_total",
			Help:   "Total number of cache misses.",
			Labels: append([]string{"layer"}, serviceLabel...),
		}),
	}
}
