// Package metrics provides a thin wrapper around the Prometheus client
// library for Project-T services. It centralises metric registration through a
// MetricSet so that every service uses a consistent, isolated registry and
// avoids duplicate-registration panics.
//
// Architecture: this is a Layer 2 package that depends on the Prometheus
// client library and the internal constants package. It must not import any
// higher-layer package.
package metrics
