// Package ratelimit provides rate limiting primitives for Project-T services.
//
// It defines a Limiter interface and a Rate value type. The tokenbucket
// implementation in this package provides an in-memory, per-key token bucket
// limiter that is safe for concurrent use.
//
// Architecture: this is a Layer 3 package that depends on the standard library
// and the internal time and constants packages. It must not import any
// higher-layer package.
package ratelimit
