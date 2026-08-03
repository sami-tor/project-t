package cache

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	itime "github.com/project-t/projectt/internal/time"
)

// newTestCache creates a MemoryCache with the given options and a MockClock
// initialized to a fixed time.
func newTestCache(t *testing.T, opts Options) (*MemoryCache, *itime.MockClock) {
	t.Helper()
	clock := itime.NewMockClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	return NewMemoryCache(opts, clock), clock
}

func TestMemoryCacheGetHit(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, DefaultOptions())
	ctx := context.Background()

	if err := c.Set(ctx, "k", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v, want nil", err)
	}

	got, ok, err := c.Get(ctx, "k")
	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}
	if !ok {
		t.Fatal("Get() ok = false, want true")
	}
	if string(got) != "v" {
		t.Fatalf("Get() = %q, want %q", got, "v")
	}
}

func TestMemoryCacheGetMiss(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, DefaultOptions())
	ctx := context.Background()

	got, ok, err := c.Get(ctx, "missing")
	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}
	if ok {
		t.Fatal("Get() ok = true, want false for missing key")
	}
	if got != nil {
		t.Fatalf("Get() = %v, want nil for missing key", got)
	}
}

func TestMemoryCacheGetExpired(t *testing.T) {
	t.Parallel()
	c, clock := newTestCache(t, DefaultOptions())
	ctx := context.Background()

	if err := c.Set(ctx, "k", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v, want nil", err)
	}
	clock.Advance(2 * time.Minute)

	got, ok, err := c.Get(ctx, "k")
	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}
	if ok {
		t.Fatal("Get() ok = true, want false for expired key")
	}
	if got != nil {
		t.Fatalf("Get() = %v, want nil for expired key", got)
	}
	if c.Len() != 0 {
		t.Fatalf("Len() = %d, want 0 (expired entry lazily evicted)", c.Len())
	}
}

func TestMemoryCacheSetOverwrite(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, DefaultOptions())
	ctx := context.Background()

	if err := c.Set(ctx, "k", []byte("v1"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if err := c.Set(ctx, "k", []byte("v2"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	got, ok, err := c.Get(ctx, "k")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !ok || string(got) != "v2" {
		t.Fatalf("Get() = %q ok=%v, want %q ok=true", got, ok, "v2")
	}
	if c.Len() != 1 {
		t.Fatalf("Len() = %d, want 1 (overwrite should not duplicate)", c.Len())
	}
}

func TestMemoryCacheSetDefaultTTL(t *testing.T) {
	t.Parallel()
	c, clock := newTestCache(t, Options{MaxEntries: 10, DefaultTTL: time.Minute})
	ctx := context.Background()

	if err := c.Set(ctx, "k", []byte("v"), 0); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	clock.Advance(30 * time.Second)
	if _, ok, _ := c.Get(ctx, "k"); !ok {
		t.Fatal("Get() ok = false before default TTL expiry, want true")
	}
	clock.Advance(31 * time.Second)
	if _, ok, _ := c.Get(ctx, "k"); ok {
		t.Fatal("Get() ok = true after default TTL expiry, want false")
	}
}

func TestMemoryCacheSetNoExpiry(t *testing.T) {
	t.Parallel()
	c, clock := newTestCache(t, Options{MaxEntries: 10, DefaultTTL: 0})
	ctx := context.Background()

	if err := c.Set(ctx, "k", []byte("v"), 0); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	clock.Advance(24 * time.Hour)
	if _, ok, _ := c.Get(ctx, "k"); !ok {
		t.Fatal("Get() ok = false for never-expiring entry, want true")
	}
}

func TestMemoryCacheDelete(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, DefaultOptions())
	ctx := context.Background()

	if err := c.Set(ctx, "k", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if err := c.Delete(ctx, "k"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, ok, _ := c.Get(ctx, "k"); ok {
		t.Fatal("Get() ok = true after Delete, want false")
	}
	if c.Len() != 0 {
		t.Fatalf("Len() = %d, want 0 after Delete", c.Len())
	}
}

func TestMemoryCacheDeleteMissing(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, DefaultOptions())
	ctx := context.Background()

	if err := c.Delete(ctx, "missing"); err != nil {
		t.Fatalf("Delete() error = %v, want nil for missing key", err)
	}
}

func TestMemoryCacheHas(t *testing.T) {
	t.Parallel()
	c, clock := newTestCache(t, DefaultOptions())
	ctx := context.Background()

	if err := c.Set(ctx, "k", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if ok, _ := c.Has(ctx, "k"); !ok {
		t.Fatal("Has() = false, want true for present key")
	}
	if ok, _ := c.Has(ctx, "missing"); ok {
		t.Fatal("Has() = true, want false for missing key")
	}
	clock.Advance(2 * time.Minute)
	if ok, _ := c.Has(ctx, "k"); ok {
		t.Fatal("Has() = true, want false for expired key")
	}
}

func TestMemoryCacheLen(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, Options{MaxEntries: 100, DefaultTTL: time.Minute})
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		if err := c.Set(ctx, fmt.Sprintf("k%d", i), []byte("v"), time.Minute); err != nil {
			t.Fatalf("Set() error = %v", err)
		}
	}
	if got := c.Len(); got != 5 {
		t.Fatalf("Len() = %d, want 5", got)
	}
}

func TestMemoryCacheClear(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, Options{MaxEntries: 100, DefaultTTL: time.Minute})
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		if err := c.Set(ctx, fmt.Sprintf("k%d", i), []byte("v"), time.Minute); err != nil {
			t.Fatalf("Set() error = %v", err)
		}
	}
	c.Clear()
	if got := c.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0 after Clear", got)
	}
	if _, ok, _ := c.Get(ctx, "k0"); ok {
		t.Fatal("Get() ok = true after Clear, want false")
	}
}

func TestMemoryCacheMaxEntriesEviction(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, Options{MaxEntries: 3, DefaultTTL: time.Minute})
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if err := c.Set(ctx, fmt.Sprintf("k%d", i), []byte("v"), time.Minute); err != nil {
			t.Fatalf("Set() error = %v", err)
		}
	}
	// Access k0 so k1 becomes the least-recently-used.
	if _, _, err := c.Get(ctx, "k0"); err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	// Inserting k4 should evict the LRU entry (k1).
	if err := c.Set(ctx, "k4", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	if c.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", c.Len())
	}
	if _, ok, _ := c.Get(ctx, "k1"); ok {
		t.Fatal("Get(k1) ok = true, want false (k1 should have been evicted as LRU)")
	}
	for _, key := range []string{"k0", "k2", "k4"} {
		if _, ok, _ := c.Get(ctx, key); !ok {
			t.Fatalf("Get(%s) ok = false, want true", key)
		}
	}
}

func TestMemoryCacheLRURecencyOnGet(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, Options{MaxEntries: 2, DefaultTTL: time.Minute})
	ctx := context.Background()

	if err := c.Set(ctx, "a", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if err := c.Set(ctx, "b", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	// Touch "a" so "b" is LRU.
	if _, _, err := c.Get(ctx, "a"); err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	// Insert "c"; "b" should be evicted.
	if err := c.Set(ctx, "c", []byte("v"), time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if _, ok, _ := c.Get(ctx, "b"); ok {
		t.Fatal("Get(b) ok = true, want false (b should be evicted)")
	}
	if _, ok, _ := c.Get(ctx, "a"); !ok {
		t.Fatal("Get(a) ok = false, want true (a was recently used)")
	}
}

func TestMemoryCacheConcurrentAccess(t *testing.T) {
	t.Parallel()
	c, _ := newTestCache(t, Options{MaxEntries: 1000, DefaultTTL: time.Minute})
	ctx := context.Background()

	const goroutines = 50
	const iterations = 100

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				key := fmt.Sprintf("g%d-k%d", id, i%10)
				if err := c.Set(ctx, key, []byte(key), time.Minute); err != nil {
					t.Errorf("Set() error = %v", err)
					return
				}
				if _, _, err := c.Get(ctx, key); err != nil {
					t.Errorf("Get() error = %v", err)
					return
				}
			}
		}(g)
	}
	wg.Wait()

	if c.Len() > 1000 {
		t.Fatalf("Len() = %d, want <= 1000", c.Len())
	}
}

func TestDefaultOptions(t *testing.T) {
	t.Parallel()
	opts := DefaultOptions()
	if opts.MaxEntries != 10000 {
		t.Fatalf("MaxEntries = %d, want 10000", opts.MaxEntries)
	}
	if opts.DefaultTTL != 5*time.Minute {
		t.Fatalf("DefaultTTL = %v, want %v", opts.DefaultTTL, 5*time.Minute)
	}
}
