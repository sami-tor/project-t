package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// argon2Algorithm is the PHC algorithm identifier for Argon2id.
const argon2Algorithm = "argon2id"

// argon2Version is the Argon2 version identifier used in the PHC string.
const argon2Version = "19"

// Argon2Params configures the Argon2id key derivation used by HashPassword.
type Argon2Params struct {
	// Memory is the amount of memory in KiB used by the algorithm.
	Memory uint32
	// Iterations is the number of passes over the memory.
	Iterations uint32
	// Parallelism is the number of threads (lanes) used.
	Parallelism uint8
	// SaltLength is the length of the random salt in bytes.
	SaltLength uint32
	// KeyLength is the length of the derived key in bytes.
	KeyLength uint32
}

// DefaultParams returns secure Argon2id defaults suitable for interactive
// login workloads: 64 MiB memory, 3 iterations, 2 parallel lanes, a 16-byte
// salt, and a 32-byte derived key.
func DefaultParams() *Argon2Params {
	return &Argon2Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

// HashPassword derives an Argon2id hash from password using params and returns
// a PHC-formatted string suitable for storage. A cryptographically secure
// random salt is generated for each call. If params is nil, DefaultParams is
// used.
func HashPassword(password string, params *Argon2Params) (string, error) {
	if params == nil {
		params = DefaultParams()
	}
	if err := validateParams(params); err != nil {
		return "", err
	}

	salt := make([]byte, params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("crypto: generate salt: %w", err)
	}

	key := argon2.IDKey(
		[]byte(password),
		salt,
		params.Iterations,
		params.Memory,
		params.Parallelism,
		params.KeyLength,
	)

	return encodePHC(params, salt, key), nil
}

// VerifyPassword reports whether password matches the PHC-formatted encoded
// verifier produced by HashPassword. The comparison is constant-time. An error
// is returned if encoded is malformed or uses an unsupported algorithm.
func VerifyPassword(password, encoded string) (bool, error) {
	params, salt, hash, err := decodePHC(encoded)
	if err != nil {
		return false, err
	}

	other := argon2.IDKey(
		[]byte(password),
		salt,
		params.Iterations,
		params.Memory,
		params.Parallelism,
		params.KeyLength,
	)

	return subtle.ConstantTimeCompare(hash, other) == 1, nil
}

// validateParams checks that the Argon2id parameters are within safe bounds.
func validateParams(p *Argon2Params) error {
	if err := validateKDFParams(p); err != nil {
		return err
	}
	if p.SaltLength < 8 {
		return errors.New("crypto: salt length must be at least 8 bytes")
	}
	if p.KeyLength < 16 {
		return errors.New("crypto: key length must be at least 16 bytes")
	}
	return nil
}

// validateKDFParams checks the memory, iteration, and parallelism settings
// without inspecting salt or key lengths (which are derived from the encoded
// verifier when parsing).
func validateKDFParams(p *Argon2Params) error {
	if p.Memory < uint32(8*p.Parallelism) {
		return errors.New("crypto: memory must be at least 8 * parallelism KiB")
	}
	if p.Iterations == 0 {
		return errors.New("crypto: iterations must be greater than 0")
	}
	if p.Parallelism == 0 {
		return errors.New("crypto: parallelism must be greater than 0")
	}
	return nil
}

// encodePHC builds the PHC-formatted verifier string.
func encodePHC(p *Argon2Params, salt, key []byte) string {
	return fmt.Sprintf(
		"$%s$v=%s$m=%d,t=%d,p=%d$%s$%s",
		argon2Algorithm,
		argon2Version,
		p.Memory,
		p.Iterations,
		p.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

// decodePHC parses a PHC-formatted Argon2id verifier string.
// Returns the parameters, salt, hash, and any parse error.
func decodePHC(encoded string) (params *Argon2Params, salt, hash []byte, err error) {
	parts := strings.Split(encoded, "$")
	// Split on a leading "$" yields an empty first element, so a valid
	// PHC string has 6 elements: ["", algorithm, version, params, salt, hash].
	if len(parts) != 6 {
		return nil, nil, nil, errors.New("crypto: invalid PHC format: expected 5 fields")
	}

	if parts[1] != argon2Algorithm {
		return nil, nil, nil, fmt.Errorf("crypto: unsupported algorithm %q", parts[1])
	}

	if !strings.HasPrefix(parts[2], "v=") {
		return nil, nil, nil, fmt.Errorf("crypto: invalid version field %q", parts[2])
	}
	if parts[2] != "v="+argon2Version {
		return nil, nil, nil, fmt.Errorf("crypto: unsupported Argon2 version %q", parts[2])
	}

	params, err = parseParamField(parts[3])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("crypto: parse params: %w", err)
	}

	salt, err = base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("crypto: decode salt: %w", err)
	}

	hash, err = base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, nil, fmt.Errorf("crypto: decode hash: %w", err)
	}

	params.SaltLength = uint32(len(salt)) //nolint:gosec // bounded by base64 decode
	params.KeyLength = uint32(len(hash))  //nolint:gosec // bounded by base64 decode
	return params, salt, hash, nil
}

// parseParamField parses the "m=...,t=...,p=..." segment of a PHC string.
func parseParamField(field string) (*Argon2Params, error) {
	params := &Argon2Params{}
	for _, kv := range strings.Split(field, ",") {
		key, value, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("malformed parameter %q", kv)
		}
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("parse parameter %q: %w", key, err)
		}
		switch key {
		case "m":
			params.Memory = uint32(parsed)
		case "t":
			params.Iterations = uint32(parsed)
		case "p":
			params.Parallelism = uint8(parsed) //nolint:gosec // bounded 1-255
		default:
			return nil, fmt.Errorf("unknown parameter %q", key)
		}
	}
	if err := validateKDFParams(params); err != nil {
		return nil, err
	}
	return params, nil
}
