// Package health provides a health check system for Project-T services. It
// distinguishes liveness (is the process up?) from readiness (are all
// dependencies available?) and exposes an HTTP handler that reports the
// result as JSON.
//
// Liveness always returns SERVING when the process can handle the request.
// Readiness runs all registered checkers: if all pass the status is SERVING,
// if some fail it is DEGRADED, and if all fail it is NOT_SERVING.
package health

import (
	"context"
	"net/http"
	"sync"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/json"
)

// Checker is a named health check that returns nil when the dependency it
// probes is healthy and a non-nil error otherwise.
type Checker interface {
	Check(ctx context.Context) error
}

// CheckerFunc is a function adapter for the Checker interface.
type CheckerFunc func(ctx context.Context) error

// Check calls the underlying function, satisfying the Checker interface.
func (f CheckerFunc) Check(ctx context.Context) error {
	return f(ctx)
}

// Health holds a set of named checkers used to compute readiness. It is safe
// for concurrent use: checkers are added before serving traffic and read
// during readiness checks.
type Health struct {
	mu       sync.RWMutex
	checkers map[string]Checker
}

// NewHealth creates an empty Health with no checkers.
func NewHealth() *Health {
	return &Health{
		checkers: make(map[string]Checker),
	}
}

// AddChecker registers a named checker. If a checker with the same name
// already exists it is replaced.
func (h *Health) AddChecker(name string, c Checker) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checkers[name] = c
}

// CheckLiveness reports whether the process is alive. It always returns
// SERVING because the ability to execute this function proves the process is
// up. The returned Result has no per-check entries.
func (h *Health) CheckLiveness(ctx context.Context) Result {
	_ = ctx // liveness does not run checkers; ctx is accepted for interface symmetry
	return Result{
		Status: constants.HealthStatusServing,
		Checks: map[string]CheckResult{},
	}
}

// CheckReadiness runs all registered checkers and aggregates their results.
// If all checkers pass, the status is SERVING. If some (but not all) fail,
// the status is DEGRADED. If all fail (or there are no checkers and the
// service should not be considered ready), the status is NOT_SERVING.
//
// A Health with no registered checkers returns SERVING, on the assumption
// that a service with no external dependencies is always ready.
func (h *Health) CheckReadiness(ctx context.Context) Result {
	h.mu.RLock()
	defer h.mu.RUnlock()

	checks := make(map[string]CheckResult, len(h.checkers))
	passed := 0
	failed := 0

	for name, c := range h.checkers {
		err := c.Check(ctx)
		if err == nil {
			checks[name] = CheckResult{Status: constants.HealthStatusServing}
			passed++
		} else {
			checks[name] = CheckResult{
				Status: constants.HealthStatusNotServing,
				Error:  err.Error(),
			}
			failed++
		}
	}

	status := computeReadinessStatus(len(h.checkers), passed, failed)
	return Result{
		Status: status,
		Checks: checks,
	}
}

// computeReadinessStatus determines the overall readiness status from the
// counts of total, passed, and failed checkers.
func computeReadinessStatus(total, passed, failed int) string {
	switch {
	case total == 0:
		return constants.HealthStatusServing
	case failed == 0:
		return constants.HealthStatusServing
	case passed == 0:
		return constants.HealthStatusNotServing
	default:
		return constants.HealthStatusDegraded
	}
}

// Result is the outcome of a health check. Status is one of the
// constants.HealthStatus* values. Checks maps each checker name to its
// individual result.
type Result struct {
	Status string                 `json:"status"`
	Checks map[string]CheckResult `json:"checks"`
}

// CheckResult is the outcome of a single named checker.
type CheckResult struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// IsHealthy reports whether the result indicates a healthy state. SERVING and
// DEGRADED are considered healthy; NOT_SERVING is not.
func (r Result) IsHealthy() bool {
	return r.Status == constants.HealthStatusServing || r.Status == constants.HealthStatusDegraded
}

// Handler returns an http.HandlerFunc that reports health. When readiness is
// true, the handler runs all registered checkers (CheckReadiness); otherwise
// it reports liveness (CheckLiveness). The response is written as JSON with
// the application/health+json content type. The HTTP status is 200 when the
// result is healthy and 503 when it is not.
func Handler(h *Health, readiness bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var result Result
		if readiness {
			result = h.CheckReadiness(r.Context())
		} else {
			result = h.CheckLiveness(r.Context())
		}

		body, err := json.Encode(result)
		if err != nil {
			w.Header().Set(constants.HeaderContentType, constants.ContentTypeText)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("health: failed to encode response"))
			return
		}

		status := http.StatusOK
		if !result.IsHealthy() {
			status = http.StatusServiceUnavailable
		}
		w.Header().Set(constants.HeaderContentType, constants.ContentTypeHealth)
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}
}

// Compile-time interface checks.
var _ Checker = CheckerFunc(nil)
