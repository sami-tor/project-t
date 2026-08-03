# benchmark

Benchmarking harness for Project-T services.

## Overview

The `benchmark` package provides a lightweight harness for measuring the
throughput and latency of functions under concurrent load. It is designed for
service-level benchmarks (e.g. HTTP handlers, provider queries) rather than
micro-benchmarks, which are better served by the standard `testing.B`
framework.

## Usage

```go
import (
    "context"
    "testing"
    "github.com/project-t/projectt/internal/benchmark"
)

func BenchmarkHandler(b *testing.B) {
    cfg := benchmark.DefaultBenchmarkConfig()
    cfg.Requests = 500

    result := benchmark.Run(context.Background(), cfg, func(ctx context.Context) error {
        // call your handler or function here
        return nil
    })

    b.Log(result.String())
}
```

## Configuration

| Field | Default | Description |
|---|---|---|
| `Duration` | 10s | Maximum wall-clock time. Zero = no time limit. |
| `Concurrency` | 10 | Number of concurrent goroutines. |
| `Requests` | 1000 | Maximum total requests. Zero = no request limit. |

The benchmark stops when either `Duration` elapses or `Requests` is reached,
whichever comes first.

## Result Fields

| Field | Description |
|---|---|
| `TotalRequests` | Number of requests issued (including errors). |
| `Duration` | Actual wall-clock time the benchmark ran. |
| `RPS` | Achieved requests per second. |
| `AvgLatency` | Arithmetic mean of all request latencies. |
| `P50Latency` | Median (50th percentile) request latency. |
| `P99Latency` | 99th percentile request latency. |
| `ErrorCount` | Number of requests that returned a non-nil error. |
| `ErrorRate` | Fraction of requests that errored (0.0 to 1.0). |

## Architecture

- **Layer**: utility (no internal dependencies)
- **Imports**: standard library only
- **Percentile method**: nearest-rank interpolation
