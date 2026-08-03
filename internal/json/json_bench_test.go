package json

import "testing"

type benchPayload struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Value    int               `json:"value"`
	Tags     []string          `json:"tags"`
	Metadata map[string]string `json:"metadata"`
}

func newBenchPayload() benchPayload {
	return benchPayload{
		ID:    "550e8400-e29b-41d4-a716-446655440000",
		Name:  "benchmark-item",
		Value: 42,
		Tags:  []string{"alpha", "beta", "gamma"},
		Metadata: map[string]string{
			"env":  "production",
			"team": "platform",
		},
	}
}

func BenchmarkEncode(b *testing.B) {
	v := newBenchPayload()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Encode(v); err != nil {
			b.Fatalf("Encode failed: %v", err)
		}
	}
}

func BenchmarkDecode(b *testing.B) {
	v := newBenchPayload()
	data, err := Encode(v)
	if err != nil {
		b.Fatalf("Encode failed: %v", err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var out benchPayload
		if err := Decode(data, &out); err != nil {
			b.Fatalf("Decode failed: %v", err)
		}
	}
}
