package benchmark

import (
	"context"
	"testing"
	"time"
)

// BenchmarkRun_Noop benchmarks the benchmark harness itself using a no-op
// function. This measures the overhead of the harness (goroutine spawning,
// latency recording, atomic counters) without any work in fn.
func BenchmarkRun_Noop(b *testing.B) {
	cfg := BenchmarkConfig{
		Duration:    0,
		Concurrency: 1,
		Requests:    b.N,
	}
	fn := func(_ context.Context) error { return nil }

	b.ResetTimer()
	for range b.N {
		Run(context.Background(), cfg, fn)
	}
}

// BenchmarkRun_NoopConcurrent benchmarks the harness with multiple concurrent
// workers and a no-op function.
func BenchmarkRun_NoopConcurrent(b *testing.B) {
	cfg := BenchmarkConfig{
		Duration:    0,
		Concurrency: 4,
		Requests:    b.N,
	}
	fn := func(_ context.Context) error { return nil }

	b.ResetTimer()
	for range b.N {
		Run(context.Background(), cfg, fn)
	}
}

// BenchmarkRun_WithLatency benchmarks the harness with a function that
// simulates a small amount of work (100 microseconds).
func BenchmarkRun_WithLatency(b *testing.B) {
	cfg := BenchmarkConfig{
		Duration:    0,
		Concurrency: 1,
		Requests:    b.N,
	}
	fn := func(_ context.Context) error {
		time.Sleep(100 * time.Microsecond)
		return nil
	}

	b.ResetTimer()
	for range b.N {
		Run(context.Background(), cfg, fn)
	}
}

// BenchmarkComputeStats benchmarks the statistics computation on a
// pre-allocated slice of latencies.
func BenchmarkComputeStats(b *testing.B) {
	latencies := make([]time.Duration, 1000)
	for i := range latencies {
		latencies[i] = time.Duration(i) * time.Microsecond
	}

	b.ResetTimer()
	for range b.N {
		computeStats(latencies)
	}
}
