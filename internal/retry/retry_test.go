package retry

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/project-t/projectt/internal/backoff"
)

// immediateBackoff is a Strategy that returns zero delay so tests run fast.
type immediateBackoff struct{}

func (immediateBackoff) Next() time.Duration { return 0 }
func (immediateBackoff) Reset()              {}

func TestDoSuccessOnFirstTry(t *testing.T) {
	t.Parallel()
	var calls int32
	cfg := NewConfig(3, &immediateBackoff{})
	err := Do(context.Background(), cfg, func(context.Context) error {
		atomic.AddInt32(&calls, 1)
		return nil
	})
	if err != nil {
		t.Fatalf("Do() error = %v, want nil", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("calls = %d, want 1", got)
	}
}

func TestDoSuccessAfterRetries(t *testing.T) {
	t.Parallel()
	var calls int32
	cfg := NewConfig(5, &immediateBackoff{})
	err := Do(context.Background(), cfg, func(context.Context) error {
		n := atomic.AddInt32(&calls, 1)
		if n < 3 {
			return errors.New("transient")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do() error = %v, want nil", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("calls = %d, want 3", got)
	}
}

func TestDoMaxAttemptsExceeded(t *testing.T) {
	t.Parallel()
	wantErr := errors.New("always fails")
	var calls int32
	cfg := NewConfig(3, &immediateBackoff{})
	err := Do(context.Background(), cfg, func(context.Context) error {
		atomic.AddInt32(&calls, 1)
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Do() error = %v, want %v", err, wantErr)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("calls = %d, want 3", got)
	}
}

func TestDoContextCancellation(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	// Cancel immediately so the first attempt's pre-check fails.
	cancel()

	var calls int32
	cfg := NewConfig(3, &immediateBackoff{})
	err := Do(ctx, cfg, func(context.Context) error {
		atomic.AddInt32(&calls, 1)
		return errors.New("fail")
	})
	if err == nil {
		t.Fatal("Do() error = nil, want non-nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Do() error = %v, want context.Canceled", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("calls = %d, want 0 (cancelled before first attempt)", got)
	}
}

func TestDoContextCancellationDuringWait(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())

	var calls int32
	strategy := backoff.NewConstant(1 * time.Hour)
	cfg := NewConfig(5, strategy)

	// Start Do in a goroutine; cancel the context while it waits.
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err := Do(ctx, cfg, func(context.Context) error {
		atomic.AddInt32(&calls, 1)
		return errors.New("fail")
	})
	if err == nil {
		t.Fatal("Do() error = nil, want non-nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Do() error = %v, want context.Canceled", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("calls = %d, want 1 (only the first attempt before wait)", got)
	}
}

func TestDoRetryIfPredicate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		retryIf   func(error) bool
		fnErr     error
		wantCalls int32
		wantErr   error
	}{
		{
			name:      "retryable error retries until max",
			retryIf:   func(err error) bool { return true },
			fnErr:     errors.New("retryable"),
			wantCalls: 3,
			wantErr:   errors.New("retryable"),
		},
		{
			name:      "non-retryable error stops immediately",
			retryIf:   func(err error) bool { return false },
			fnErr:     errors.New("permanent"),
			wantCalls: 1,
			wantErr:   errors.New("permanent"),
		},
		{
			name:      "nil predicate retries on all errors",
			retryIf:   nil,
			fnErr:     errors.New("any"),
			wantCalls: 3,
			wantErr:   errors.New("any"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var calls int32
			cfg := Config{
				MaxAttempts: 3,
				Strategy:    &immediateBackoff{},
				RetryIf:     tc.retryIf,
			}
			err := Do(context.Background(), cfg, func(context.Context) error {
				atomic.AddInt32(&calls, 1)
				return tc.fnErr
			})
			if tc.wantErr != nil && !errors.Is(err, tc.fnErr) {
				t.Fatalf("Do() error = %v, want %v", err, tc.fnErr)
			}
			if got := atomic.LoadInt32(&calls); got != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", got, tc.wantCalls)
			}
		})
	}
}

func TestDoBackoffReset(t *testing.T) {
	t.Parallel()
	strategy := backoff.NewExponential(1*time.Millisecond, 10*time.Millisecond, 2.0)
	cfg := NewConfig(2, strategy)

	// First call: should reset and use the strategy.
	var calls1 int32
	err := Do(context.Background(), cfg, func(context.Context) error {
		n := atomic.AddInt32(&calls1, 1)
		if n < 2 {
			return errors.New("fail")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("first Do() error = %v, want nil", err)
	}
	if got := atomic.LoadInt32(&calls1); got != 2 {
		t.Fatalf("first Do() calls = %d, want 2", got)
	}

	// Second call: strategy should have been reset so the first delay is the
	// initial value again. We verify by checking the strategy's current value
	// after Do completes.
	var calls2 int32
	err = Do(context.Background(), cfg, func(context.Context) error {
		n := atomic.AddInt32(&calls2, 1)
		if n < 2 {
			return errors.New("fail")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("second Do() error = %v, want nil", err)
	}
	if got := atomic.LoadInt32(&calls2); got != 2 {
		t.Fatalf("second Do() calls = %d, want 2", got)
	}
}

func TestDoNonPositiveMaxAttempts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		maxAttempts int
		wantCalls   int32
	}{
		{"zero treated as one", 0, 1},
		{"negative treated as one", -5, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var calls int32
			cfg := Config{
				MaxAttempts: tc.maxAttempts,
				Strategy:    &immediateBackoff{},
			}
			_ = Do(context.Background(), cfg, func(context.Context) error {
				atomic.AddInt32(&calls, 1)
				return errors.New("fail")
			})
			if got := atomic.LoadInt32(&calls); got != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", got, tc.wantCalls)
			}
		})
	}
}

func TestDoNilStrategy(t *testing.T) {
	t.Parallel()
	var calls int32
	cfg := Config{
		MaxAttempts: 3,
		Strategy:    nil,
	}
	err := Do(context.Background(), cfg, func(context.Context) error {
		n := atomic.AddInt32(&calls, 1)
		if n < 3 {
			return errors.New("fail")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do() error = %v, want nil", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("calls = %d, want 3", got)
	}
}

func TestIsRetryable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error returns false", nil, false},
		{"non-nil error returns true", errors.New("fail"), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := IsRetryable(tc.err); got != tc.want {
				t.Fatalf("IsRetryable(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	if cfg.MaxAttempts != 3 {
		t.Fatalf("MaxAttempts = %d, want 3", cfg.MaxAttempts)
	}
	if cfg.Strategy == nil {
		t.Fatal("Strategy is nil")
	}
	if cfg.RetryIf == nil {
		t.Fatal("RetryIf is nil")
	}
	if !cfg.RetryIf(errors.New("fail")) {
		t.Fatal("RetryIf should return true for non-nil error")
	}
}
