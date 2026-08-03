// Package database provides the database abstraction and configuration for
// Project-T services.
//
// It defines a DB interface that abstracts the underlying driver so that
// service code depends on a stable surface, plus a Config type and a
// HealthChecker that integrates with the internal health package. The actual
// driver integration (Postgres) is implemented in Phase 3; New currently
// returns a descriptive error directing callers to the future constructors.
//
// Architecture: this is a Layer 2 package that depends on the standard library
// and the internal health package. It must not import any higher-layer
// package.
package database
