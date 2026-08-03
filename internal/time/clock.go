package time

import (
	"sync"
	"time"
)

// Clock represents a source of the current time.
type Clock interface {
	Now() time.Time
}

// SystemClock returns the actual system time using time.Now().
// It is safe for concurrent use by multiple goroutines.
type SystemClock struct{}

// Now returns the current system time.
func (SystemClock) Now() time.Time {
	return time.Now()
}

// MockClock is a testable clock that returns a fixed or manually advanced
// time. It is safe for concurrent use by multiple goroutines.
type MockClock struct {
	mu  sync.RWMutex
	now time.Time
}

// NewMockClock creates a MockClock initialized to the given time.
func NewMockClock(t time.Time) *MockClock {
	return &MockClock{now: t}
}

// Now returns the current mock time.
func (c *MockClock) Now() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.now
}

// SetTime sets the mock clock to the given time.
func (c *MockClock) SetTime(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

// Advance moves the mock clock forward by the given duration. A negative
// duration moves the clock backward.
func (c *MockClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// Compile-time interface checks.
var (
	_ Clock = SystemClock{}
	_ Clock = (*MockClock)(nil)
)
