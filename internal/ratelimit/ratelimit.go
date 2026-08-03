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

import (
	"context"

	"github.com/project-t/projectt/internal/constants"
)

// Limiter decides whether a request identified by key is allowed under the
// current rate-limiting policy. Implementations must be safe for concurrent
// use by multiple goroutines.
type Limiter interface {
	// Allow returns true when the request for key is permitted and consumes
	// the corresponding token, or false when the request must be rejected. A
	// non-nil error indicates an internal failure rather than a rate-limit
	// denial.
	Allow(ctx context.Context, key string) (bool, error)
}

// Rate describes a token-bucket policy: Limit is the sustained token refill
// rate in tokens per second and Burst is the maximum number of tokens that may
// accumulate.
type Rate struct {
	Limit float64
	Burst int
}

// NewRate creates a Rate with the given sustained limit (tokens per second) and
// burst capacity.
func NewRate(limit float64, burst int) Rate {
	return Rate{Limit: limit, Burst: burst}
}

// DefaultRate returns the default Project-T rate: 10 tokens per second with a
// burst of 20, derived from the constants package.
func DefaultRate() Rate {
	return NewRate(
		float64(constants.DefaultRateLimitRefillPerSec),
		constants.DefaultRateLimitBurst,
	)
}
