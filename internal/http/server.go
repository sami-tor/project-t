package httpserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/project-t/projectt/internal/constants"
)

// listenConfig is the default net.ListenConfig used by Server.Start. It is a
// package-level variable so that tests can override it if needed.
var listenConfig = net.ListenConfig{}

// Config holds the tunable parameters for an HTTP server. All duration fields
// default to values from the constants package when constructed via
// DefaultConfig.
type Config struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
}

// DefaultConfig returns a Config populated with production-safe defaults from
// the constants package. The address defaults to constants.DefaultHTTPAddr.
func DefaultConfig() Config {
	return Config{
		Addr:              constants.DefaultHTTPAddr,
		ReadHeaderTimeout: time.Duration(constants.DefaultReadHeaderTimeoutSec) * time.Second,
		ReadTimeout:       time.Duration(constants.DefaultReadTimeoutSec) * time.Second,
		WriteTimeout:      time.Duration(constants.DefaultWriteTimeoutSec) * time.Second,
		IdleTimeout:       time.Duration(constants.DefaultIdleTimeoutSec) * time.Second,
		MaxHeaderBytes:    constants.DefaultMaxHeaderBytes,
	}
}

// Server is a configurable HTTP server that supports context-driven startup
// and graceful shutdown. It is safe for concurrent use after construction.
type Server struct {
	httpServer *http.Server
	handler    http.Handler
	mu         sync.RWMutex
	addr       string
}

// New creates a Server from the given Config and handler. The returned Server
// is not started; call Start to begin serving.
func New(cfg Config, handler http.Handler) *Server {
	hs := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    cfg.MaxHeaderBytes,
	}
	return &Server{
		httpServer: hs,
		handler:    handler,
		addr:       cfg.Addr,
	}
}

// Start begins listening on the configured address and blocks until ctx is
// cancelled or the server encounters a fatal error. When ctx is cancelled,
// Start initiates a graceful shutdown using ctx as the shutdown deadline and
// returns nil. A non-nil error is returned when the server fails to start or
// shuts down unexpectedly.
//
// When the configured address is ":0" or otherwise requests an ephemeral port,
// the actual address can be retrieved via Addr after Start has begun serving.
func (s *Server) Start(ctx context.Context) error {
	ln, err := listenConfig.Listen(ctx, "tcp", s.httpServer.Addr)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.addr = ln.Addr().String()
	s.mu.Unlock()

	serveErrCh := make(chan error, 1)
	go func() {
		err := s.httpServer.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrCh <- err
			return
		}
		serveErrCh <- nil
	}()

	select {
	case <-ctx.Done():
		// Use a fresh background context for shutdown because ctx is already
		// cancelled. If the original context had a deadline, derive a new
		// timeout from it to bound the shutdown.
		shutdownCtx := context.Background()
		if deadline, ok := ctx.Deadline(); ok {
			var cancel context.CancelFunc
			shutdownCtx, cancel = context.WithDeadline(context.Background(), deadline)
			defer cancel()
		}
		return s.httpServer.Shutdown(shutdownCtx)
	case err := <-serveErrCh:
		return err
	}
}

// Shutdown gracefully shuts down the server without interrupting active
// connections. It blocks until all outstanding requests have completed or ctx
// is cancelled. If ctx is cancelled before shutdown finishes, Shutdown returns
// ctx.Err().
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Addr returns the address the server is configured to listen on. After Start
// has been called with an ephemeral port (e.g. ":0"), Addr returns the actual
// bound address.
func (s *Server) Addr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.addr
}
