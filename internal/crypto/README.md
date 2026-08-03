# internal/crypto

Cryptographic primitives for Project-T services.

## Purpose

Provides hashing, HMAC, password hashing (Argon2id), and authenticated
symmetric encryption (AES-256-GCM) used across the platform.

## Architecture

Layer 0 leaf package — depends only on the Go standard library and
`golang.org/x/crypto`. Must not import any other `internal/` package.

## Functions

### Hashing & HMAC

- `HashSHA256(data []byte) string` — hex-encoded SHA-256 digest.
- `HashSHA512(data []byte) string` — hex-encoded SHA-512 digest.
- `HMACSHA256(data, key []byte) string` — hex-encoded HMAC-SHA-256.
- `VerifyHMACSHA256(data, key, expectedMAC []byte) bool` — constant-time
  HMAC verification.

### Password hashing (Argon2id)

- `HashPassword(password string, params *Argon2Params) (string, error)` —
  returns a PHC-formatted verifier string.
- `VerifyPassword(password, encoded string) (bool, error)` — constant-time
  verification against a PHC string.
- `DefaultParams() *Argon2Params` — secure defaults (64 MiB memory, 3
  iterations, 2 parallel lanes, 16-byte salt, 32-byte key).

The PHC string format is:

```
$argon2id$v=19$m=65536,t=3,p=2$<salt_b64>$<hash_b64>
```

### Authenticated encryption (AES-256-GCM)

- `EncryptAESGCM(plaintext, key []byte) ([]byte, error)` — key must be 32
  bytes; a 12-byte nonce is prepended to the ciphertext.
- `DecryptAESGCM(ciphertext, key []byte) ([]byte, error)` — reads the nonce
  from the leading 12 bytes.

## Usage

```go
import "github.com/project-t/projectt/internal/crypto"

// Password hashing
encoded, err := crypto.HashPassword("s3cret", crypto.DefaultParams())
ok, err := crypto.VerifyPassword("s3cret", encoded)

// Encryption
key := make([]byte, 32) // use a real key source
ct, err := crypto.EncryptAESGCM([]byte("payload"), key)
pt, err := crypto.DecryptAESGCM(ct, key)
```

## Security notes

- All password and HMAC comparisons use constant-time comparison
  (`subtle.ConstantTimeCompare` / `hmac.Equal`).
- Salts and nonces are generated with `crypto/rand`.
- Never reuse a nonce with the same AES-GCM key.
