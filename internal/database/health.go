package database

import (
	"context"

	"github.com/project-t/projectt/internal/health"
)

// HealthChecker probes a database connection by calling Ping. It implements
// the health.Checker interface so it can be registered with a health.Health
// instance for readiness checks.
type HealthChecker struct {
	db DB
}

// NewHealthChecker creates a HealthChecker that probes db.
func NewHealthChecker(db DB) *HealthChecker {
	return &HealthChecker{db: db}
}

// Check verifies the database connection is healthy by calling Ping. It
// returns nil when the connection is healthy and the error from Ping
// otherwise.
func (h *HealthChecker) Check(ctx context.Context) error {
	return h.db.Ping(ctx)
}

// Compile-time interface check.
var _ health.Checker = (*HealthChecker)(nil)
