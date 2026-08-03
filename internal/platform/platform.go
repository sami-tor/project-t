package platform

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/project-t/projectt/internal/config"
	"github.com/project-t/projectt/internal/constants"
	libctx "github.com/project-t/projectt/internal/context"
	"github.com/project-t/projectt/internal/health"
	httpserver "github.com/project-t/projectt/internal/http"
	"github.com/project-t/projectt/internal/logger"
	"github.com/project-t/projectt/internal/metrics"
	"github.com/project-t/projectt/internal/middleware"
	"github.com/project-t/projectt/internal/security"
	"github.com/project-t/projectt/internal/shutdown"
	"github.com/project-t/projectt/internal/telemetry"
	"github.com/project-t/projectt/internal/version"
)

// ServiceConfig holds the configuration needed to create a Service. It is
// populated by NewServiceConfig with defaults from the constants package and
// can be overridden by the caller before passing to New.
type ServiceConfig struct {
	// ServiceSlug is the short name of the service (e.g. "gateway").
	ServiceSlug string
	// HTTPAddr is the address the HTTP server listens on (e.g. ":8080").
	HTTPAddr string
	// LogLevel is the log level string ("DEBUG", "INFO", "WARN", "ERROR").
	LogLevel string
	// LogFormat is the log format ("json" or "text").
	LogFormat string
	// Environment is the deployment environment ("development",
	// "staging", "production").
	Environment string
	// OTLPEndpoint is the OpenTelemetry OTLP endpoint URL. When empty,
	// telemetry is not initialised and a no-op tracer is used.
	OTLPEndpoint string
}

// NewServiceConfig returns a ServiceConfig populated with defaults from the
// constants package for the given service slug. The HTTP address, log level,
// log format, and environment are set to their respective defaults.
func NewServiceConfig(serviceSlug string) ServiceConfig {
	return ServiceConfig{
		ServiceSlug:  serviceSlug,
		HTTPAddr:     constants.DefaultHTTPAddr,
		LogLevel:     constants.DefaultLogLevel,
		LogFormat:    constants.DefaultLogFormat,
		Environment:  constants.DefaultEnvironment,
		OTLPEndpoint: constants.DefaultOTLPEndpoint,
	}
}

// Service is the runtime container for a Project-T service. It holds the
// logger, metrics, telemetry, health, and shutdown manager that the service
// uses throughout its lifetime. After construction, it is safe for concurrent
// use.
type Service struct {
	// Config is the loaded runtime configuration.
	Config config.Config
	// ServiceConfig is the service-specific configuration used to create
	// this service.
	ServiceConfig ServiceConfig
	// Logger is the structured logger for the service.
	Logger *logger.Logger
	// Metrics is the Prometheus metric set for the service.
	Metrics *metrics.MetricSet
	// Catalogue is the standard metric catalogue registered with Metrics.
	Catalogue *metrics.Catalogue
	// Telemetry is the OpenTelemetry tracer provider for the service.
	Telemetry *telemetry.Provider
	// Health holds the health check registry for the service.
	Health *health.Health
	// ShutdownManager coordinates graceful shutdown of registered resources.
	ShutdownManager *shutdown.Manager
}

// New creates a Service from the given ServiceConfig. It initialises the
// logger, metric set, metric catalogue, telemetry, health registry, and
// shutdown manager. The returned Service is ready to have handlers registered
// and to be started via Start.
func New(cfg *ServiceConfig) (*Service, error) {
	if cfg.ServiceSlug == "" {
		return nil, fmt.Errorf("platform: ServiceSlug must not be empty")
	}

	log := logger.New(cfg.LogLevel, cfg.LogFormat, cfg.ServiceSlug)

	metricSet := metrics.NewMetricSet()
	catalogue := metrics.NewCatalogue(metricSet, cfg.ServiceSlug)

	healthRegistry := health.NewHealth()

	shutdownTimeout := time.Duration(constants.DefaultShutdownTimeoutSec) * time.Second
	shutdownManager := shutdown.NewManager(shutdownTimeout, log.Logger)

	// Initialise telemetry. If OTLPEndpoint is empty, Init returns a no-op
	// tracer, so this never fails in development.
	telemetryCfg := telemetry.NewConfig(cfg.ServiceSlug, cfg.OTLPEndpoint, cfg.Environment)
	telemetryProvider, err := telemetry.Init(context.Background(), telemetryCfg)
	if err != nil {
		return nil, fmt.Errorf("platform: failed to initialise telemetry: %w", err)
	}

	shutdownManager.AddFunc("telemetry", func(ctx context.Context) error {
		return telemetryProvider.Shutdown(ctx)
	})

	runtimeConfig := config.Config{
		HTTPAddr:     cfg.HTTPAddr,
		LogLevel:     cfg.LogLevel,
		LogFormat:    cfg.LogFormat,
		ServiceSlug:  cfg.ServiceSlug,
		Environment:  cfg.Environment,
		OTLPEndpoint: cfg.OTLPEndpoint,
	}

	svc := &Service{
		Config:          runtimeConfig,
		ServiceConfig:   *cfg,
		Logger:          log,
		Metrics:         metricSet,
		Catalogue:       catalogue,
		Telemetry:       telemetryProvider,
		Health:          healthRegistry,
		ShutdownManager: shutdownManager,
	}

	return svc, nil
}

// Router returns a new httpserver.Router for registering route handlers.
func (s *Service) Router() *httpserver.Router {
	return httpserver.NewRouter()
}

// MiddlewareChain wraps the given handler with the standard Project-T
// middleware chain (Recovery, RequestID, Logging, Metrics, SecurityHeaders,
// CORS) followed by any extra middlewares. The standard middleware is
// applied in order so that Recovery is the outermost wrapper.
//
// The Metrics middleware uses the service's pre-registered Catalogue metrics
// (HTTPRequestsTotal and HTTPRequestDurationSeconds) rather than creating
// new ones, avoiding duplicate-registration panics.
func (s *Service) MiddlewareChain(h http.Handler, extra ...middleware.Middleware) http.Handler {
	corsCfg := security.DefaultCORSConfig()
	securityHeaders := security.DefaultSecurityHeaders()

	standard := []middleware.Middleware{
		middleware.Recovery(s.Logger.Logger),
		middleware.RequestID(),
		middleware.Logging(s.Logger.Logger),
		s.catalogueMetrics(),
		middleware.SecurityHeaders(&securityHeaders),
		middleware.CORS(&corsCfg),
	}

	all := make([]middleware.Middleware, 0, len(standard)+len(extra))
	all = append(all, standard...)
	all = append(all, extra...)

	return middleware.Chain(h, all...)
}

// catalogueMetrics returns a Middleware that records HTTP metrics using the
// service's Catalogue. It uses the pre-registered HTTPRequestsTotal counter
// and HTTPRequestDurationSeconds histogram, labelled with the service slug
// and tenant ID from the request context.
func (s *Service) catalogueMetrics() middleware.Middleware {
	serviceSlug := s.ServiceConfig.ServiceSlug
	counter := s.Catalogue.HTTPRequestsTotal
	histogram := s.Catalogue.HTTPRequestDurationSeconds

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			duration := time.Since(start).Seconds()
			tenantID := libctx.TenantID(r.Context())

			counter.WithLabelValues(r.Method, r.URL.Path, strconv.Itoa(rec.status), serviceSlug, tenantID).Inc()
			histogram.WithLabelValues(r.Method, r.URL.Path, serviceSlug, tenantID).Observe(duration)
		})
	}
}

// statusRecorder wraps http.ResponseWriter to capture the status code written
// by downstream handlers. It is used by the catalogueMetrics middleware.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader captures the status code and delegates to the embedded
// ResponseWriter.
func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// RegisterHealthChecks registers the /healthz (liveness), /readyz
// (readiness), and /version endpoints on the given router. The health
// endpoints use the service's Health registry; the version endpoint reports
// build information from the version package.
func (s *Service) RegisterHealthChecks(router *httpserver.Router) {
	router.Get(constants.PathHealthz, health.Handler(s.Health, false))
	router.Get(constants.PathReadyz, health.Handler(s.Health, true))
	router.Get(constants.PathVersion, versionHandler)
}

// versionHandler writes the build information as JSON.
func versionHandler(w http.ResponseWriter, _ *http.Request) {
	info := version.Get()
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeJSONUTF8)
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, `{"version":%q,"commit":%q,"build_time":%q,"go_version":%q,"service":%q}`,
		info.Version, info.Commit, info.BuildTime, info.GoVersion, info.Service)
}

// Start creates an httpserver.Server from the service's HTTP configuration,
// wraps the handler with the standard middleware chain, and starts serving.
// It blocks until ctx is cancelled or a termination signal is received, then
// initiates graceful shutdown via the service's ShutdownManager.
func (s *Service) Start(ctx context.Context, handler http.Handler) error {
	wrapped := s.MiddlewareChain(handler)

	serverCfg := httpserver.DefaultConfig()
	serverCfg.Addr = s.ServiceConfig.HTTPAddr
	server := httpserver.New(serverCfg, wrapped)

	// Register the HTTP server for graceful shutdown.
	s.ShutdownManager.AddFunc("http-server", func(shutdownCtx context.Context) error {
		return server.Shutdown(shutdownCtx)
	})

	s.Logger.Info("starting service", "addr", s.ServiceConfig.HTTPAddr, "service", s.ServiceConfig.ServiceSlug)

	return shutdown.Run(ctx, s.ShutdownManager, func(runCtx context.Context) error {
		return server.Start(runCtx)
	})
}

// Close shuts down all registered resources via the ShutdownManager. It
// should be called when the service is no longer needed (e.g. after Start
// returns). The context controls the shutdown timeout.
func (s *Service) Close(ctx context.Context) error {
	return s.ShutdownManager.Shutdown(ctx)
}

// Run is the top-level entry point that a service's main function calls. It
// loads configuration from the environment, creates a Service, invokes
// handlerFactory to obtain the HTTP handler, and starts the service. When
// the service stops (via context cancellation or signal), it ensures
// graceful shutdown.
func Run(serviceSlug string, handlerFactory func(*Service) http.Handler) error {
	cfg := config.Load()
	if serviceSlug == "" {
		serviceSlug = cfg.ServiceSlug
	}

	svcConfig := NewServiceConfig(serviceSlug)
	svcConfig.HTTPAddr = cfg.HTTPAddr
	svcConfig.LogLevel = cfg.LogLevel
	svcConfig.LogFormat = cfg.LogFormat
	svcConfig.Environment = cfg.Environment
	svcConfig.OTLPEndpoint = cfg.OTLPEndpoint

	svc, err := New(&svcConfig)
	if err != nil {
		return fmt.Errorf("platform: failed to create service: %w", err)
	}

	handler := handlerFactory(svc)

	ctx := context.Background()
	if err := svc.Start(ctx, handler); err != nil {
		return fmt.Errorf("platform: service error: %w", err)
	}

	return nil
}
