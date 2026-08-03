package workerpool

import (
	"context"
	"io"
	"log/slog"
	"testing"
)

// BenchmarkSubmit measures the cost of submitting a no-op job to a running
// pool, including the wait for graceful shutdown so all submitted jobs
// complete.
func BenchmarkSubmit(b *testing.B) {
	p := New(Config{Workers: 10, QueueSize: 1000}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	p.Start(context.Background())
	fn := func(context.Context) error { return nil }

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = p.Submit(fn)
	}
	b.StopTimer()
	_ = p.Shutdown(context.Background())
}
