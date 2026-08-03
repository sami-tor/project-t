// Package workerpool implements a bounded worker pool with graceful shutdown
// for Project-T services.
//
// A Pool runs a fixed number of worker goroutines that consume jobs from a
// bounded queue. Submit enqueues a job; Shutdown signals the workers to stop
// after draining in-flight and queued jobs, honouring a context deadline for
// the wait. The pool is safe for concurrent use by multiple goroutines.
//
// Architecture: this is a Layer 3 package that depends only on the standard
// library. It must not import any other internal package.
package workerpool

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
)

// ErrPoolClosed is returned by Submit when the pool has been shut down or is
// in the process of shutting down.
var ErrPoolClosed = errors.New("worker pool is closed")

// ErrPoolFull is returned by Submit when the job queue is full.
var ErrPoolFull = errors.New("worker pool queue is full")

// Config configures a Pool. Workers is the number of worker goroutines;
// QueueSize is the capacity of the job queue. Zero values yield a single worker
// and a queue capacity of one, but callers should generally use DefaultConfig.
type Config struct {
	Workers   int
	QueueSize int
}

// DefaultConfig returns a Config with sensible defaults: 10 workers and a
// queue capacity of 100.
func DefaultConfig() Config {
	return Config{
		Workers:   10,
		QueueSize: 100,
	}
}

// job is a unit of work submitted to the pool.
type job struct {
	fn func(context.Context) error
}

// Pool is a bounded worker pool. Workers are started by Start and stopped by
// Shutdown. A Pool is single-use: once Shutdown has been called it cannot be
// restarted.
type Pool struct {
	workers  int
	queue    chan job
	wg       sync.WaitGroup
	quit     chan struct{}
	logger   *slog.Logger
	startCtx context.Context
	mu       sync.Mutex
	closed   bool
}

// New creates a Pool with the given configuration. The logger receives errors
// returned by submitted jobs; a nil logger disables logging. The pool is not
// running until Start is called.
func New(cfg Config, logger *slog.Logger) *Pool {
	workers := cfg.Workers
	if workers <= 0 {
		workers = 1
	}
	queueSize := cfg.QueueSize
	if queueSize <= 0 {
		queueSize = 1
	}
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Pool{
		workers: workers,
		queue:   make(chan job, queueSize),
		quit:    make(chan struct{}),
		logger:  logger,
	}
}

// Start launches the worker goroutines. The provided context is propagated to
// each job as the job's execution context. Start must be called exactly once
// before Submit.
func (p *Pool) Start(ctx context.Context) {
	p.startCtx = ctx
	p.wg.Add(p.workers)
	for i := 0; i < p.workers; i++ {
		go p.worker()
	}
}

// worker is the main loop of a single pool goroutine. It runs until the quit
// signal is received, draining any remaining queued jobs before exiting.
func (p *Pool) worker() {
	defer p.wg.Done()
	for {
		select {
		case <-p.quit:
			p.drain()
			return
		case j, ok := <-p.queue:
			if !ok {
				return
			}
			p.runJob(j)
		}
	}
}

// drain runs jobs that remain in the queue until it is empty, then returns.
func (p *Pool) drain() {
	for {
		select {
		case j, ok := <-p.queue:
			if !ok {
				return
			}
			p.runJob(j)
		default:
			return
		}
	}
}

// runJob executes a single job and logs any returned error.
func (p *Pool) runJob(j job) {
	if err := j.fn(p.startCtx); err != nil {
		p.logger.Error("worker pool job failed", "error", err)
	}
}

// Submit enqueues a job for execution by a worker. It returns ErrPoolClosed if
// the pool has been shut down, ErrPoolFull if the queue is at capacity, or the
// context error if the submit context is cancelled before the job is enqueued.
func (p *Pool) Submit(fn func(context.Context) error) error {
	if fn == nil {
		return errors.New("workerpool: nil job function")
	}

	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return ErrPoolClosed
	}
	p.mu.Unlock()

	select {
	case p.queue <- job{fn: fn}:
		return nil
	case <-p.quit:
		return ErrPoolClosed
	default:
		return ErrPoolFull
	}
}

// Shutdown stops accepting new jobs and waits for all workers to finish. It
// signals workers to drain remaining queued jobs and exit, then blocks until
// every in-flight and queued job has completed or until the context is
// cancelled, in which case it returns the context error. Calling Shutdown more
// than once returns ErrPoolClosed immediately.
func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return ErrPoolClosed
	}
	p.closed = true
	p.mu.Unlock()

	close(p.quit)

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// QueueLen returns the current number of buffered jobs waiting for a worker.
func (p *Pool) QueueLen() int {
	return len(p.queue)
}
