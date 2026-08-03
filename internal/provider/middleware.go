package provider

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/project-t/projectt/internal/backoff"
	"github.com/project-t/projectt/internal/circuitbreaker"
	liberrors "github.com/project-t/projectt/internal/errors"
	"github.com/project-t/projectt/internal/ratelimit"
	"github.com/project-t/projectt/internal/retry"
	ptime "github.com/project-t/projectt/internal/time"
)

// Middleware is a function that wraps a Provider, returning a new Provider
// with additional cross-cutting behavior (rate limiting, circuit breaking,
// retries, logging, etc.). Middlewares are composable via Compose.
type Middleware func(Provider) Provider

// ProviderError is an error returned by a provider that carries an HTTP-style
// status code. It is used by the retry middleware to decide whether an error
// is retryable (5xx, 429) or permanent (4xx other than 429).
type ProviderError struct {
	ProviderID string
	StatusCode int
	Message    string
	Cause      error
}

// Error returns a formatted error string.
func (e *ProviderError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("provider %s: status %d: %s: %v", e.ProviderID, e.StatusCode, e.Message, e.Cause)
	}
	return fmt.Sprintf("provider %s: status %d: %s", e.ProviderID, e.StatusCode, e.Message)
}

// Unwrap returns the wrapped cause.
func (e *ProviderError) Unwrap() error {
	return e.Cause
}

// NewProviderError creates a ProviderError with the given fields.
func NewProviderError(providerID string, statusCode int, message string, cause error) *ProviderError {
	return &ProviderError{
		ProviderID: providerID,
		StatusCode: statusCode,
		Message:    message,
		Cause:      cause,
	}
}

// IsRetryableError reports whether err represents a transient failure that is
// eligible for retry: HTTP 5xx, HTTP 429 (too many requests), timeouts, and
// temporary network errors. Permanent errors (4xx other than 429) and nil
// errors are not retryable.
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Context deadline / cancellation: retryable only if it is a deadline
	// (timeout), not a manual cancellation.
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	// ProviderError: inspect the status code.
	var pe *ProviderError
	if errors.As(err, &pe) {
		if pe.StatusCode == 429 || pe.StatusCode >= 500 {
			return true
		}
		return false
	}

	// Typed errors with known transient codes.
	if liberrors.IsCode(err, liberrors.CodeRateLimited) ||
		liberrors.IsCode(err, liberrors.CodeServiceUnavailable) ||
		liberrors.IsCode(err, liberrors.CodeTimeout) ||
		liberrors.IsCode(err, liberrors.CodeProviderError) {
		return true
	}

	// Temporary network errors.
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}

	return false
}

// RateLimitMiddleware wraps a provider with a token-bucket rate limiter. The
// limiter is keyed by the provider ID so that each provider has its own
// bucket. Requests that exceed the rate are rejected with a rate-limited
// error.
func RateLimitMiddleware(rps, burst int) Middleware {
	limiter := ratelimit.NewTokenBucket(
		ratelimit.NewRate(float64(rps), burst),
		ptime.SystemClock{},
	)
	return func(next Provider) Provider {
		return &rateLimitWrapper{
			next:    next,
			limiter: limiter,
		}
	}
}

// rateLimitWrapper is a Provider that enforces a token-bucket rate limit.
type rateLimitWrapper struct {
	next    Provider
	limiter ratelimit.Limiter
}

// Capabilities returns the wrapped provider capabilities.
func (w *rateLimitWrapper) Capabilities() Capabilities {
	return w.next.Capabilities()
}

// Query checks the rate limiter before delegating to the wrapped provider.
func (w *rateLimitWrapper) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	id := w.next.Capabilities().ID
	allowed, err := w.limiter.Allow(ctx, id)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, liberrors.New(liberrors.CodeRateLimited, fmt.Sprintf("rate limit exceeded for provider %q", id))
	}
	return w.next.Query(ctx, req)
}

// Health delegates to the wrapped provider without rate limiting.
func (w *rateLimitWrapper) Health(ctx context.Context) (*HealthStatus, error) {
	return w.next.Health(ctx)
}

// Shutdown delegates to the wrapped provider.
func (w *rateLimitWrapper) Shutdown(ctx context.Context) error {
	return w.next.Shutdown(ctx)
}

// Compile-time interface check.
var _ Provider = (*rateLimitWrapper)(nil)

// CircuitBreakerMiddleware wraps a provider with a circuit breaker. After
// maxFailures consecutive failures the circuit opens and fast-fails
// subsequent requests. After cooldown the circuit enters a half-open state
// in which a limited number of trial requests are permitted; success closes
// the circuit while failure re-opens it.
func CircuitBreakerMiddleware(maxFailures uint32, cooldown time.Duration) Middleware {
	return func(next Provider) Provider {
		cb := circuitbreaker.New(next.Capabilities().ID, circuitbreaker.Config{
			MaxRequests: maxFailures,
			Interval:    0, // never rotate closed counters automatically
			Timeout:     cooldown,
		})
		return &circuitBreakerWrapper{
			next: next,
			cb:   cb,
		}
	}
}

// circuitBreakerWrapper is a Provider guarded by a circuit breaker.
type circuitBreakerWrapper struct {
	next Provider
	cb   *circuitbreaker.CircuitBreaker
}

// Capabilities returns the wrapped provider capabilities.
func (w *circuitBreakerWrapper) Capabilities() Capabilities {
	return w.next.Capabilities()
}

// Query executes the request through the circuit breaker.
func (w *circuitBreakerWrapper) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	var resp *QueryResponse
	err := w.cb.Execute(ctx, func(ctx context.Context) error {
		r, e := w.next.Query(ctx, req)
		resp = r
		return e
	})
	return resp, err
}

// Health delegates to the wrapped provider without circuit-breaker protection.
func (w *circuitBreakerWrapper) Health(ctx context.Context) (*HealthStatus, error) {
	return w.next.Health(ctx)
}

// Shutdown delegates to the wrapped provider.
func (w *circuitBreakerWrapper) Shutdown(ctx context.Context) error {
	return w.next.Shutdown(ctx)
}

// Compile-time interface check.
var _ Provider = (*circuitBreakerWrapper)(nil)

// RetryMiddleware wraps a provider with retry logic using exponential backoff
// and jitter. It retries up to maxRetries times (in addition to the initial
// attempt) for transient errors: HTTP 5xx, 429, timeouts, and temporary
// network errors. The initial backoff is initialBackoff, growing by a factor
// of 2 up to maxBackoff, with ±20% jitter applied to each delay.
func RetryMiddleware(maxRetries int, initialBackoff, maxBackoff time.Duration) Middleware {
	return func(next Provider) Provider {
		return &retryWrapper{
			next:         next,
			maxAttempts:  maxRetries + 1,
			initialDelay: initialBackoff,
			maxDelay:     maxBackoff,
		}
	}
}

// retryWrapper is a Provider that retries transient failures.
type retryWrapper struct {
	next         Provider
	maxAttempts  int
	initialDelay time.Duration
	maxDelay     time.Duration
}

// Capabilities returns the wrapped provider capabilities.
func (w *retryWrapper) Capabilities() Capabilities {
	return w.next.Capabilities()
}

// Query delegates to the wrapped provider, retrying on transient errors. A
// fresh backoff strategy is created per call so that concurrent Query calls do
// not share mutable strategy state.
func (w *retryWrapper) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	cfg := retry.Config{
		MaxAttempts: w.maxAttempts,
		Strategy: &jitteredStrategy{
			inner: backoff.NewExponential(w.initialDelay, w.maxDelay, 2.0),
			ratio: 0.2,
		},
		RetryIf: IsRetryableError,
	}
	var resp *QueryResponse
	err := retry.Do(ctx, cfg, func(ctx context.Context) error {
		r, e := w.next.Query(ctx, req)
		resp = r
		return e
	})
	return resp, err
}

// Health delegates to the wrapped provider without retry.
func (w *retryWrapper) Health(ctx context.Context) (*HealthStatus, error) {
	return w.next.Health(ctx)
}

// Shutdown delegates to the wrapped provider.
func (w *retryWrapper) Shutdown(ctx context.Context) error {
	return w.next.Shutdown(ctx)
}

// Compile-time interface check.
var _ Provider = (*retryWrapper)(nil)

// jitteredStrategy wraps a backoff.Strategy and applies ±ratio jitter to each
// delay returned by Next. It is not safe for concurrent use; callers should
// create one per goroutine (as retryWrapper does per Query call).
type jitteredStrategy struct {
	inner backoff.Strategy
	ratio float64
}

// Next returns the inner strategy next delay adjusted by jitter.
func (j *jitteredStrategy) Next() time.Duration {
	return backoff.WithJitter(j.inner.Next(), j.ratio)
}

// Reset resets the inner strategy to its initial state.
func (j *jitteredStrategy) Reset() {
	j.inner.Reset()
}

// Compile-time interface check.
var _ backoff.Strategy = (*jitteredStrategy)(nil)

// LoggingMiddleware wraps a provider with structured query logging using the
// provided slog.Logger. Each Query call logs the provider ID, IOC type, IOC
// value, and outcome (success or error) with the elapsed duration.
func LoggingMiddleware(logger *slog.Logger) Middleware {
	return func(next Provider) Provider {
		return &loggingWrapper{
			next:   next,
			logger: logger,
		}
	}
}

// loggingWrapper is a Provider that logs each Query call.
type loggingWrapper struct {
	next   Provider
	logger *slog.Logger
}

// Capabilities returns the wrapped provider capabilities.
func (w *loggingWrapper) Capabilities() Capabilities {
	return w.next.Capabilities()
}

// Query logs the request and outcome, then returns the wrapped provider
// response.
func (w *loggingWrapper) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	id := w.next.Capabilities().ID
	start := time.Now()
	resp, err := w.next.Query(ctx, req)
	elapsed := time.Since(start)

	attrs := []any{
		slog.String("provider_id", id),
		slog.String("ioc_type", string(req.IOCType)),
		slog.String("ioc_value", req.IOCValue),
		slog.Duration("elapsed", elapsed),
	}

	if err != nil {
		w.logger.ErrorContext(ctx, "provider query failed", append(attrs, slog.Any("error", err))...)
	} else {
		evidenceCount := 0
		if resp != nil {
			evidenceCount = len(resp.Evidence)
		}
		attrs = append(attrs, slog.Int("evidence_count", evidenceCount))
		w.logger.InfoContext(ctx, "provider query succeeded", attrs...)
	}

	return resp, err
}

// Health delegates to the wrapped provider without logging.
func (w *loggingWrapper) Health(ctx context.Context) (*HealthStatus, error) {
	return w.next.Health(ctx)
}

// Shutdown delegates to the wrapped provider.
func (w *loggingWrapper) Shutdown(ctx context.Context) error {
	return w.next.Shutdown(ctx)
}

// Compile-time interface check.
var _ Provider = (*loggingWrapper)(nil)

// Compose chains middlewares so that the first middleware in the list is the
// outermost wrapper. Given middlewares [A, B, C] and a base provider P, the
// result is A(B(C(P))). A nil or empty middleware list returns the provider
// unchanged.
func Compose(middlewares ...Middleware) Middleware {
	return func(p Provider) Provider {
		// Apply in reverse so the first middleware ends up outermost.
		for i := len(middlewares) - 1; i >= 0; i-- {
			if middlewares[i] != nil {
				p = middlewares[i](p)
			}
		}
		return p
	}
}
