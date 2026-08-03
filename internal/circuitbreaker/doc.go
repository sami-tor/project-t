// Package circuitbreaker implements the circuit breaker pattern for
// protecting services against cascading failures.
//
// A CircuitBreaker wraps a remote or fallible operation and tracks recent
// successes and failures. After too many consecutive failures it "opens",
// fast-failing subsequent requests without invoking the operation. After a
// configured cooldown it enters a "half-open" state in which a limited number
// of trial requests are permitted; success closes the circuit again while
// failure re-opens it.
//
// The implementation follows the sony/gobreaker state model (closed, open,
// half-open) but is written from scratch and is safe for concurrent use by
// multiple goroutines.
//
// Architecture: this is a Layer 3 package that depends on the standard library
// and the internal time package (for an injectable clock). It must not import
// any higher-layer package.
package circuitbreaker
