// Package shutdown provides graceful shutdown coordination for Project-T
// services. It maintains a list of named closers, closes them in reverse
// order of registration (LIFO), logs each step, and can block until a
// termination signal is received.
package shutdown

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Closer is a resource that can be closed with a context for timeout control.
// Implementations should respect ctx cancellation.
type Closer interface {
	Close(ctx context.Context) error
}

// namedCloser pairs a name with a Closer for logging during shutdown.
type namedCloser struct {
	name   string
	closer Closer
}

// Manager coordinates graceful shutdown of multiple resources. Closers are
// closed in reverse order of registration (last registered is closed first).
// The first error encountered is returned; subsequent closers are still
// attempted.
type Manager struct {
	mu      sync.Mutex
	closers []namedCloser
	timeout time.Duration
	logger  *slog.Logger
}

// NewManager creates a Manager with the given shutdown timeout and logger.
// When logger is nil, logging is disabled. The timeout is applied to each
// individual closer via a per-close context derived from the context passed
// to Shutdown.
func NewManager(timeout time.Duration, logger *slog.Logger) *Manager {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Manager{
		timeout: timeout,
		logger:  logger,
	}
}

// Add registers a named Closer. Closers are closed in reverse order of
// registration.
func (m *Manager) Add(name string, c Closer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closers = append(m.closers, namedCloser{name: name, closer: c})
}

// AddFunc registers a named closer function. This is a convenience for
// callers that have a function rather than a Closer implementation.
func (m *Manager) AddFunc(name string, fn func(ctx context.Context) error) {
	m.Add(name, closerFunc(fn))
}

// closerFunc is a function adapter for the Closer interface.
type closerFunc func(ctx context.Context) error

func (f closerFunc) Close(ctx context.Context) error { return f(ctx) }

// Shutdown closes all registered closers in reverse order of registration
// (LIFO). Each closer is given a timeout-bounded context derived from ctx.
// The first error encountered is returned; remaining closers are still
// closed. When no closers are registered, it returns nil.
func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	closers := make([]namedCloser, len(m.closers))
	copy(closers, m.closers)
	m.mu.Unlock()

	// Reverse so the last registered closer is closed first.
	for i, j := 0, len(closers)-1; i < j; i, j = i+1, j-1 {
		closers[i], closers[j] = closers[j], closers[i]
	}

	var firstErr error
	for _, nc := range closers {
		m.logger.Info("closing resource", "name", nc.name)
		if err := m.closeOne(ctx, nc); err != nil {
			m.logger.Error("failed to close resource", "name", nc.name, "error", err)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		m.logger.Info("closed resource", "name", nc.name)
	}
	return firstErr
}

// closeOne closes a single named closer with a timeout-bounded context. When
// m.timeout is positive, a context with timeout is derived from ctx; otherwise
// ctx is used directly.
func (m *Manager) closeOne(ctx context.Context, nc namedCloser) error {
	closeCtx := ctx
	if m.timeout > 0 {
		var cancel context.CancelFunc
		closeCtx, cancel = context.WithTimeout(ctx, m.timeout)
		defer cancel()
	}
	return nc.closer.Close(closeCtx)
}

// WaitForSignal blocks until one of the given signals is received. If no
// signals are provided, it defaults to SIGINT and SIGTERM. It is intended to
// be called in a separate goroutine before Shutdown.
func (m *Manager) WaitForSignal(sigs ...os.Signal) {
	if len(sigs) == 0 {
		sigs = []os.Signal{os.Interrupt, syscall.SIGTERM}
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, sigs...)
	defer signal.Stop(ch)
	<-ch
}

// Run executes fn with the given context. It blocks until fn returns or a
// signal is received, whichever comes first. When a signal is received, the
// context is cancelled so fn can unwind. After fn returns (or the context is
// cancelled), m.Shutdown is called to close all registered resources. The
// returned error is the result of fn when fn errors; otherwise it is the
// shutdown error.
//
// If fn returns nil and no signal was received, Run still calls Shutdown to
// ensure all resources are released.
func Run(ctx context.Context, m *Manager, fn func(context.Context) error) error {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	fnErrCh := make(chan error, 1)
	go func() {
		fnErrCh <- fn(runCtx)
	}()

	var fnErr error
	select {
	case fnErr = <-fnErrCh:
	case <-sigCh:
		m.logger.Info("shutdown signal received")
		cancel()
		fnErr = <-fnErrCh
	}

	shutdownCtx := context.Background()
	if m.timeout > 0 {
		var shutdownCancel context.CancelFunc
		shutdownCtx, shutdownCancel = context.WithTimeout(shutdownCtx, m.timeout)
		defer shutdownCancel()
	}
	shutdownErr := m.Shutdown(shutdownCtx)

	if fnErr != nil {
		return fnErr
	}
	return shutdownErr
}

// Compile-time interface checks.
var _ Closer = closerFunc(nil)
