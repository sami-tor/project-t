// Package repository provides the data access layer for Project-T.
//
// The repository layer sits between the service layer and the database driver
// (internal/database). Each repository is responsible for a single domain
// entity (or a closely related group) and exposes typed methods for CRUD
// operations. All queries use parameterized placeholders ($1, $2, ...) per
// docs §13.6 — no string concatenation or fmt.Sprintf for SQL.
//
// Repositories depend on the database.DB interface, not on a concrete driver,
// so they can be tested with mocks or against a real Postgres instance via
// testcontainers-go.
//
// Tenant isolation is enforced at two levels:
//  1. RLS policies at the Postgres level (defense in depth, docs §11.7).
//  2. Explicit tenant_id filters in every query (application-level enforcement).
//
// All write operations are idempotent where possible, keyed by request ID to
// support at-least-once delivery (docs §11.8).
package repository
