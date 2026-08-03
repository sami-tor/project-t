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
