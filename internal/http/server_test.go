package httpserver

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/project-t/projectt/internal/constants"
)

// newTestHandler returns a simple handler that responds with 200 OK and a
// static body.
func newTestHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	}
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"Addr", cfg.Addr, constants.DefaultHTTPAddr},
		{"ReadHeaderTimeout", cfg.ReadHeaderTimeout, time.Duration(constants.DefaultReadHeaderTimeoutSec) * time.Second},
		{"ReadTimeout", cfg.ReadTimeout, time.Duration(constants.DefaultReadTimeoutSec) * time.Second},
		{"WriteTimeout", cfg.WriteTimeout, time.Duration(constants.DefaultWriteTimeoutSec) * time.Second},
		{"IdleTimeout", cfg.IdleTimeout, time.Duration(constants.DefaultIdleTimeoutSec) * time.Second},
		{"MaxHeaderBytes", cfg.MaxHeaderBytes, constants.DefaultMaxHeaderBytes},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.got != tc.want {
				t.Fatalf("%s = %v, want %v", tc.name, tc.got, tc.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.Addr = ":0"
	srv := New(cfg, newTestHandler())

	if srv == nil {
		t.Fatal("New() = nil, want non-nil")
	}
	if srv.handler == nil {
		t.Fatal("handler = nil, want non-nil")
	}
	if srv.httpServer == nil {
		t.Fatal("httpServer = nil, want non-nil")
	}
}

func TestAddr(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.Addr = ":9091"
	srv := New(cfg, newTestHandler())
	if got := srv.Addr(); got != ":9091" {
		t.Fatalf("Addr() = %q, want %q", got, ":9091")
	}
}

func TestStartAndShutdown(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Addr = "127.0.0.1:0"
	srv := New(cfg, newTestHandler())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	startErrCh := make(chan error, 1)
	go func() {
		startErrCh <- srv.Start(ctx)
	}()

	// Wait for the server to bind to an ephemeral port.
	boundAddr := waitForAddr(t, srv)

	// Send a request to verify the server is serving.
	resp, err := http.Get("http://" + boundAddr + "/")
	if err != nil {
		t.Fatalf("http.Get() error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	// Cancel the context to trigger graceful shutdown.
	cancel()

	select {
	case err := <-startErrCh:
		if err != nil {
			t.Fatalf("Start() error = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Start() did not return within 5s after shutdown")
	}
}

func TestStartInvalidAddr(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Addr = "127.0.0.1:99999" // invalid port
	srv := New(cfg, newTestHandler())

	err := srv.Start(context.Background())
	if err == nil {
		t.Fatal("Start() error = nil, want non-nil for invalid address")
	}
}

func TestShutdownWithoutStart(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.Addr = ":0"
	srv := New(cfg, newTestHandler())

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := srv.Shutdown(ctx)
	// Shutdown on a server that was never started should return nil.
	if err != nil {
		t.Fatalf("Shutdown() error = %v, want nil", err)
	}
}

func TestStartUpdatesAddr(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Addr = "127.0.0.1:0"
	srv := New(cfg, newTestHandler())

	if got := srv.Addr(); got != "127.0.0.1:0" {
		t.Fatalf("Addr() before start = %q, want %q", got, "127.0.0.1:0")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = srv.Start(ctx)
	}()

	boundAddr := waitForAddr(t, srv)
	if boundAddr == "127.0.0.1:0" || boundAddr == "" {
		t.Fatalf("Addr() after start = %q, want a real bound address", boundAddr)
	}

	cancel()
}

// waitForAddr polls srv.Addr() until it reflects a bound address (i.e. differs
// from the configured ":0" form) or times out after 2 seconds.
func waitForAddr(t *testing.T, srv *Server) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		addr := srv.Addr()
		// A bound address will have a real port, not ":0".
		if addr != "" && addr != "127.0.0.1:0" && addr != ":0" {
			return addr
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server did not bind within 2s")
	return ""
}

func TestServerWithRouter(t *testing.T) {
	t.Parallel()

	r := NewRouter()
	r.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "pong")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", http.NoBody)
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
	if got := rr.Body.String(); got != "pong" {
		t.Fatalf("body = %q, want %q", got, "pong")
	}
}
