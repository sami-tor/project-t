// Package testutil provides helpers for writing tests across Project-T
// services. It is named testutil (rather than testing) to avoid shadowing the
// standard library testing package, which is required in every test file.
//
// The helpers cover common test scaffolding: a logger that writes to the
// test's own log output, an ephemeral HTTP test server with automatic
// cleanup, a context pre-populated with trace/request/tenant IDs, assertion
// utilities for JSON bodies and HTTP status codes, and a fixture loader that
// reads from a testdata/ directory relative to the calling test file.
//
// Architecture: this is a test-support package with no production
// dependencies. It imports Layer 0-2 internal packages (context, constants)
// and the standard library only.
package testutil
