package crypto

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestHashSHA256(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"empty", "", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"abc", "abc", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		{"message digest", "message digest", "f7846f55cf23e14eebeab5b4e1550cad5b509e3348fbc4efa3a1413d393cb650"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := HashSHA256([]byte(tc.data)); got != tc.want {
				t.Fatalf("HashSHA256(%q) = %q, want %q", tc.data, got, tc.want)
			}
		})
	}
}

func TestHashSHA512(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"empty", "", "cf83e1357eefb8bdf1542850d66d8007d620e4050b5715dc83f4a921d36ce9ce47d0d13c5d85f2b0ff8318d2877eec2f63b931bd47417a81a538327af927da3e"},
		{"abc", "abc", "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := HashSHA512([]byte(tc.data)); got != tc.want {
				t.Fatalf("HashSHA512(%q) = %q, want %q", tc.data, got, tc.want)
			}
		})
	}
}

func TestHashSHA256HexLength(t *testing.T) {
	got := HashSHA256([]byte("x"))
	if len(got) != 64 {
		t.Fatalf("HashSHA256 length = %d, want 64", len(got))
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Fatalf("HashSHA256 not valid hex: %v", err)
	}
}

func TestHashSHA512HexLength(t *testing.T) {
	got := HashSHA512([]byte("x"))
	if len(got) != 128 {
		t.Fatalf("HashSHA512 length = %d, want 128", len(got))
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Fatalf("HashSHA512 not valid hex: %v", err)
	}
}

func TestHMACSHA256(t *testing.T) {
	mac := hmac.New(sha256.New, []byte("key"))
	mac.Write([]byte("The quick brown fox jumps over the lazy dog"))
	want := hex.EncodeToString(mac.Sum(nil))

	got := HMACSHA256([]byte("The quick brown fox jumps over the lazy dog"), []byte("key"))
	if got != want {
		t.Fatalf("HMACSHA256 = %q, want %q", got, want)
	}
}

func TestHMACSHA256DifferentKey(t *testing.T) {
	data := []byte("data")
	a := HMACSHA256(data, []byte("key1"))
	b := HMACSHA256(data, []byte("key2"))
	if a == b {
		t.Fatal("HMAC with different keys should differ")
	}
}

func TestVerifyHMACSHA256(t *testing.T) {
	data := []byte("important message")
	key := []byte("secret-key")
	mac := HMACSHA256(data, key)
	macBytes, err := hex.DecodeString(mac)
	if err != nil {
		t.Fatalf("decode mac: %v", err)
	}

	corrupted := make([]byte, len(macBytes))
	copy(corrupted, macBytes)
	corrupted[0] ^= 0xff

	tests := []struct {
		name     string
		data     []byte
		key      []byte
		expected []byte
		want     bool
	}{
		{"valid", data, key, macBytes, true},
		{"wrong data", []byte("tampered"), key, macBytes, false},
		{"wrong key", data, []byte("other"), macBytes, false},
		{"corrupted mac", data, key, corrupted, false},
		{"empty expected", data, key, nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := VerifyHMACSHA256(tc.data, tc.key, tc.expected)
			if got != tc.want {
				t.Fatalf("VerifyHMACSHA256 = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestVerifyHMACSHA256ConstantTimeLength(t *testing.T) {
	data := []byte("data")
	key := []byte("key")
	mac := HMACSHA256(data, key)
	macBytes, _ := hex.DecodeString(mac)

	// A shorter MAC must not panic and must return false.
	short := macBytes[:16]
	if VerifyHMACSHA256(data, key, short) {
		t.Fatal("expected false for truncated MAC")
	}
}

func TestHashPasswordAndVerify(t *testing.T) {
	params := &Argon2Params{
		Memory:      8 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}

	encoded, err := HashPassword("correct horse battery staple", params)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$") {
		t.Fatalf("unexpected PHC prefix: %q", encoded)
	}

	ok, err := VerifyPassword("correct horse battery staple", encoded)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if !ok {
		t.Fatal("expected password to verify")
	}
}

func TestHashPasswordDefaultParams(t *testing.T) {
	encoded, err := HashPassword("password", nil)
	if err != nil {
		t.Fatalf("HashPassword with nil params: %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=65536,t=3,p=2$") {
		t.Fatalf("unexpected default PHC string: %q", encoded)
	}

	ok, err := VerifyPassword("password", encoded)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if !ok {
		t.Fatal("expected password to verify with default params")
	}
}

func TestVerifyPasswordWrongPassword(t *testing.T) {
	params := &Argon2Params{
		Memory:      8 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
	encoded, err := HashPassword("right-password", params)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	ok, err := VerifyPassword("wrong-password", encoded)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if ok {
		t.Fatal("expected wrong password to not verify")
	}
}

func TestHashPasswordUniqueSalts(t *testing.T) {
	params := &Argon2Params{
		Memory:      8 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
	a, err := HashPassword("password", params)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	b, err := HashPassword("password", params)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if a == b {
		t.Fatal("expected different salts to produce different encodings")
	}
}

func TestHashPasswordInvalidParams(t *testing.T) {
	tests := []struct {
		name   string
		params *Argon2Params
	}{
		{"zero iterations", &Argon2Params{Memory: 8 * 1024, Iterations: 0, Parallelism: 1, SaltLength: 16, KeyLength: 32}},
		{"zero parallelism", &Argon2Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 0, SaltLength: 16, KeyLength: 32}},
		{"short salt", &Argon2Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1, SaltLength: 4, KeyLength: 32}},
		{"short key", &Argon2Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 8}},
		{"low memory", &Argon2Params{Memory: 1, Iterations: 1, Parallelism: 1, SaltLength: 16, KeyLength: 32}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := HashPassword("password", tc.params); err == nil {
				t.Fatal("expected error for invalid params")
			}
		})
	}
}

func TestVerifyPasswordMalformed(t *testing.T) {
	tests := []struct {
		name    string
		encoded string
	}{
		{"empty", ""},
		{"too few fields", "$argon2id$v=19$m=65536,t=3,p=2$abc"},
		{"wrong algorithm", "$argon2i$v=19$m=65536,t=3,p=2$abc$def"},
		{"wrong version", "$argon2id$v=18$m=65536,t=3,p=2$abc$def"},
		{"bad params", "$argon2id$v=19$m=abc,t=3,p=2$abc$def"},
		{"bad salt", "$argon2id$v=19$m=65536,t=3,p=2$!!!$def"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := VerifyPassword("password", tc.encoded); err == nil {
				t.Fatal("expected error for malformed encoded string")
			}
		})
	}
}

func TestEncryptDecryptAESGCMRoundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}

	tests := []struct {
		name      string
		plaintext string
	}{
		{"empty", ""},
		{"short", "hello"},
		{"block aligned", "0123456789abcdef0123456789abcdef"},
		{"long", strings.Repeat("Project-T", 1000)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ct, err := EncryptAESGCM([]byte(tc.plaintext), key)
			if err != nil {
				t.Fatalf("EncryptAESGCM: %v", err)
			}
			pt, err := DecryptAESGCM(ct, key)
			if err != nil {
				t.Fatalf("DecryptAESGCM: %v", err)
			}
			if string(pt) != tc.plaintext {
				t.Fatalf("round-trip mismatch: got %q, want %q", pt, tc.plaintext)
			}
		})
	}
}

func TestEncryptAESGCMInvalidKeyLength(t *testing.T) {
	tests := []struct {
		name string
		key  []byte
	}{
		{"empty", nil},
		{"too short", make([]byte, 16)},
		{"too long", make([]byte, 64)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := EncryptAESGCM([]byte("data"), tc.key); err == nil {
				t.Fatal("expected error for invalid key length")
			}
		})
	}
}

func TestDecryptAESGCMInvalidKeyLength(t *testing.T) {
	if _, err := DecryptAESGCM(make([]byte, 32), make([]byte, 16)); err == nil {
		t.Fatal("expected error for invalid key length")
	}
}

func TestDecryptAESGCMWrongKey(t *testing.T) {
	key1 := make([]byte, 32)
	key2 := make([]byte, 32)
	key2[0] = 1

	ct, err := EncryptAESGCM([]byte("secret"), key1)
	if err != nil {
		t.Fatalf("EncryptAESGCM: %v", err)
	}
	if _, err := DecryptAESGCM(ct, key2); err == nil {
		t.Fatal("expected error decrypting with wrong key")
	}
}

func TestDecryptAESGCMTooShort(t *testing.T) {
	key := make([]byte, 32)
	if _, err := DecryptAESGCM([]byte("short"), key); err == nil {
		t.Fatal("expected error for ciphertext too short")
	}
}

func TestDecryptAESGCMTampered(t *testing.T) {
	key := make([]byte, 32)
	ct, err := EncryptAESGCM([]byte("secret"), key)
	if err != nil {
		t.Fatalf("EncryptAESGCM: %v", err)
	}
	ct[len(ct)-1] ^= 0xff
	if _, err := DecryptAESGCM(ct, key); err == nil {
		t.Fatal("expected error for tampered ciphertext")
	}
}

func TestEncryptAESGCMUniqueNonces(t *testing.T) {
	key := make([]byte, 32)
	a, err := EncryptAESGCM([]byte("data"), key)
	if err != nil {
		t.Fatalf("EncryptAESGCM: %v", err)
	}
	b, err := EncryptAESGCM([]byte("data"), key)
	if err != nil {
		t.Fatalf("EncryptAESGCM: %v", err)
	}
	if bytes.Equal(a[:12], b[:12]) {
		t.Fatal("expected nonces to differ between encryptions")
	}
}

func TestDefaultParams(t *testing.T) {
	p := DefaultParams()
	if p.Memory != 64*1024 {
		t.Fatalf("Memory = %d, want %d", p.Memory, 64*1024)
	}
	if p.Iterations != 3 {
		t.Fatalf("Iterations = %d, want 3", p.Iterations)
	}
	if p.Parallelism != 2 {
		t.Fatalf("Parallelism = %d, want 2", p.Parallelism)
	}
	if p.SaltLength != 16 {
		t.Fatalf("SaltLength = %d, want 16", p.SaltLength)
	}
	if p.KeyLength != 32 {
		t.Fatalf("KeyLength = %d, want 32", p.KeyLength)
	}
}
