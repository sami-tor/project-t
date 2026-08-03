# internal/cache

Cache abstraction and in-memory LRU implementation for Project-T services.

## Purpose

- `Cache` interface: `Get`, `Set`, `Delete`, `Has` — a minimal key/value
  store with TTL-based expiry.
- `Options` configures capacity (`MaxEntries`) and `DefaultTTL`.
- `DefaultOptions` returns 10 000 entries and a 5 minute TTL.
- `MemoryCache` implements `Cache` with bounded LRU eviction. On access
  hits, entries move to the most-recently-used position; when capacity is
  exceeded the least-recently-used entry is evicted. Expired entries are
  removed lazily on access.
- `MemoryCache.Len` returns the current entry count; `Clear` empties the
  cache.

## Architecture

Layer 2 package — depends on the standard library and the internal `time`
package (for the `Clock` interface, enabling deterministic TTL tests with
`MockClock`). No higher-layer dependencies.

## Usage

```go
import (
    "context"
    "time"

    "github.com/project-t/projectt/internal/cache"
    "github.com/project-t/projectt/internal/time"
)

c := cache.NewMemoryCache(cache.DefaultOptions(), time.SystemClock{})
_ = c.Set(context.Background(), "ioc:1.2.3.4", []byte("malicious"), 5*time.Minute)

val, ok, _ := c.Get(context.Background(), "ioc:1.2.3.4")
```

## Testing

Tests use `time.MockClock` so TTL expiry and eviction are deterministic
without real-time sleeps. Benchmarks cover `Get` (hit), `Set`, and
concurrent `Get`.
