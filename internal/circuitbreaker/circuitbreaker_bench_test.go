package circuitbreaker

import (
	"context"
	"testing"
	"time"

	ptime "github.com/project-t/projectt/internal/time"
)

// testEpoch is a fixed start time used by benchmarks to avoid pulling in real
// time during the measured loop.
var testEpoch = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

// BenchmarkExecuteClosedSuccess measures the cost of executing a no-op
// successful function while the circuit stays in the closed state. It uses a
// mock clock so no real time is spent in the hot path.
func BenchmarkExecuteClosedSuccess(b *testing.B) {
	clock := ptime.NewMockClock(testEpoch)
	cb := newWithClock("bench", Config{
		MaxRequests: 1 << 20,
		Interval:    0,
		Timeout:     60 * time.Second,
	}, clock)
	fn := func(context.Context) error { return nil }

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cb.Execute(context.Background(), fn)
	}
}
