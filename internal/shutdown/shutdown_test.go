package shutdown

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// noopHandler discards all log output during tests.
func noopHandler() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError + 1}))
}

// recordingCloser records the order in which Close was called.
type recordingCloser struct {
	name   string
	order  *[]string
	mu     *sync.Mutex
	err    error
	delay  time.Duration
	closed *atomic.Int32
}

func (r *recordingCloser) Close(ctx context.Context) error {
	if r.delay > 0 {
		select {
		case <-time.After(r.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if r.closed != nil {
		r.closed.Add(1)
	}
	r.mu.Lock()
	*r.order = append(*r.order, r.name)
	r.mu.Unlock()
	return r.err
}

func TestAddAndShutdownAllSucceed(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	order := []string{}
	m := NewManager(5*time.Second, noopHandler())

	m.Add("a", &recordingCloser{name: "a", order: &order, mu: &mu})
	m.Add("b", &recordingCloser{name: "b", order: &order, mu: &mu})
	m.Add("c", &recordingCloser{name: "c", order: &order, mu: &mu})

	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v, want nil", err)
	}

	want := []string{"c", "b", "a"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i, name := range want {
		if order[i] != name {
			t.Fatalf("order[%d] = %q, want %q (full order: %v)", i, order[i], name, order)
		}
	}
}

func TestAddFuncAndShutdown(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	order := []string{}
	m := NewManager(5*time.Second, noopHandler())

	m.AddFunc("first", func(context.Context) error {
		mu.Lock()
		order = append(order, "first")
		mu.Unlock()
		return nil
	})
	m.AddFunc("second", func(context.Context) error {
		mu.Lock()
		order = append(order, "second")
		mu.Unlock()
		return nil
	})

	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v, want nil", err)
	}
	want := []string{"second", "first"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i, name := range want {
		if order[i] != name {
			t.Fatalf("order[%d] = %q, want %q", i, order[i], name)
		}
	}
}

func TestShutdownOneFails(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	order := []string{}
	wantErr := errors.New("close failed")
	m := NewManager(5*time.Second, noopHandler())

	m.Add("a", &recordingCloser{name: "a", order: &order, mu: &mu})
	m.Add("b", &recordingCloser{name: "b", order: &order, mu: &mu, err: wantErr})
	m.Add("c", &recordingCloser{name: "c", order: &order, mu: &mu})

	err := m.Shutdown(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Shutdown() error = %v, want %v", err, wantErr)
	}

	// All closers should still be called despite the error.
	if len(order) != 3 {
		t.Fatalf("order = %v, want 3 closers called", order)
	}
}

func TestShutdownReverseOrder(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	order := []string{}
	m := NewManager(5*time.Second, noopHandler())

	for _, name := range []string{"1", "2", "3", "4", "5"} {
		m.Add(name, &recordingCloser{name: name, order: &order, mu: &mu})
	}

	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v, want nil", err)
	}

	want := []string{"5", "4", "3", "2", "1"}
	for i, name := range want {
		if order[i] != name {
			t.Fatalf("order[%d] = %q, want %q (full: %v)", i, order[i], name, order)
		}
	}
}

func TestShutdownEmpty(t *testing.T) {
	t.Parallel()
	m := NewManager(5*time.Second, noopHandler())
	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v, want nil", err)
	}
}

func TestShutdownTimeout(t *testing.T) {
	t.Parallel()
	m := NewManager(50*time.Millisecond, noopHandler())

	var closed atomic.Int32
	m.Add("slow", &recordingCloser{
		name:   "slow",
		mu:     &sync.Mutex{},
		order:  &[]string{},
		delay:  1 * time.Second,
		closed: &closed,
	})

	err := m.Shutdown(context.Background())
	if err == nil {
		t.Fatal("Shutdown() error = nil, want timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown() error = %v, want context.DeadlineExceeded", err)
	}
}

func TestNewManagerNilLogger(t *testing.T) {
	t.Parallel()
	m := NewManager(5*time.Second, nil)
	if m == nil {
		t.Fatal("NewManager() = nil, want non-nil")
	}
	// Should not panic when logging.
	m.Add("test", &recordingCloser{name: "test", mu: &sync.Mutex{}, order: &[]string{}})
	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v, want nil", err)
	}
}

func TestWaitForSignal(t *testing.T) {
	t.Parallel()
	m := NewManager(5*time.Second, noopHandler())

	done := make(chan struct{})
	go func() {
		m.WaitForSignal(syscall.SIGTERM)
		close(done)
	}()

	// Give the goroutine time to register the signal handler.
	time.Sleep(50 * time.Millisecond)

	// Send SIGTERM to the current process.
	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatalf("FindProcess() error = %v", err)
	}
	if err := p.Signal(syscall.SIGTERM); err != nil {
		t.Fatalf("Signal() error = %v", err)
	}

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("WaitForSignal did not return after SIGTERM")
	}
}

func TestWaitForSignalDefault(t *testing.T) {
	t.Parallel()
	m := NewManager(5*time.Second, noopHandler())

	done := make(chan struct{})
	go func() {
		m.WaitForSignal()
		close(done)
	}()

	time.Sleep(50 * time.Millisecond)

	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatalf("FindProcess() error = %v", err)
	}
	if err := p.Signal(os.Interrupt); err != nil {
		t.Fatalf("Signal() error = %v", err)
	}

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("WaitForSignal did not return after Interrupt")
	}
}

func TestRunSuccess(t *testing.T) {
	t.Parallel()
	var closed atomic.Int32
	m := NewManager(5*time.Second, noopHandler())
	m.Add("resource", &recordingCloser{
		name:   "resource",
		mu:     &sync.Mutex{},
		order:  &[]string{},
		closed: &closed,
	})

	err := Run(context.Background(), m, func(ctx context.Context) error {
		return nil
	})
	if err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
	if got := closed.Load(); got != 1 {
		t.Fatalf("resource closed %d times, want 1", got)
	}
}

func TestRunFnError(t *testing.T) {
	t.Parallel()
	wantErr := errors.New("fn failed")
	m := NewManager(5*time.Second, noopHandler())
	m.Add("resource", &recordingCloser{name: "resource", mu: &sync.Mutex{}, order: &[]string{}})

	err := Run(context.Background(), m, func(ctx context.Context) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Run() error = %v, want %v", err, wantErr)
	}
}

func TestRunShutdownError(t *testing.T) {
	t.Parallel()
	wantErr := errors.New("close failed")
	m := NewManager(5*time.Second, noopHandler())
	m.Add("resource", &recordingCloser{
		name:  "resource",
		mu:    &sync.Mutex{},
		order: &[]string{},
		err:   wantErr,
	})

	err := Run(context.Background(), m, func(ctx context.Context) error {
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Run() error = %v, want %v", err, wantErr)
	}
}

func TestRunContextCancelled(t *testing.T) {
	t.Parallel()
	m := NewManager(5*time.Second, noopHandler())
	m.Add("resource", &recordingCloser{name: "resource", mu: &sync.Mutex{}, order: &[]string{}})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Run(ctx, m, func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want nil or context.Canceled", err)
	}
}
