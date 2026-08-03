package benchmark

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDefaultBenchmarkConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultBenchmarkConfig()
	if cfg.Duration != 10*time.Second {
		t.Errorf("Duration = %s, want 10s", cfg.Duration)
	}
	if cfg.Concurrency != 10 {
		t.Errorf("Concurrency = %d, want 10", cfg.Concurrency)
	}
	if cfg.Requests != 1000 {
		t.Errorf("Requests = %d, want 1000", cfg.Requests)
	}
}

func TestRun_Success(t *testing.T) {
	t.Parallel()
	cfg := BenchmarkConfig{
		Duration:    1 * time.Second,
		Concurrency: 4,
		Requests:    100,
	}
	var callCount atomic.Int64
	fn := func(_ context.Context) error {
		callCount.Add(1)
		// Small sleep to ensure latencies are measurable (non-zero).
		time.Sleep(100 * time.Microsecond)
		return nil
	}

	result := Run(context.Background(), cfg, fn)

	if result.TotalRequests == 0 {
		t.Fatal("TotalRequests = 0, expected > 0")
	}
	if int(callCount.Load()) != result.TotalRequests {
		t.Errorf("call count = %d, TotalRequests = %d", callCount.Load(), result.TotalRequests)
	}
	if result.ErrorCount != 0 {
		t.Errorf("ErrorCount = %d, want 0", result.ErrorCount)
	}
	if result.ErrorRate != 0 {
		t.Errorf("ErrorRate = %f, want 0", result.ErrorRate)
	}
	if result.RPS <= 0 {
		t.Error("RPS should be positive")
	}
	if result.AvgLatency <= 0 {
		t.Error("AvgLatency should be positive")
	}
	if result.P50Latency <= 0 {
		t.Error("P50Latency should be positive")
	}
	if result.P99Latency <= 0 {
		t.Error("P99Latency should be positive")
	}
}

func TestRun_Errors(t *testing.T) {
	t.Parallel()
	cfg := BenchmarkConfig{
		Duration:    1 * time.Second,
		Concurrency: 2,
		Requests:    50,
	}
	errSentinel := errors.New("benchmark error")
	fn := func(_ context.Context) error {
		return errSentinel
	}

	result := Run(context.Background(), cfg, fn)

	if result.TotalRequests == 0 {
		t.Fatal("TotalRequests = 0, expected > 0")
	}
	if result.ErrorCount != result.TotalRequests {
		t.Errorf("ErrorCount = %d, want %d", result.ErrorCount, result.TotalRequests)
	}
	if result.ErrorRate != 1.0 {
		t.Errorf("ErrorRate = %f, want 1.0", result.ErrorRate)
	}
}

func TestRun_MixedResults(t *testing.T) {
	t.Parallel()
	cfg := BenchmarkConfig{
		Duration:    1 * time.Second,
		Concurrency: 2,
		Requests:    100,
	}
	var counter atomic.Int64
	fn := func(_ context.Context) error {
		n := counter.Add(1)
		if n%2 == 0 {
			return errors.New("even error")
		}
		return nil
	}

	result := Run(context.Background(), cfg, fn)

	if result.TotalRequests == 0 {
		t.Fatal("TotalRequests = 0, expected > 0")
	}
	// Roughly half should error, but exact count depends on scheduling.
	if result.ErrorCount == 0 {
		t.Error("ErrorCount = 0, expected some errors")
	}
	if result.ErrorCount == result.TotalRequests {
		t.Error("all requests errored, expected some successes")
	}
	if result.ErrorRate <= 0 || result.ErrorRate >= 1.0 {
		t.Errorf("ErrorRate = %f, expected between 0 and 1", result.ErrorRate)
	}
}

func TestRun_ContextCancellation(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cfg := BenchmarkConfig{
		Duration:    10 * time.Second,
		Concurrency: 4,
		Requests:    0, // no request limit, only duration
	}
	fn := func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
			return nil
		}
	}

	// Cancel after a short delay.
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	result := Run(ctx, cfg, fn)

	if result.TotalRequests == 0 {
		t.Fatal("TotalRequests = 0, expected > 0 before cancellation")
	}
	// The run should have stopped well before the 10s duration.
	if result.Duration >= 5*time.Second {
		t.Errorf("Duration = %s, expected cancellation to stop the run earlier", result.Duration)
	}
}

func TestRun_ZeroConfig(t *testing.T) {
	t.Parallel()
	cfg := BenchmarkConfig{
		Duration:    0,
		Concurrency: 0,
		Requests:    0,
	}
	fn := func(_ context.Context) error { return nil }

	result := Run(context.Background(), cfg, fn)

	if result.TotalRequests != 0 {
		t.Errorf("TotalRequests = %d, want 0", result.TotalRequests)
	}
	if result.Duration != 0 {
		t.Errorf("Duration = %s, want 0", result.Duration)
	}
}

func TestRun_RequestsOnly(t *testing.T) {
	t.Parallel()
	cfg := BenchmarkConfig{
		Duration:    0, // no time limit
		Concurrency: 4,
		Requests:    20,
	}
	fn := func(_ context.Context) error {
		return nil
	}

	result := Run(context.Background(), cfg, fn)

	if result.TotalRequests != 20 {
		t.Errorf("TotalRequests = %d, want 20", result.TotalRequests)
	}
}

func TestRun_ConcurrencyClampedToOne(t *testing.T) {
	t.Parallel()
	cfg := BenchmarkConfig{
		Duration:    1 * time.Second,
		Concurrency: 0, // should be clamped to 1
		Requests:    10,
	}
	fn := func(_ context.Context) error { return nil }

	result := Run(context.Background(), cfg, fn)

	if result.TotalRequests == 0 {
		t.Fatal("TotalRequests = 0, expected > 0 with clamped concurrency")
	}
}

func TestResult_String(t *testing.T) {
	t.Parallel()
	r := Result{
		TotalRequests: 1000,
		Duration:      10 * time.Second,
		RPS:           100.0,
		AvgLatency:    5 * time.Millisecond,
		P50Latency:    4 * time.Millisecond,
		P99Latency:    20 * time.Millisecond,
		ErrorCount:    5,
		ErrorRate:     0.005,
	}
	s := r.String()
	if s == "" {
		t.Fatal("String() returned empty")
	}
	// Verify key fields appear in the output.
	tests := []struct {
		name    string
		wantSub string
	}{
		{name: "total requests", wantSub: "Total Requests: 1000"},
		{name: "duration", wantSub: "Duration:       10s"},
		{name: "rps", wantSub: "RPS:            100.00"},
		{name: "avg latency", wantSub: "Avg Latency:    5ms"},
		{name: "p50 latency", wantSub: "P50 Latency:    4ms"},
		{name: "p99 latency", wantSub: "P99 Latency:    20ms"},
		{name: "errors", wantSub: "Errors:         5 (0.50%)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if !strings.Contains(s, tt.wantSub) {
				t.Errorf("String() output missing %q\ngot:\n%s", tt.wantSub, s)
			}
		})
	}
}

func TestComputeStats_Empty(t *testing.T) {
	t.Parallel()
	avg, p50, p99 := computeStats(nil)
	if avg != 0 || p50 != 0 || p99 != 0 {
		t.Errorf("computeStats(nil) = avg=%s p50=%s p99=%s, want all zero", avg, p50, p99)
	}
}

func TestComputeStats_SingleElement(t *testing.T) {
	t.Parallel()
	latencies := []time.Duration{5 * time.Millisecond}
	avg, p50, p99 := computeStats(latencies)
	want := 5 * time.Millisecond
	if avg != want {
		t.Errorf("avg = %s, want %s", avg, want)
	}
	if p50 != want {
		t.Errorf("p50 = %s, want %s", p50, want)
	}
	if p99 != want {
		t.Errorf("p99 = %s, want %s", p99, want)
	}
}

func TestComputeStats_MultipleElements(t *testing.T) {
	t.Parallel()
	// 10 elements: 1ms to 10ms
	latencies := make([]time.Duration, 10)
	for i := range latencies {
		latencies[i] = time.Duration(i+1) * time.Millisecond
	}
	avg, p50, p99 := computeStats(latencies)

	// Average of 1..10 = 5.5ms
	if avg != 5*time.Millisecond+500*time.Microsecond {
		t.Errorf("avg = %s, want 5.5ms", avg)
	}
	// P50 (nearest-rank, ceil(50/100*10)-1 = 4) = 5ms
	if p50 != 5*time.Millisecond {
		t.Errorf("p50 = %s, want 5ms", p50)
	}
	// P99 (nearest-rank, ceil(99/100*10)-1 = 9) = 10ms
	if p99 != 10*time.Millisecond {
		t.Errorf("p99 = %s, want 10ms", p99)
	}
}

func TestPercentile_Boundaries(t *testing.T) {
	t.Parallel()
	sorted := []time.Duration{1, 2, 3, 4, 5}
	if p := percentile(sorted, 0); p != 1 {
		t.Errorf("percentile(0) = %d, want 1", p)
	}
	if p := percentile(sorted, 100); p != 5 {
		t.Errorf("percentile(100) = %d, want 5", p)
	}
	if p := percentile(nil, 50); p != 0 {
		t.Errorf("percentile(nil, 50) = %d, want 0", p)
	}
}
