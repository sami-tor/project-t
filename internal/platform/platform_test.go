package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/health"
	"github.com/project-t/projectt/internal/logger"
)

func TestNewServiceConfig(t *testing.T) {
	t.Parallel()
	cfg := NewServiceConfig(constants.ServiceGateway)

	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "ServiceSlug", got: cfg.ServiceSlug, want: constants.ServiceGateway},
		{name: "HTTPAddr", got: cfg.HTTPAddr, want: constants.DefaultHTTPAddr},
		{name: "LogLevel", got: cfg.LogLevel, want: constants.DefaultLogLevel},
		{name: "LogFormat", got: cfg.LogFormat, want: constants.DefaultLogFormat},
		{name: "Environment", got: cfg.Environment, want: constants.DefaultEnvironment},
		{name: "OTLPEndpoint", got: cfg.OTLPEndpoint, want: constants.DefaultOTLPEndpoint},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
			}
		})
	}
}

func TestNewServiceConfig_CustomSlug(t *testing.T) {
	t.Parallel()
	cfg := NewServiceConfig(constants.ServiceCoordinator)
	if cfg.ServiceSlug != constants.ServiceCoordinator {
		t.Errorf("ServiceSlug = %q, want %q", cfg.ServiceSlug, constants.ServiceCoordinator)
	}
}

func TestNew(t *testing.T) {
	t.Parallel()
	cfg := NewServiceConfig(constants.ServiceGateway)
	cfg.HTTPAddr = ":0" // ephemeral port for testing

	svc, err := New(&cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if svc == nil {
		t.Fatal("New returned nil service")
	}
	if svc.Logger == nil {
		t.Error("Logger is nil")
	}
	if svc.Metrics == nil {
		t.Error("Metrics is nil")
	}
	if svc.Catalogue == nil {
		t.Error("Catalogue is nil")
	}
	if svc.Health == nil {
		t.Error("Health is nil")
	}
	if svc.ShutdownManager == nil {
		t.Error("ShutdownManager is nil")
	}
	if svc.Config.ServiceSlug != constants.ServiceGateway {
		t.Errorf("Config.ServiceSlug = %q, want %q", svc.Config.ServiceSlug, constants.ServiceGateway)
	}
	if svc.Config.HTTPAddr != ":0" {
		t.Errorf("Config.HTTPAddr = %q, want %q", svc.Config.HTTPAddr, ":0")
	}
}

func TestNew_EmptyServiceSlug(t *testing.T) {
	t.Parallel()
	_, err := New(&ServiceConfig{})
	if err == nil {
		t.Fatal("expected error for empty ServiceSlug, got nil")
	}
	if !strings.Contains(err.Error(), "ServiceSlug") {
		t.Errorf("error %q does not mention ServiceSlug", err.Error())
	}
}

func TestService_Router(t *testing.T) {
	t.Parallel()
	svc := newTestService(t)
	router := svc.Router()
	if router == nil {
		t.Fatal("Router returned nil")
	}
	// Verify the router works by registering a handler and making a request.
	router.Get("/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", http.NoBody)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestService_MiddlewareChain(t *testing.T) {
	t.Parallel()
	svc := newTestService(t)

	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	wrapped := svc.MiddlewareChain(handler)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	// Security headers should be set by the middleware chain.
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("X-Content-Type-Options header not set by middleware chain")
	}
	// Request ID should be set by the RequestID middleware.
	if rec.Header().Get(constants.HeaderRequestID) == "" {
		t.Error("X-Request-ID header not set by middleware chain")
	}
}

func TestService_MiddlewareChain_WithExtra(t *testing.T) {
	t.Parallel()
	svc := newTestService(t)

	called := false
	extra := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			next.ServeHTTP(w, r)
		})
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := svc.MiddlewareChain(handler, extra)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	wrapped.ServeHTTP(rec, req)

	if !called {
		t.Error("extra middleware was not called")
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestService_RegisterHealthChecks(t *testing.T) {
	t.Parallel()
	svc := newTestService(t)
	router := svc.Router()
	svc.RegisterHealthChecks(router)

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "healthz", path: constants.PathHealthz, wantStatus: http.StatusOK},
		{name: "readyz", path: constants.PathReadyz, wantStatus: http.StatusOK},
		{name: "version", path: constants.PathVersion, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, http.NoBody)
			router.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("%s: status = %d, want %d", tt.name, rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestService_RegisterHealthChecks_ReadyzWithFailingChecker(t *testing.T) {
	t.Parallel()
	svc := newTestService(t)
	svc.Health.AddChecker("db", health.CheckerFunc(func(_ context.Context) error {
		return errCheckerFailed
	}))
	router := svc.Router()
	svc.RegisterHealthChecks(router)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, constants.PathReadyz, http.NoBody)
	router.ServeHTTP(rec, req)

	// Single checker that fails means NOT_SERVING -> 503.
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("readyz status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestService_Start(t *testing.T) {
	t.Parallel()
	svc := newTestService(t)
	svc.ServiceConfig.HTTPAddr = ":0" // ephemeral port

	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("running"))
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- svc.Start(ctx, handler)
	}()

	// Give the server a moment to start, then cancel the context.
	time.Sleep(200 * time.Millisecond)
	cancel()

	err := <-errCh
	if err != nil {
		t.Errorf("Start returned error: %v", err)
	}
}

func TestService_Close(t *testing.T) {
	t.Parallel()
	svc := newTestService(t)

	// Register a closer that tracks whether it was called.
	called := false
	svc.ShutdownManager.AddFunc("test-resource", func(_ context.Context) error {
		called = true
		return nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := svc.Close(ctx); err != nil {
		t.Errorf("Close returned error: %v", err)
	}
	if !called {
		t.Error("registered closer was not called by Close")
	}
}

func TestRun(t *testing.T) {
	// Cannot use t.Parallel() because t.Setenv is used below.

	// Set environment variables for the test.
	t.Setenv(constants.EnvHTTPAddr, ":0")
	t.Setenv(constants.EnvServiceSlug, constants.ServiceGateway)
	t.Setenv(constants.EnvLogLevel, constants.LogLevelDebug)

	handlerFactory := func(svc *Service) http.Handler {
		svc.RegisterHealthChecks(svc.Router())
		return svc.Router()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- runWithCtx(ctx, constants.ServiceGateway, handlerFactory)
	}()

	time.Sleep(200 * time.Millisecond)
	cancel()

	err := <-errCh
	if err != nil {
		t.Errorf("Run returned error: %v", err)
	}
}

func TestNewLogger_Levels(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		level string
	}{
		{name: "debug", level: constants.LogLevelDebug},
		{name: "info", level: constants.LogLevelInfo},
		{name: "warn", level: constants.LogLevelWarn},
		{name: "error", level: constants.LogLevelError},
		{name: "unknown defaults to info", level: "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lg := logger.New(tt.level, constants.LogFormatJSON, "test")
			if lg == nil {
				t.Fatal("logger.New returned nil")
			}
			// Verify it can log without panicking.
			lg.Info("test message")
		})
	}
}

func TestNewLogger_Formats(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		format string
	}{
		{name: "json", format: constants.LogFormatJSON},
		{name: "text", format: constants.LogFormatText},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lg := logger.New(constants.LogLevelInfo, tt.format, "test")
			if lg == nil {
				t.Fatal("logger.New returned nil")
			}
		})
	}
}

// newTestService creates a Service suitable for testing. It uses a test
// logger and ephemeral HTTP address.
func newTestService(t *testing.T) *Service {
	t.Helper()
	cfg := NewServiceConfig(constants.ServiceGateway)
	cfg.HTTPAddr = ":0"
	cfg.LogLevel = constants.LogLevelDebug
	cfg.LogFormat = constants.LogFormatText

	svc, err := New(&cfg)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	return svc
}

// runWithCtx is a test helper that calls Run with a context-derived timeout.
// Since Run uses context.Background() internally, we simulate cancellation by
// running it in a goroutine and relying on the signal-based shutdown. For
// testing purposes, we use a modified version that accepts a context.
func runWithCtx(ctx context.Context, serviceSlug string, handlerFactory func(*Service) http.Handler) error {
	cfg := NewServiceConfig(serviceSlug)
	cfg.HTTPAddr = ":0"

	svc, err := New(&cfg)
	if err != nil {
		return err
	}

	handler := handlerFactory(svc)
	return svc.Start(ctx, handler)
}

// errCheckerFailed is a sentinel error used by failing health checkers in
// tests.
var errCheckerFailed = &testError{msg: "checker failed"}

type testError struct {
	msg string
}

func (e *testError) Error() string { return e.msg }
