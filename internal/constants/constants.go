// Package constants defines shared constants used across all Project-T
// services. These include service names, environment variable names, HTTP
// header names, default timeouts, and API version strings.
//
// Architecture: this is a Layer 0 leaf package with no internal dependencies.
// It must not import any other internal package.
package constants

// Service names (slugs used in logs, metrics, and service discovery).
const (
	ServiceGateway     = "gateway"
	ServiceCoordinator = "coordinator"
	ServiceSearch      = "search"
	ServiceAdmin       = "admin"
	ServiceWorker      = "worker"
	ServiceAIGateway   = "ai-gateway"
	ServiceScheduler   = "scheduler"
	ServiceBFF         = "bff"
)

// ServicePrefix is the prefix for all Project-T service names.
const ServicePrefix = "projectt"

// Environment variable names (12-factor configuration).
const (
	EnvHTTPAddr     = "HTTP_ADDR"
	EnvLogLevel     = "LOG_LEVEL"
	EnvLogFormat    = "LOG_FORMAT"
	EnvServiceSlug  = "SERVICE_SLUG"
	EnvConfigFile   = "CONFIG_FILE"
	EnvOTLPEndpoint = "OTEL_EXPORTER_OTLP_ENDPOINT"
	EnvRedisURL     = "REDIS_URL"
	EnvDatabaseURL  = "DATABASE_URL"
	EnvNATSURL      = "NATS_URL"
	EnvJaegerURL    = "JAEGER_URL"
	EnvEnvironment  = "ENVIRONMENT"
	EnvTenantID     = "TENANT_ID"
)

// HTTP header names (including custom and standard).
const (
	HeaderRequestID     = "X-Request-ID"
	HeaderTraceID       = "X-Trace-ID"
	HeaderTenantID      = "X-Tenant-ID"
	HeaderUserID        = "X-User-ID"
	HeaderAPIKey        = "X-API-Key" //nolint:gosec // G101: header name, not a credential
	HeaderAuthorization = "Authorization"
	HeaderContentType   = "Content-Type"
	HeaderAccept        = "Accept"
	HeaderOrigin        = "Origin"
	HeaderRateLimit     = "X-RateLimit-Limit"
	HeaderRateRemaining = "X-RateLimit-Remaining"
	HeaderRateReset     = "X-RateLimit-Reset"
	HeaderRetryAfter    = "Retry-After"
	HeaderCorrelationID = "X-Correlation-ID"
)

// Content types.
const (
	ContentTypeJSON     = "application/json"
	ContentTypeJSONUTF8 = "application/json; charset=utf-8"
	ContentTypeText     = "text/plain; charset=utf-8"
	ContentTypeHealth   = "application/health+json"
)

// API versioning.
const (
	APIVersionV1 = "v1"
	APIPrefix    = "/api/v1"
)

// Default timeouts (in seconds, converted to time.Duration at use site).
const (
	DefaultReadHeaderTimeoutSec  = 5
	DefaultReadTimeoutSec        = 30
	DefaultWriteTimeoutSec       = 30
	DefaultIdleTimeoutSec        = 120
	DefaultShutdownTimeoutSec    = 10
	DefaultRequestTimeoutSec     = 30
	DefaultProviderTimeoutSec    = 15
	DefaultDBQueryTimeoutSec     = 10
	DefaultCacheTTLSec           = 300
	DefaultRateLimitRefillPerSec = 10
	DefaultRateLimitBurst        = 20
)

// Default ports.
const (
	DefaultHTTPPort    = 8080
	DefaultHTTPSPort   = 8443
	DefaultMetricsPort = 9090
)

// Request size limits (in bytes).
const (
	DefaultMaxRequestBodyBytes = 1 << 20  // 1 MB
	DefaultMaxBulkBodyBytes    = 10 << 20 // 10 MB
	DefaultMaxHeaderBytes      = 1 << 16  // 64 KB
)

// Health status values (mirrors proto HealthStatus enum).
const (
	HealthStatusServing    = "SERVING"
	HealthStatusNotServing = "NOT_SERVING"
	HealthStatusDegraded   = "DEGRADED"
)

// Health endpoint paths.
const (
	PathHealthz = "/healthz"
	PathReadyz  = "/readyz"
	PathVersion = "/version"
)

// Metric namespace and subsystem names.
const (
	MetricNamespace = "projectt"
)

// Log level strings.
const (
	LogLevelDebug = "DEBUG"
	LogLevelInfo  = "INFO"
	LogLevelWarn  = "WARN"
	LogLevelError = "ERROR"
)

// Log format strings.
const (
	LogFormatJSON = "json"
	LogFormatText = "text"
)

// Environment names.
const (
	EnvDevelopment = "development"
	EnvStaging     = "staging"
	EnvProduction  = "production"
)

// Default configuration values applied by the config loader when the
// corresponding environment variable is unset.
const (
	DefaultHTTPAddr     = ":8080"
	DefaultLogLevel     = LogLevelInfo
	DefaultLogFormat    = LogFormatJSON
	DefaultServiceSlug  = ServiceGateway
	DefaultEnvironment  = EnvDevelopment
	DefaultOTLPEndpoint = ""
	DefaultRedisURL     = ""
	DefaultDatabaseURL  = ""
	DefaultNATSURL      = ""
	DefaultTenantID     = ""
)

// Authentication: JWT algorithms.
const (
	JWTAlgHS256 = "HS256"
	JWTAlgRS256 = "RS256"
)

// Authentication: OIDC environment variables and defaults.
const (
	EnvOIDCIssuer       = "OIDC_ISSUER"
	EnvOIDCClientID     = "OIDC_CLIENT_ID"
	EnvOIDCClientSecret = "OIDC_CLIENT_SECRET" //nolint:gosec // G101: env var name, not a credential
	EnvOIDCRedirectURL  = "OIDC_REDIRECT_URL"  //nolint:gosec // G101: env var name, not a credential
	EnvJWKSCacheTTLSec  = "JWKS_CACHE_TTL_SEC"
	EnvOPAURL           = "OPA_URL"
)

// DefaultJWKSCacheTTLSec is the default JWKS cache TTL in seconds (15 minutes).
const DefaultJWKSCacheTTLSec = 900

// DefaultOPAURL is the default OPA sidecar URL.
const DefaultOPAURL = "http://localhost:8181"

// BearerPrefix is the Bearer token prefix for Authorization headers.
const BearerPrefix = "Bearer "

// APIKeyPrefix is the prefix for Project-T API keys.
const APIKeyPrefix = "pt_key_"

// RBAC permission constants per docs §13.2.
const (
	PermissionIOCRead        = "ioc:read"
	PermissionIOCEnrich      = "ioc:enrich"
	PermissionProviderManage = "provider:manage"
	PermissionAgentManage    = "agent:manage"
	PermissionPolicyManage   = "policy:manage"
	PermissionAuditRead      = "audit:read"
	PermissionAdminAll       = "admin:*"
	PermissionExport         = "export"
)

// AuthMethod describes how a request was authenticated.
const (
	AuthMethodJWT    = "jwt"
	AuthMethodAPIKey = "api_key"
	AuthMethodOAuth2 = "oauth2"
	AuthMethodmTLS   = "mtls"
)
