package benchmark

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// BenchmarkConfig controls the execution of a benchmark run. Duration and
// Requests are mutually limiting: the benchmark stops when either the
// duration elapses or the requested number of requests have been issued,
// whichever comes first. When Duration is zero, only the Requests count
// limits the run. When Requests is zero, only the Duration limits the run.
// When both are zero, the benchmark returns immediately with an empty Result.
type BenchmarkConfig struct {
	// Duration is the maximum wall-clock time for the benchmark. Zero means
	// no time limit (use Requests instead).
	Duration time.Duration
	// Concurrency is the number of goroutines that issue requests
	// concurrently. Must be at least 1.
	Concurrency int
	// Requests is the maximum total number of requests to issue. Zero means
	// no request limit (use Duration instead).
	Requests int
}

// DefaultBenchmarkConfig returns a BenchmarkConfig with production-relevant
// defaults: 10 second duration, 10 concurrent workers, and 1000 total
// requests.
func DefaultBenchmarkConfig() BenchmarkConfig {
	return BenchmarkConfig{
		Duration:    10 * time.Second,
		Concurrency: 10,
		Requests:    1000,
	}
}

// Result holds the aggregate statistics from a benchmark run. All latency
// fields are wall-clock durations measured from just before calling fn to
// when fn returns.
type Result struct {
	// TotalRequests is the number of requests that were issued (including
	// errors).
	TotalRequests int
	// Duration is the actual wall-clock time the benchmark ran.
	Duration time.Duration
	// RPS is the achieved requests per second.
	RPS float64
	// AvgLatency is the arithmetic mean of all request latencies.
	AvgLatency time.Duration
	// P50Latency is the median (50th percentile) request latency.
	P50Latency time.Duration
	// P99Latency is the 99th percentile request latency.
	P99Latency time.Duration
	// ErrorCount is the number of requests that returned a non-nil error.
	ErrorCount int
	// ErrorRate is the fraction of requests that errored (0.0 to 1.0).
	ErrorRate float64
}

// String returns a human-readable, multi-line summary of the benchmark
// result suitable for printing to a log or console.
func (r Result) String() string {
	return fmt.Sprintf(
		"Benchmark Result:\n"+
			"  Total Requests: %d\n"+
			"  Duration:       %s\n"+
			"  RPS:            %.2f\n"+
			"  Avg Latency:    %s\n"+
			"  P50 Latency:    %s\n"+
			"  P99 Latency:    %s\n"+
			"  Errors:         %d (%.2f%%)",
		r.TotalRequests,
		r.Duration,
		r.RPS,
		r.AvgLatency,
		r.P50Latency,
		r.P99Latency,
		r.ErrorCount,
		r.ErrorRate*100,
	)
}

// Run executes fn according to cfg and returns aggregate statistics. It
// spawns cfg.Concurrency goroutines, each of which repeatedly calls fn with a
// derived context until either the duration elapses, the total request count
// is reached, or the context is cancelled.
//
// The context passed to fn is derived from ctx and is cancelled when the
// benchmark stops. fn should respect context cancellation to allow clean
// shutdown.
//
// When cfg.Concurrency is less than 1, it is treated as 1. When both
// cfg.Duration and cfg.Requests are zero, Run returns immediately with a
// zero-valued Result.
func Run(ctx context.Context, cfg BenchmarkConfig, fn func(context.Context) error) Result {
	if cfg.Concurrency < 1 {
		cfg.Concurrency = 1
	}
	if cfg.Duration <= 0 && cfg.Requests <= 0 {
		return Result{}
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var deadline time.Duration
	if cfg.Duration > 0 {
		deadline = cfg.Duration
	} else {
		// Use a very long deadline when only Requests is set; the request
		// counter will stop the run.
		deadline = 24 * time.Hour
	}

	timer := time.NewTimer(deadline)
	defer timer.Stop()

	var remaining atomic.Int64
	if cfg.Requests > 0 {
		remaining.Store(int64(cfg.Requests))
	}

	var completed atomic.Int64
	var errors atomic.Int64

	var latenciesMu sync.Mutex
	latencies := make([]time.Duration, 0, max(cfg.Requests, 100)) //nolint:mnd // 100 is a growth hint

	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(cfg.Concurrency)
	for range cfg.Concurrency {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-runCtx.Done():
					return
				case <-timer.C:
					return
				default:
				}

				if cfg.Requests > 0 {
					if remaining.Add(-1) < 0 {
						return
					}
				}

				reqStart := time.Now()
				err := fn(runCtx)
				lat := time.Since(reqStart)

				completed.Add(1)
				if err != nil {
					errors.Add(1)
				}

				latenciesMu.Lock()
				latencies = append(latencies, lat)
				latenciesMu.Unlock()
			}
		}()
	}

	// Wait for all workers to finish.
	wg.Wait()

	elapsed := time.Since(start)
	total := int(completed.Load())
	errCount := int(errors.Load())

	result := Result{
		TotalRequests: total,
		Duration:      elapsed,
		ErrorCount:    errCount,
	}

	if elapsed > 0 {
		result.RPS = float64(total) / elapsed.Seconds()
	}
	if total > 0 {
		result.ErrorRate = float64(errCount) / float64(total)
	}

	result.AvgLatency, result.P50Latency, result.P99Latency = computeStats(latencies)

	return result
}

// computeStats returns the average, P50, and P99 latencies from the given
// slice. When the slice is empty, all three are zero.
func computeStats(latencies []time.Duration) (avg, p50, p99 time.Duration) {
	if len(latencies) == 0 {
		return 0, 0, 0
	}

	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	var total time.Duration
	for _, l := range sorted {
		total += l
	}
	avg = total / time.Duration(len(sorted))

	p50 = percentile(sorted, 50)
	p99 = percentile(sorted, 99)

	return avg, p50, p99
}

// percentile returns the p-th percentile from a sorted slice of durations.
// p must be in the range [0, 100]. Uses nearest-rank interpolation.
func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	// Nearest-rank method: index is ceil of p/100 times N, minus 1, clamped.
	idx := (p*len(sorted) + 99) / 100
	if idx > 0 {
		idx--
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
