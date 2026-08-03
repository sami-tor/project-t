# internal/metrics

Prometheus metrics registry wrapper for Project-T services.

## Purpose

Provides a `MetricSet` that wraps a private Prometheus registry so each service
gets an isolated set of collectors. This avoids duplicate-registration panics
and keeps tests hermetic.

- `NewMetricSet` creates a `MetricSet` with a fresh non-global registry.
- `NewCounterVec` creates and registers a `*prometheus.CounterVec`.
- `NewHistogramVec` creates and registers a `*prometheus.HistogramVec`.
- `Handler` returns an `http.Handler` exposing metrics in the Prometheus text
  exposition format (suitable for mounting at `/metrics`).
- `Registry` returns the underlying `*prometheus.Registry` for advanced use.

## Architecture

Layer 2 package — depends on the Prometheus client library and the internal
`constants` package. No higher-layer dependencies.

## Usage

```go
import (
    "net/http"

    "github.com/project-t/projectt/internal/metrics"
)

ms := metrics.NewMetricSet()
counter := ms.NewCounterVec(metrics.CounterOpts{
    Name:   "requests_total",
    Help:   "Total number of requests.",
    Labels: []string{"method", "status"},
})
histogram := ms.NewHistogramVec(metrics.HistogramOpts{
    Name:   "request_duration_seconds",
    Help:   "Request duration in seconds.",
    Labels: []string{"method"},
})

mux := http.NewServeMux()
mux.Handle("/metrics", ms.Handler())
```
