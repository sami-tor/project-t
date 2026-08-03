// Package platform provides the Service abstraction that all Project-T
// services use to bootstrap their runtime: logging, metrics, health checks,
// graceful shutdown, HTTP server, and the standard middleware chain.
//
// A service is created via New (from a ServiceConfig) or via the top-level
// Run function, which loads configuration from the environment, creates the
// service, invokes a handler factory, and starts serving.
//
// Architecture: this is a Layer 4 package that depends on Layer 1-3 internal
// packages (config, constants, context, health, http, metrics, middleware,
// security, shutdown, version) and the standard library. It does not depend
// on the testutil or benchmark packages.
package platform
