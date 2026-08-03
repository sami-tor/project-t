// Package time provides a Clock abstraction for testable time-dependent code.
//
// It defines a Clock interface with two implementations:
//   - SystemClock: returns the real system time via time.Now().
//   - MockClock: returns a fixed or manually advanced time for testing.
//
// Architecture: this is a Layer 0 leaf package that depends only on the
// standard library. It must not import any other internal package.
package time
