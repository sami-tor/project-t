// Package retry provides a retry helper that re-invokes a function with a
// backoff strategy until it succeeds, the maximum number of attempts is
// reached, or the context is cancelled.
//
// It builds on the backoff package for delay computation and is safe for
// concurrent use: each call to Do creates its own backoff state by calling
// Reset on the configured strategy, so a single Config may be shared across
// goroutines provided the underlying Strategy is not relied upon to carry
// per-call state between invocations.
//
// Architecture: this is a Layer 1 package that depends on the standard library
// and the internal backoff package. It must not import any higher-layer
// package.
package retry
