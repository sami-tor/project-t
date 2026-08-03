// Package benchmark provides a lightweight benchmarking harness for
// measuring the throughput and latency of functions under concurrent load.
// It is designed for service-level benchmarks (e.g. HTTP handlers, provider
// queries) rather than micro-benchmarks, which are better served by the
// standard testing.B framework.
//
// The harness runs a configurable number of requests across a configurable
// number of goroutines, collects per-request latencies, and computes
// aggregate statistics including RPS, average latency, and P50/P99
// percentiles.
//
// Architecture: this is a utility package with no internal dependencies. It
// uses only the standard library.
package benchmark
