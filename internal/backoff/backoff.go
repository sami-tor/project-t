// Package backoff provides retry backoff strategies for Project-T services.
//
// It defines a Strategy interface with two implementations — Exponential and
// Constant — plus a WithJitter helper for adding bounded randomness to a
// delay. Strategies are not safe for concurrent use by multiple goroutines;
// callers should create one per goroutine or synchronize access externally.
//
// Architecture: this is a Layer 0 leaf package that depends only on the
// standard library. It must not import any other internal package.
package backoff

import (
	"math/rand"
	"time"
)

// Strategy is a retry backoff policy. Next returns the delay to use before the
// next attempt and advances internal state. Reset returns the strategy to its
// initial state so the sequence of delays starts over.
type Strategy interface {
	Next() time.Duration
	Reset()
}

// Exponential is a backoff strategy that grows the delay by a multiplicative
// factor after each call, capped at a maximum value.
type Exponential struct {
	initial time.Duration
	maximum time.Duration
	factor  float64
	current time.Duration
}

// NewExponential creates an Exponential strategy with the given initial delay,
// maximum cap, and growth factor. The factor must be greater than 1 for the
// delay to grow; a factor of 1 yields a constant delay.
func NewExponential(initial, maximum time.Duration, factor float64) *Exponential {
	return &Exponential{
		initial: initial,
		maximum: maximum,
		factor:  factor,
		current: initial,
	}
}

// Next returns the current delay and then advances the strategy by multiplying
// the current delay by the factor, capped at maximum. Subsequent calls
// therefore return an increasing (until capped) sequence of delays.
func (e *Exponential) Next() time.Duration {
	d := e.current
	next := time.Duration(float64(e.current) * e.factor)
	if next > e.maximum || next < 0 {
		next = e.maximum
	}
	e.current = next
	return d
}

// Reset returns the strategy to its initial delay.
func (e *Exponential) Reset() {
	e.current = e.initial
}

// Constant is a backoff strategy that always returns the same delay.
type Constant struct {
	interval time.Duration
}

// NewConstant creates a Constant strategy that always returns the given
// interval.
func NewConstant(interval time.Duration) *Constant {
	return &Constant{interval: interval}
}

// Next returns the configured constant delay.
func (c *Constant) Next() time.Duration {
	return c.interval
}

// Reset is a no-op for Constant; the delay never changes.
func (c *Constant) Reset() {}

// WithJitter returns d adjusted by up to ±ratio of d. A ratio of 0.2 yields a
// result in the range [d*0.8, d*1.2]. The ratio is clamped to [0, 1]. The
// returned duration is never negative.
func WithJitter(d time.Duration, ratio float64) time.Duration {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	if ratio == 0 || d <= 0 {
		return d
	}
	// delta is the maximum absolute deviation in nanoseconds.
	delta := float64(d) * ratio
	// r is in the half-open interval [0, 1). Non-cryptographic randomness is
	// intentional: jitter only needs statistical spread, not security.
	r := rand.Float64() //nolint:gosec // G404: jitter does not require cryptographic randomness
	// Scale r into [-1, 1) and multiply by delta to get the offset.
	offset := (r*2 - 1) * delta
	result := time.Duration(float64(d) + offset)
	if result < 0 {
		return 0
	}
	return result
}

// DefaultExponential returns an Exponential strategy with sensible defaults:
// 100ms initial, 10s maximum, factor 2.0.
func DefaultExponential() *Exponential {
	return NewExponential(100*time.Millisecond, 10*time.Second, 2.0)
}

// Compile-time interface checks.
var (
	_ Strategy = (*Exponential)(nil)
	_ Strategy = (*Constant)(nil)
)
