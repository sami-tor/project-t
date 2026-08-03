// Package health provides a health check system for Project-T services. It
// distinguishes liveness (is the process up?) from readiness (are all
// dependencies available?) and exposes an HTTP handler that reports the
// result as JSON.
//
// Liveness always returns SERVING when the process can handle the request.
// Readiness runs all registered checkers: if all pass the status is SERVING,
// if some fail it is DEGRADED, and if all fail it is NOT_SERVING.
//
// Architecture: this is a Layer 1 package that depends on the standard library
// and the internal constants and json packages. It must not import any
// higher-layer package.
package health
