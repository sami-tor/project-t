// Package retry provides a retry helper that re-invokes a function with a
// backoff strategy until it succeeds, the maximum number of attempts is
// reached, or the context is cancelled.
//
// It builds on the backoff package for delay computation and is safe for
// concurrent use: each call to Do creates its own backoff state by calling
// Reset on the configured strategy, so a single Config may be shared across
// goroutines provided the underlying Strategy is not relied upon to carry
// per-call state between invocations.
package retry

import (
	"context"
	"errors"
	"time"

	"github.com/project-t/projectt/internal/backoff"
)

// Config controls the behavior of Do. MaxAttempts is the total number of
// attempts including the first; a value of 1 means no retries. Strategy
// supplies the delay between attempts. RetryIf decides whether an error is
// retried; when nil, all non-nil errors are retried.
type Config struct {
	MaxAttempts int
	Strategy    backoff.Strategy
	RetryIf     func(error) bool
}

// NewConfig creates a Config with the given max attempts and backoff strategy.
// RetryIf defaults to IsRetryable, which retries on all non-nil errors.
func NewConfig(maxAttempts int, strategy backoff.Strategy) Config {
	return Config{
		MaxAttempts: maxAttempts,
		Strategy:    strategy,
		RetryIf:     IsRetryable,
	}
}

// DefaultConfig returns a Config with sensible defaults: 3 attempts, the
// default exponential backoff, and a RetryIf that retries on all non-nil
// errors.
func DefaultConfig() Config {
	return NewConfig(3, backoff.DefaultExponential())
}

// IsRetryable is the default RetryIf predicate. It returns true for any
// non-nil error, meaning every failure is eligible for retry.
func IsRetryable(err error) bool {
	return err != nil
}

// Do invokes fn up to cfg.MaxAttempts times, sleeping according to
// cfg.Strategy between attempts. It returns nil as soon as fn succeeds. When
// fn returns an error that is not retryable (per cfg.RetryIf), Do returns that
// error immediately. When the context is cancelled before the next attempt,
// Do returns the context error. When all attempts are exhausted, Do returns
// the last error from fn.
//
// A non-positive MaxAttempts is treated as 1 (a single attempt). A nil
// Strategy results in no delay between attempts.
func Do(ctx context.Context, cfg Config, fn func(context.Context) error) error {
	maxAttempts := cfg.MaxAttempts
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	retryIf := cfg.RetryIf
	if retryIf == nil {
		retryIf = IsRetryable
	}
	if cfg.Strategy != nil {
		cfg.Strategy.Reset()
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		// Honour context cancellation before each attempt.
		if err := ctx.Err(); err != nil {
			if lastErr != nil {
				return errors.Join(err, lastErr)
			}
			return err
		}

		err := fn(ctx)
		if err == nil {
			return nil
		}
		lastErr = err

		// Non-retryable errors short-circuit immediately.
		if !retryIf(err) {
			return err
		}

		// No more attempts remain; return the last error.
		if attempt == maxAttempts {
			return err
		}

		// Wait before the next attempt, respecting context cancellation.
		if cfg.Strategy != nil {
			delay := cfg.Strategy.Next()
			if delay > 0 {
				timer := time.NewTimer(delay)
				select {
				case <-ctx.Done():
					timer.Stop()
					if ctxErr := ctx.Err(); ctxErr != nil {
						return errors.Join(ctxErr, err)
					}
					return err
				case <-timer.C:
				}
			}
		}
	}

	return lastErr
}
