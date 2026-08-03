package circuitbreaker

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	ptime "github.com/project-t/projectt/internal/time"
)

var errTest = errors.New("test failure")

func newTestBreaker(t *testing.T, cfg Config) (*CircuitBreaker, *ptime.MockClock) {
	t.Helper()
	clock := ptime.NewMockClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	cb := newWithClock("test", cfg, clock)
	return cb, clock
}

func successFn(context.Context) error { return nil }
func failureFn(context.Context) error { return errTest }

func TestExecuteSuccessClosed(t *testing.T) {
	cb, _ := newTestBreaker(t, Config{
		MaxRequests: 3,
		Interval:    0,
		Timeout:     time.Second,
	})

	if err := cb.Execute(context.Background(), successFn); err != nil {
		t.Fatalf("Execute() = %v, want nil", err)
	}
	if state := cb.State(); state != StateClosed {
		t.Fatalf("State() = %v, want %v", state, StateClosed)
	}
	counts := cb.Counts()
	if counts.Requests != 1 {
		t.Fatalf("counts.Requests = %d, want 1", counts.Requests)
	}
	if counts.TotalSuccesses != 1 {
		t.Fatalf("counts.TotalSuccesses = %d, want 1", counts.TotalSuccesses)
	}
	if counts.ConsecutiveFailures != 0 {
		t.Fatalf("counts.ConsecutiveFailures = %d, want 0", counts.ConsecutiveFailures)
	}
}

func TestExecuteFailureTripsOpen(t *testing.T) {
	cb, _ := newTestBreaker(t, Config{
		MaxRequests: 3,
		Interval:    0,
		Timeout:     time.Second,
	})

	for i := 0; i < 3; i++ {
		if err := cb.Execute(context.Background(), failureFn); !errors.Is(err, errTest) {
			t.Fatalf("Execute() call %d = %v, want %v", i, err, errTest)
		}
	}
	if state := cb.State(); state != StateOpen {
		t.Fatalf("State() = %v, want %v", state, StateOpen)
	}
	// After the state transition to Open, a new generation starts and counts
	// are reset to zero. Verify the reset rather than the pre-transition values.
	counts := cb.Counts()
	if counts.ConsecutiveFailures != 0 {
		t.Fatalf("counts.ConsecutiveFailures = %d, want 0 (reset on state change)", counts.ConsecutiveFailures)
	}
	if counts.TotalFailures != 0 {
		t.Fatalf("counts.TotalFailures = %d, want 0 (reset on state change)", counts.TotalFailures)
	}
}

func TestOpenRejectsRequests(t *testing.T) {
	cb, _ := newTestBreaker(t, Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
	})

	if err := cb.Execute(context.Background(), failureFn); !errors.Is(err, errTest) {
		t.Fatalf("Execute() = %v, want %v", err, errTest)
	}
	if state := cb.State(); state != StateOpen {
		t.Fatalf("State() = %v, want %v", state, StateOpen)
	}

	called := atomic.Bool{}
	err := cb.Execute(context.Background(), func(context.Context) error {
		called.Store(true)
		return nil
	})
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("Execute() = %v, want %v", err, ErrCircuitOpen)
	}
	if called.Load() {
		t.Fatal("fn was invoked while circuit open")
	}
}

func TestHalfOpenAllowsLimitedRequests(t *testing.T) {
	cb, clock := newTestBreaker(t, Config{
		MaxRequests: 2,
		Interval:    0,
		Timeout:     time.Second,
	})

	// Trip the circuit open with two consecutive failures.
	_ = cb.Execute(context.Background(), failureFn)
	_ = cb.Execute(context.Background(), failureFn)
	if state := cb.State(); state != StateOpen {
		t.Fatalf("State() = %v, want %v", state, StateOpen)
	}

	// Advance past the timeout to move to half-open.
	clock.Advance(2 * time.Second)
	if state := cb.State(); state != StateHalfOpen {
		t.Fatalf("State() = %v, want %v", state, StateHalfOpen)
	}

	// Start two concurrent trial requests that block inside fn so neither
	// completes (and therefore neither closes/re-opens the circuit) before
	// we submit the third.
	barrier := make(chan struct{})
	var started sync.WaitGroup
	started.Add(2)
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			_ = cb.Execute(context.Background(), func(context.Context) error {
				started.Done()
				<-barrier
				return nil
			})
		}()
	}
	started.Wait() // both trials have passed beforeRequest and are in fn

	// A third trial is rejected as too many requests (MaxRequests == 2).
	err := cb.Execute(context.Background(), successFn)
	if !errors.Is(err, ErrTooManyRequests) {
		t.Fatalf("Execute() #3 = %v, want %v", err, ErrTooManyRequests)
	}

	// Release the two in-flight trials; both succeed so the circuit closes.
	close(barrier)
	wg.Wait()
	if state := cb.State(); state != StateClosed {
		t.Fatalf("State() = %v, want %v", state, StateClosed)
	}
}

func TestHalfOpenSuccessClosesCircuit(t *testing.T) {
	cb, clock := newTestBreaker(t, Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
	})

	_ = cb.Execute(context.Background(), failureFn)
	if state := cb.State(); state != StateOpen {
		t.Fatalf("State() = %v, want %v", state, StateOpen)
	}

	clock.Advance(2 * time.Second)
	if state := cb.State(); state != StateHalfOpen {
		t.Fatalf("State() = %v, want %v", state, StateHalfOpen)
	}

	if err := cb.Execute(context.Background(), successFn); err != nil {
		t.Fatalf("Execute() = %v, want nil", err)
	}
	if state := cb.State(); state != StateClosed {
		t.Fatalf("State() = %v, want %v", state, StateClosed)
	}
}

func TestHalfOpenFailureReopensCircuit(t *testing.T) {
	cb, clock := newTestBreaker(t, Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
	})

	_ = cb.Execute(context.Background(), failureFn)
	if state := cb.State(); state != StateOpen {
		t.Fatalf("State() = %v, want %v", state, StateOpen)
	}

	clock.Advance(2 * time.Second)
	if state := cb.State(); state != StateHalfOpen {
		t.Fatalf("State() = %v, want %v", state, StateHalfOpen)
	}

	if err := cb.Execute(context.Background(), failureFn); !errors.Is(err, errTest) {
		t.Fatalf("Execute() = %v, want %v", err, errTest)
	}
	if state := cb.State(); state != StateOpen {
		t.Fatalf("State() = %v, want %v", state, StateOpen)
	}
}

func TestStateChangeCallback(t *testing.T) {
	var (
		mu    sync.Mutex
		calls []stateChange
	)
	cfg := Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
		OnStateChange: func(name string, from, to State) {
			mu.Lock()
			defer mu.Unlock()
			calls = append(calls, stateChange{name, from, to})
		},
	}
	cb, clock := newTestBreaker(t, cfg)

	// closed -> open on failure.
	_ = cb.Execute(context.Background(), failureFn)
	// open -> half-open after timeout.
	clock.Advance(2 * time.Second)
	_ = cb.State()
	// half-open -> closed on success.
	_ = cb.Execute(context.Background(), successFn)

	mu.Lock()
	defer mu.Unlock()
	want := []stateChange{
		{"test", StateClosed, StateOpen},
		{"test", StateOpen, StateHalfOpen},
		{"test", StateHalfOpen, StateClosed},
	}
	if len(calls) != len(want) {
		t.Fatalf("got %d callbacks, want %d: %+v", len(calls), len(want), calls)
	}
	for i, w := range want {
		if calls[i] != w {
			t.Fatalf("callback %d = %+v, want %+v", i, calls[i], w)
		}
	}
}

type stateChange struct {
	name string
	from State
	to   State
}

func TestCountsAfterMixedRequests(t *testing.T) {
	cb, _ := newTestBreaker(t, Config{
		MaxRequests: 5,
		Interval:    0,
		Timeout:     time.Second,
	})

	_ = cb.Execute(context.Background(), successFn)
	_ = cb.Execute(context.Background(), successFn)
	_ = cb.Execute(context.Background(), failureFn)

	counts := cb.Counts()
	if counts.Requests != 3 {
		t.Fatalf("counts.Requests = %d, want 3", counts.Requests)
	}
	if counts.TotalSuccesses != 2 {
		t.Fatalf("counts.TotalSuccesses = %d, want 2", counts.TotalSuccesses)
	}
	if counts.TotalFailures != 1 {
		t.Fatalf("counts.TotalFailures = %d, want 1", counts.TotalFailures)
	}
	if counts.ConsecutiveFailures != 1 {
		t.Fatalf("counts.ConsecutiveFailures = %d, want 1", counts.ConsecutiveFailures)
	}
}

func TestExecuteHonoursCancelledContext(t *testing.T) {
	cb, _ := newTestBreaker(t, Config{
		MaxRequests: 3,
		Interval:    0,
		Timeout:     time.Second,
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := cb.Execute(ctx, successFn)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute() = %v, want %v", err, context.Canceled)
	}
	if counts := cb.Counts(); counts.Requests != 0 {
		t.Fatalf("counts.Requests = %d, want 0 (cancelled before recording)", counts.Requests)
	}
}

func TestStateString(t *testing.T) {
	tests := []struct {
		state State
		want  string
	}{
		{StateClosed, "closed"},
		{StateHalfOpen, "half-open"},
		{StateOpen, "open"},
		{State(99), "unknown"},
	}
	for _, tc := range tests {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("State(%d).String() = %q, want %q", tc.state, got, tc.want)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.MaxRequests != 20 {
		t.Fatalf("MaxRequests = %d, want 20", cfg.MaxRequests)
	}
	if cfg.Interval != 60*time.Second {
		t.Fatalf("Interval = %v, want 60s", cfg.Interval)
	}
	if cfg.Timeout != 60*time.Second {
		t.Fatalf("Timeout = %v, want 60s", cfg.Timeout)
	}
	if cfg.OnStateChange != nil {
		t.Fatal("OnStateChange should be nil by default")
	}
}

func TestNameAndMetrics(t *testing.T) {
	cb, _ := newTestBreaker(t, Config{
		MaxRequests: 3,
		Interval:    0,
		Timeout:     time.Second,
	})
	if cb.Name() != "test" {
		t.Fatalf("Name() = %q, want %q", cb.Name(), "test")
	}
	_ = cb.Execute(context.Background(), successFn)
	m := cb.Metrics()
	if m.State != StateClosed {
		t.Fatalf("Metrics.State = %v, want %v", m.State, StateClosed)
	}
	if m.Counts.TotalSuccesses != 1 {
		t.Fatalf("Metrics.Counts.TotalSuccesses = %d, want 1", m.Counts.TotalSuccesses)
	}
}

func TestExecuteConcurrent(t *testing.T) {
	cb, _ := newTestBreaker(t, Config{
		MaxRequests: 1000,
		Interval:    0,
		Timeout:     time.Second,
	})

	var wg sync.WaitGroup
	var successes atomic.Uint32
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := cb.Execute(context.Background(), successFn); err == nil {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := successes.Load(); got != 50 {
		t.Fatalf("successes = %d, want 50", got)
	}
	if counts := cb.Counts(); counts.TotalSuccesses != 50 {
		t.Fatalf("counts.TotalSuccesses = %d, want 50", counts.TotalSuccesses)
	}
}
