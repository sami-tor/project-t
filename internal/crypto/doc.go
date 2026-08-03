// Package crypto provides cryptographic primitives used across Project-T,
// including hashing, HMAC, password hashing (Argon2id), and authenticated
// symmetric encryption (AES-256-GCM).
//
// All functions are pure and free of global mutable state. Hashing and MAC
// helpers return hex-encoded digests; password helpers use the PHC string
// format for storage-portable verifiers.
//
// Architecture: this is a Layer 0 leaf package. It depends only on the Go
// standard library and golang.org/x/crypto and must not import any other
// internal package.
package crypto
