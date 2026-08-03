// Package cache provides a cache abstraction and an in-memory LRU
// implementation for Project-T services.
//
// The Cache interface defines a minimal key/value store with TTL-based
// expiry. MemoryCache implements Cache with a bounded entry count and
// least-recently-used eviction, using a Clock from the internal time package
// so that TTL behaviour is deterministic under test.
//
// Architecture: this is a Layer 2 package that depends on the standard library
// and the internal time package. It must not import any higher-layer package.
package cache
