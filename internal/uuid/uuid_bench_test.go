package uuid

import "testing"

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = New()
	}
}

func BenchmarkParse(b *testing.B) {
	s := "0190a5e0-0e44-7e3a-9c12-3a4b5c6d7e8f"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Parse(s)
	}
}
