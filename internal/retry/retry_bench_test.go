package retry

import (
	"context"
	"errors"
	"testing"
)

// BenchmarkDoImmediateSuccess measures the overhead of Do when fn succeeds on
// the first attempt with zero-delay backoff.
func BenchmarkDoImmediateSuccess(b *testing.B) {
	cfg := NewConfig(3, &immediateBackoff{})
	fn := func(context.Context) error { return nil }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Do(context.Background(), cfg, fn); err != nil {
			b.Fatalf("Do() error = %v, want nil", err)
		}
	}
}

// BenchmarkDoImmediateSuccessNilStrategy measures Do with a nil strategy to
// isolate the core loop cost without backoff bookkeeping.
func BenchmarkDoImmediateSuccessNilStrategy(b *testing.B) {
	cfg := Config{MaxAttempts: 3, Strategy: nil}
	fn := func(context.Context) error { return nil }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Do(context.Background(), cfg, fn); err != nil {
			b.Fatalf("Do() error = %v, want nil", err)
		}
	}
}

// BenchmarkDoMaxAttempts measures Do when every attempt fails and the maximum
// is reached, using zero-delay backoff.
func BenchmarkDoMaxAttempts(b *testing.B) {
	cfg := NewConfig(3, &immediateBackoff{})
	wantErr := errors.New("fail")
	fn := func(context.Context) error { return wantErr }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Do(context.Background(), cfg, fn)
	}
}
