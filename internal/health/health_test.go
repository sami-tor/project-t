package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/project-t/projectt/internal/constants"
)

// errChecker is a Checker that always returns the given error.
type errChecker struct {
	err error
}

func (e errChecker) Check(context.Context) error { return e.err }

// okChecker is a Checker that always returns nil.
type okChecker struct{}

func (okChecker) Check(context.Context) error { return nil }

func TestCheckLiveness(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", okChecker{})
	h.AddChecker("cache", errChecker{errors.New("down")})

	result := h.CheckLiveness(context.Background())
	if result.Status != constants.HealthStatusServing {
		t.Fatalf("Status = %q, want %q", result.Status, constants.HealthStatusServing)
	}
	if len(result.Checks) != 0 {
		t.Fatalf("Checks = %v, want empty (liveness has no per-check entries)", result.Checks)
	}
	if !result.IsHealthy() {
		t.Fatal("IsHealthy() = false, want true for SERVING")
	}
}

func TestCheckReadinessAllPass(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", okChecker{})
	h.AddChecker("cache", okChecker{})

	result := h.CheckReadiness(context.Background())
	if result.Status != constants.HealthStatusServing {
		t.Fatalf("Status = %q, want %q", result.Status, constants.HealthStatusServing)
	}
	if len(result.Checks) != 2 {
		t.Fatalf("len(Checks) = %d, want 2", len(result.Checks))
	}
	for name, cr := range result.Checks {
		if cr.Status != constants.HealthStatusServing {
			t.Fatalf("Checks[%s].Status = %q, want %q", name, cr.Status, constants.HealthStatusServing)
		}
		if cr.Error != "" {
			t.Fatalf("Checks[%s].Error = %q, want empty", name, cr.Error)
		}
	}
	if !result.IsHealthy() {
		t.Fatal("IsHealthy() = false, want true for SERVING")
	}
}

func TestCheckReadinessSomeFail(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", okChecker{})
	h.AddChecker("cache", errChecker{errors.New("cache down")})

	result := h.CheckReadiness(context.Background())
	if result.Status != constants.HealthStatusDegraded {
		t.Fatalf("Status = %q, want %q", result.Status, constants.HealthStatusDegraded)
	}
	if result.Checks["db"].Status != constants.HealthStatusServing {
		t.Fatalf("Checks[db].Status = %q, want %q", result.Checks["db"].Status, constants.HealthStatusServing)
	}
	if result.Checks["cache"].Status != constants.HealthStatusNotServing {
		t.Fatalf("Checks[cache].Status = %q, want %q", result.Checks["cache"].Status, constants.HealthStatusNotServing)
	}
	if result.Checks["cache"].Error != "cache down" {
		t.Fatalf("Checks[cache].Error = %q, want %q", result.Checks["cache"].Error, "cache down")
	}
	if !result.IsHealthy() {
		t.Fatal("IsHealthy() = false, want true for DEGRADED")
	}
}

func TestCheckReadinessAllFail(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", errChecker{errors.New("db down")})
	h.AddChecker("cache", errChecker{errors.New("cache down")})

	result := h.CheckReadiness(context.Background())
	if result.Status != constants.HealthStatusNotServing {
		t.Fatalf("Status = %q, want %q", result.Status, constants.HealthStatusNotServing)
	}
	for name, cr := range result.Checks {
		if cr.Status != constants.HealthStatusNotServing {
			t.Fatalf("Checks[%s].Status = %q, want %q", name, cr.Status, constants.HealthStatusNotServing)
		}
		if cr.Error == "" {
			t.Fatalf("Checks[%s].Error = empty, want non-empty", name)
		}
	}
	if result.IsHealthy() {
		t.Fatal("IsHealthy() = true, want false for NOT_SERVING")
	}
}

func TestCheckReadinessNoCheckers(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	result := h.CheckReadiness(context.Background())
	if result.Status != constants.HealthStatusServing {
		t.Fatalf("Status = %q, want %q (no deps = ready)", result.Status, constants.HealthStatusServing)
	}
	if len(result.Checks) != 0 {
		t.Fatalf("len(Checks) = %d, want 0", len(result.Checks))
	}
}

func TestAddCheckerReplacesExisting(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", errChecker{errors.New("down")})
	h.AddChecker("db", okChecker{})

	result := h.CheckReadiness(context.Background())
	if result.Status != constants.HealthStatusServing {
		t.Fatalf("Status = %q, want %q (replaced checker should pass)", result.Status, constants.HealthStatusServing)
	}
	if result.Checks["db"].Status != constants.HealthStatusServing {
		t.Fatalf("Checks[db].Status = %q, want %q", result.Checks["db"].Status, constants.HealthStatusServing)
	}
}

func TestCheckerFunc(t *testing.T) {
	t.Parallel()
	called := false
	f := CheckerFunc(func(ctx context.Context) error {
		called = true
		_ = ctx
		return nil
	})
	if err := f.Check(context.Background()); err != nil {
		t.Fatalf("Check() error = %v, want nil", err)
	}
	if !called {
		t.Fatal("CheckerFunc was not invoked")
	}
}

func TestIsHealthy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"serving is healthy", constants.HealthStatusServing, true},
		{"degraded is healthy", constants.HealthStatusDegraded, true},
		{"not serving is not healthy", constants.HealthStatusNotServing, false},
		{"unknown is not healthy", "UNKNOWN", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := Result{Status: tc.status}
			if got := r.IsHealthy(); got != tc.want {
				t.Fatalf("IsHealthy() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHandlerLiveness(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", errChecker{errors.New("down")})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", http.NoBody)
	Handler(h, false)(rr, req)

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d (liveness always 200)", got, http.StatusOK)
	}
	if ct := rr.Header().Get("Content-Type"); ct != constants.ContentTypeHealth {
		t.Fatalf("Content-Type = %q, want %q", ct, constants.ContentTypeHealth)
	}
	var result Result
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if result.Status != constants.HealthStatusServing {
		t.Fatalf("result.Status = %q, want %q", result.Status, constants.HealthStatusServing)
	}
}

func TestHandlerReadinessHealthy(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", okChecker{})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", http.NoBody)
	Handler(h, true)(rr, req)

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if ct := rr.Header().Get("Content-Type"); ct != constants.ContentTypeHealth {
		t.Fatalf("Content-Type = %q, want %q", ct, constants.ContentTypeHealth)
	}
	var result Result
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if result.Status != constants.HealthStatusServing {
		t.Fatalf("result.Status = %q, want %q", result.Status, constants.HealthStatusServing)
	}
}

func TestHandlerReadinessDegraded(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", okChecker{})
	h.AddChecker("cache", errChecker{errors.New("down")})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", http.NoBody)
	Handler(h, true)(rr, req)

	// DEGRADED is healthy, so 200.
	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d (degraded is healthy)", got, http.StatusOK)
	}
	var result Result
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if result.Status != constants.HealthStatusDegraded {
		t.Fatalf("result.Status = %q, want %q", result.Status, constants.HealthStatusDegraded)
	}
}

func TestHandlerReadinessNotServing(t *testing.T) {
	t.Parallel()
	h := NewHealth()
	h.AddChecker("db", errChecker{errors.New("down")})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/readyz", http.NoBody)
	Handler(h, true)(rr, req)

	if got := rr.Code; got != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", got, http.StatusServiceUnavailable)
	}
	var result Result
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if result.Status != constants.HealthStatusNotServing {
		t.Fatalf("result.Status = %q, want %q", result.Status, constants.HealthStatusNotServing)
	}
}
