package crypto

import "testing"

func BenchmarkHashSHA256(b *testing.B) {
	data := []byte("The quick brown fox jumps over the lazy dog")
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = HashSHA256(data)
	}
}

func BenchmarkHashPassword(b *testing.B) {
	params := &Argon2Params{
		Memory:      8 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
	password := "benchmark-password"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := HashPassword(password, params); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEncryptAESGCM(b *testing.B) {
	key := make([]byte, 32)
	plaintext := make([]byte, 4096)
	b.SetBytes(int64(len(plaintext)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := EncryptAESGCM(plaintext, key); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecryptAESGCM(b *testing.B) {
	key := make([]byte, 32)
	plaintext := make([]byte, 4096)
	ct, err := EncryptAESGCM(plaintext, key)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(ct)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := DecryptAESGCM(ct, key); err != nil {
			b.Fatal(err)
		}
	}
}
