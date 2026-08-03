package cache

import (
	"context"
	"fmt"
	"testing"
	"time"

	itime "github.com/project-t/projectt/internal/time"
)

// benchCache creates a MemoryCache suitable for benchmarks using the system
// clock.
func benchCache(b *testing.B) *MemoryCache {
	b.Helper()
	return NewMemoryCache(DefaultOptions(), itime.SystemClock{})
}

func BenchmarkMemoryCacheGetHit(b *testing.B) {
	c := benchCache(b)
	ctx := context.Background()
	key := "bench-key"
	value := []byte("bench-value")
	if err := c.Set(ctx, key, value, time.Hour); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(value)))
	for i := 0; i < b.N; i++ {
		_, ok, err := c.Get(ctx, key)
		if err != nil {
			b.Fatal(err)
		}
		if !ok {
			b.Fatal("Get() ok = false, want true")
		}
	}
}

func BenchmarkMemoryCacheSet(b *testing.B) {
	c := benchCache(b)
	ctx := context.Background()
	value := []byte("bench-value")
	b.ReportAllocs()
	b.SetBytes(int64(len(value)))
	for i := 0; i < b.N; i++ {
		if err := c.Set(ctx, fmt.Sprintf("key-%d", i), value, time.Hour); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMemoryCacheConcurrentGet(b *testing.B) {
	c := benchCache(b)
	ctx := context.Background()
	key := "bench-key"
	value := []byte("bench-value")
	if err := c.Set(ctx, key, value, time.Hour); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(value)))
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, ok, err := c.Get(ctx, key)
			if err != nil {
				b.Fatal(err)
			}
			if !ok {
				b.Fatal("Get() ok = false, want true")
			}
		}
	})
}
