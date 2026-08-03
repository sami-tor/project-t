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

import (
	"context"
	"errors"
	"sync"
	"time"

	ptime "github.com/project-t/projectt/internal/time"
)

// State is the operational state of a circuit breaker.
type State uint8

// Circuit breaker states. The zero value is StateClosed, the normal operating
// state in which requests are allowed.
const (
	StateClosed State = iota
	StateHalfOpen
	StateOpen
)

// String returns a human-readable name for the state.
func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateHalfOpen:
		return "half-open"
	case StateOpen:
		return "open"
	default:
		return "unknown"
	}
}

// Counts holds request counters tracked within a single circuit generation.
// A generation begins when the circuit enters a state and ends when it
// transitions to another state or when the configured Interval elapses in the
// closed state.
type Counts struct {
	Requests            uint32
	TotalSuccesses      uint32
	TotalFailures       uint32
	ConsecutiveFailures uint32
}

// Metrics is a point-in-time observability snapshot of a circuit breaker,
// combining the current counts and state. It is safe to copy by value.
type Metrics struct {
	Counts Counts
	State  State
}

// Config configures a CircuitBreaker.
//
// MaxRequests has two roles: in the half-open state it caps the number of
// in-flight trial requests, and in the closed state it is the consecutive
// failure threshold that trips the circuit to open. Interval is the period
// after which closed-state counters reset (0 means never). Timeout is how long
// the circuit stays open before transitioning to half-open. OnStateChange, when
// non-nil, is invoked synchronously after every state transition.
type Config struct {
	MaxRequests   uint32
	Interval      time.Duration
	Timeout       time.Duration
	OnStateChange func(name string, from, to State)
}

// DefaultConfig returns a Config with sensible defaults: MaxRequests 20,
// Interval 60s, Timeout 60s, and no state-change callback.
func DefaultConfig() Config {
	return Config{
		MaxRequests: 20,
		Interval:    60 * time.Second,
		Timeout:     60 * time.Second,
	}
}

// ErrCircuitOpen is returned by Execute when the circuit is open and the
// cooldown has not yet elapsed.
var ErrCircuitOpen = errors.New("circuit breaker is open")

// ErrTooManyRequests is returned by Execute when the circuit is half-open and
// the number of in-flight trial requests has already reached MaxRequests.
var ErrTooManyRequests = errors.New("circuit breaker: too many requests")

// CircuitBreaker is a stateful circuit breaker. It is safe for concurrent use
// by multiple goroutines.
type CircuitBreaker struct {
	name       string
	config     Config
	metrics    *Metrics
	mu         sync.Mutex
	state      State
	generation uint64
	expiry     time.Time
	counts     Counts
	clock      ptime.Clock
}

// New creates a CircuitBreaker with the given name and configuration. The
// circuit starts in the closed state. If cfg contains zero values for
// MaxRequests the circuit will never trip; callers should generally use
// DefaultConfig and adjust fields as needed.
func New(name string, cfg Config) *CircuitBreaker {
	return newWithClock(name, cfg, ptime.SystemClock{})
}

// newWithClock creates a CircuitBreaker whose time source is the given clock.
// It is intended for tests that need deterministic control over time.
func newWithClock(name string, cfg Config, clock ptime.Clock) *CircuitBreaker {
	cb := &CircuitBreaker{
		name:   name,
		config: cfg,
		clock:  clock,
	}
	cb.toNewGeneration(cb.clock.Now())
	return cb
}

// Name returns the circuit breaker's name.
func (cb *CircuitBreaker) Name() string {
	return cb.name
}

// State returns the current state of the circuit breaker. The returned state
// reflects any timeout-driven transitions (open to half-open) that have become
// due by the time of the call.
func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	state, _ := cb.currentState(cb.clock.Now())
	return state
}

// Counts returns a snapshot of the request counters for the current
// generation.
func (cb *CircuitBreaker) Counts() Counts {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.counts
}

// Metrics returns a snapshot of the circuit breaker's current counts and state.
func (cb *CircuitBreaker) Metrics() Metrics {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return *cb.metrics
}

// Execute runs fn if the circuit allows it, recording the outcome as a success
// or failure and updating the circuit state accordingly. It returns the error
// returned by fn, or ErrCircuitOpen / ErrTooManyRequests when the request is
// rejected before fn is invoked. A cancelled context is honored before any
// state is observed.
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	generation, err := cb.beforeRequest()
	if err != nil {
		return err
	}

	err = fn(ctx)
	cb.afterRequest(generation, err == nil)
	return err
}

// beforeRequest records an incoming request and decides whether it may
// proceed. It must be called with cb.mu held indirectly via the public method.
func (cb *CircuitBreaker) beforeRequest() (uint64, error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := cb.clock.Now()
	state, generation := cb.currentState(now)

	switch state {
	case StateOpen:
		return generation, ErrCircuitOpen
	case StateHalfOpen:
		if cb.counts.Requests >= cb.config.MaxRequests {
			return generation, ErrTooManyRequests
		}
	}

	cb.counts.Requests++
	cb.refreshMetrics()
	return generation, nil
}

// afterRequest records the outcome of a completed request and applies the
// corresponding state transitions. If the circuit has moved to a new
// generation since the request started, the outcome is discarded.
func (cb *CircuitBreaker) afterRequest(generation uint64, success bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := cb.clock.Now()
	state, gen := cb.currentState(now)
	if gen != generation {
		return
	}

	if success {
		cb.onSuccess(state, now)
	} else {
		cb.onFailure(state, now)
	}
	cb.refreshMetrics()
}

// onSuccess updates counters for a successful request and closes the circuit
// when a half-open trial succeeds.
func (cb *CircuitBreaker) onSuccess(state State, now time.Time) {
	cb.counts.TotalSuccesses++
	cb.counts.ConsecutiveFailures = 0
	if state == StateHalfOpen {
		cb.setState(StateClosed, now)
	}
}

// onFailure updates counters for a failed request and trips the circuit open
// when the consecutive-failure threshold is reached (closed) or immediately on
// any half-open failure.
func (cb *CircuitBreaker) onFailure(state State, now time.Time) {
	cb.counts.TotalFailures++
	cb.counts.ConsecutiveFailures++
	switch state {
	case StateClosed:
		if cb.counts.ConsecutiveFailures >= cb.config.MaxRequests {
			cb.setState(StateOpen, now)
		}
	case StateHalfOpen:
		cb.setState(StateOpen, now)
	}
}

// currentState returns the effective state and generation at now, applying any
// time-driven transitions (closed counter rotation or open-to-half-open). It
// must be called with cb.mu held.
func (cb *CircuitBreaker) currentState(now time.Time) (state State, generation uint64) {
	switch cb.state {
	case StateClosed:
		if !cb.expiry.IsZero() && now.After(cb.expiry) {
			cb.toNewGeneration(now)
		}
	case StateOpen:
		if now.After(cb.expiry) {
			cb.setState(StateHalfOpen, now)
		}
	}
	return cb.state, cb.generation
}

// setState transitions the circuit to the given state, starting a new
// generation and invoking the OnStateChange callback when set. It must be
// called with cb.mu held.
func (cb *CircuitBreaker) setState(state State, now time.Time) {
	if cb.state == state {
		return
	}
	prev := cb.state
	cb.state = state
	cb.toNewGeneration(now)
	if cb.config.OnStateChange != nil {
		cb.config.OnStateChange(cb.name, prev, state)
	}
}

// toNewGeneration starts a new generation, resetting counters and computing the
// next expiry based on the current state. It must be called with cb.mu held.
func (cb *CircuitBreaker) toNewGeneration(now time.Time) {
	cb.generation++
	cb.counts = Counts{}

	var expiry time.Time
	switch cb.state {
	case StateClosed:
		if cb.config.Interval > 0 {
			expiry = now.Add(cb.config.Interval)
		}
	case StateOpen:
		expiry = now.Add(cb.config.Timeout)
	case StateHalfOpen:
		// Half-open has no time-based expiry; it resolves via request outcomes.
	}

	cb.expiry = expiry
	cb.refreshMetrics()
}

// refreshMetrics snapshots the current counts and state into the metrics field.
// It must be called with cb.mu held.
func (cb *CircuitBreaker) refreshMetrics() {
	cb.metrics = &Metrics{
		Counts: cb.counts,
		State:  cb.state,
	}
}
