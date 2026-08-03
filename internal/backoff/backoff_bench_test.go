package backoff

import (
	"testing"
	"time"
)

func BenchmarkExponentialNext(b *testing.B) {
	e := NewExponential(100*time.Millisecond, 10*time.Second, 2.0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = e.Next()
	}
}

func BenchmarkWithJitter(b *testing.B) {
	d := 100 * time.Millisecond
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = WithJitter(d, 0.2)
	}
}
