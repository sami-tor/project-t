package time

import (
	"testing"
	"time"
)

func BenchmarkSystemClockNow(b *testing.B) {
	clock := SystemClock{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = clock.Now()
	}
}

func BenchmarkMockClockNow(b *testing.B) {
	clock := NewMockClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = clock.Now()
	}
}
