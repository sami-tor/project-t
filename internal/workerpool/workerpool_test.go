package workerpool

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newPool(t *testing.T, cfg Config) *Pool {
	t.Helper()
	return New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestSubmitSuccess(t *testing.T) {
	p := newPool(t, DefaultConfig())
	p.Start(context.Background())

	var ran atomic.Bool
	if err := p.Submit(func(context.Context) error {
		ran.Store(true)
		return nil
	}); err != nil {
		t.Fatalf("Submit() = %v, want nil", err)
	}

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	if !ran.Load() {
		t.Fatal("job did not run")
	}
}

func TestSubmitNilFunction(t *testing.T) {
	p := newPool(t, DefaultConfig())
	p.Start(context.Background())
	defer func() { _ = p.Shutdown(context.Background()) }()

	if err := p.Submit(nil); err == nil {
		t.Fatal("Submit(nil) = nil, want error")
	}
}

func TestSubmitFullQueue(t *testing.T) {
	// One worker that blocks until released, queue size 2.
	p := newPool(t, Config{Workers: 1, QueueSize: 2})
	release := make(chan struct{})
	started := make(chan struct{})
	p.Start(context.Background())

	// First job occupies the single worker.
	_ = p.Submit(func(context.Context) error {
		close(started)
		<-release
		return nil
	})
	<-started // wait until the worker has picked up the first job
	// Fill the queue with two more jobs.
	block := func(context.Context) error { return nil }
	if err := p.Submit(block); err != nil {
		t.Fatalf("Submit() #2 = %v, want nil", err)
	}
	if err := p.Submit(block); err != nil {
		t.Fatalf("Submit() #3 = %v, want nil", err)
	}
	// Queue is now full; the next Submit must return ErrPoolFull.
	if err := p.Submit(block); !errors.Is(err, ErrPoolFull) {
		t.Fatalf("Submit() #4 = %v, want %v", err, ErrPoolFull)
	}

	close(release)
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
}

func TestSubmitClosedPool(t *testing.T) {
	p := newPool(t, DefaultConfig())
	p.Start(context.Background())

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	if err := p.Submit(func(context.Context) error { return nil }); !errors.Is(err, ErrPoolClosed) {
		t.Fatalf("Submit() after Shutdown = %v, want %v", err, ErrPoolClosed)
	}
}

func TestShutdownGraceful(t *testing.T) {
	p := newPool(t, Config{Workers: 2, QueueSize: 100})
	p.Start(context.Background())

	var completed atomic.Uint32
	const total = 20
	for i := 0; i < total; i++ {
		_ = p.Submit(func(context.Context) error {
			completed.Add(1)
			return nil
		})
	}

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	if got := completed.Load(); got != total {
		t.Fatalf("completed = %d, want %d (graceful shutdown drains queue)", got, total)
	}
}

func TestShutdownTimeout(t *testing.T) {
	p := newPool(t, Config{Workers: 1, QueueSize: 1})
	p.Start(context.Background())

	// Submit a job that blocks forever.
	_ = p.Submit(func(context.Context) error {
		select {}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := p.Shutdown(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown() = %v, want %v", err, context.DeadlineExceeded)
	}
}

func TestShutdownTwice(t *testing.T) {
	p := newPool(t, DefaultConfig())
	p.Start(context.Background())

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("first Shutdown() = %v, want nil", err)
	}
	if err := p.Shutdown(context.Background()); !errors.Is(err, ErrPoolClosed) {
		t.Fatalf("second Shutdown() = %v, want %v", err, ErrPoolClosed)
	}
}

func TestMultipleWorkersAllRun(t *testing.T) {
	const workers = 5
	p := newPool(t, Config{Workers: workers, QueueSize: 100})
	p.Start(context.Background())

	var ran atomic.Uint32
	const total = 100
	var wg sync.WaitGroup
	wg.Add(total)
	for i := 0; i < total; i++ {
		_ = p.Submit(func(context.Context) error {
			defer wg.Done()
			ran.Add(1)
			return nil
		})
	}

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	if got := ran.Load(); got != total {
		t.Fatalf("ran = %d, want %d (all jobs must run)", got, total)
	}
}

func TestJobExecutionAllRun(t *testing.T) {
	p := newPool(t, Config{Workers: 4, QueueSize: 50})
	p.Start(context.Background())

	results := make(chan int, 50)
	for i := 0; i < 50; i++ {
		i := i
		_ = p.Submit(func(context.Context) error {
			results <- i
			return nil
		})
	}

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	close(results)

	seen := make(map[int]bool, 50)
	for v := range results {
		if seen[v] {
			t.Fatalf("duplicate result %d", v)
		}
		seen[v] = true
	}
	if len(seen) != 50 {
		t.Fatalf("seen %d unique results, want 50", len(seen))
	}
}

func TestJobErrorLogged(t *testing.T) {
	// Use a logger that captures records so we can assert the error was logged.
	var (
		mu      sync.Mutex
		records []string
	)
	handler := slog.NewTextHandler(&captureWriter{mu: &mu, records: &records}, nil)
	p := New(DefaultConfig(), slog.New(handler))
	p.Start(context.Background())

	wantErr := errors.New("job boom")
	_ = p.Submit(func(context.Context) error {
		return wantErr
	})

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(records) == 0 {
		t.Fatal("expected at least one log record for job error")
	}
}

type captureWriter struct {
	mu      *sync.Mutex
	records *[]string
}

func (w *captureWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	*w.records = append(*w.records, string(b))
	return len(b), nil
}

func TestQueueLen(t *testing.T) {
	p := newPool(t, Config{Workers: 1, QueueSize: 5})
	p.Start(context.Background())

	release := make(chan struct{})
	started := make(chan struct{})
	// Occupy the single worker.
	_ = p.Submit(func(context.Context) error {
		close(started)
		<-release
		return nil
	})
	<-started // wait until the worker has picked up the first job
	// Enqueue 3 jobs that will wait in the queue.
	for i := 0; i < 3; i++ {
		_ = p.Submit(func(context.Context) error { return nil })
	}
	if got := p.QueueLen(); got != 3 {
		t.Fatalf("QueueLen() = %d, want 3", got)
	}

	close(release)
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Workers != 10 {
		t.Fatalf("Workers = %d, want 10", cfg.Workers)
	}
	if cfg.QueueSize != 100 {
		t.Fatalf("QueueSize = %d, want 100", cfg.QueueSize)
	}
}

func TestNewDefaultsForZero(t *testing.T) {
	p := New(Config{}, nil)
	p.Start(context.Background())
	// Must not panic; nil logger is replaced with a discard handler.
	if err := p.Submit(func(context.Context) error { return nil }); err != nil {
		t.Fatalf("Submit() = %v, want nil", err)
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
}

func TestSubmitConcurrent(t *testing.T) {
	p := newPool(t, Config{Workers: 8, QueueSize: 200})
	p.Start(context.Background())

	var wg sync.WaitGroup
	var ran atomic.Uint32
	const goroutines = 20
	const perG = 10
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perG; j++ {
				_ = p.Submit(func(context.Context) error {
					ran.Add(1)
					return nil
				})
			}
		}()
	}
	wg.Wait()

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() = %v, want nil", err)
	}
	if got := ran.Load(); got != goroutines*perG {
		t.Fatalf("ran = %d, want %d", got, goroutines*perG)
	}
}
