package uuid

import (
	"github.com/google/uuid"
)

// New generates a new UUIDv7 (time-ordered) and returns it as a string.
// UUIDv7 combines a 48-bit Unix timestamp (in milliseconds) with random
// bits, producing identifiers that are lexicographically sortable by
// creation time while maintaining high entropy for uniqueness.
//
// It panics if the underlying random source fails, which should never
// happen under normal operating conditions with crypto/rand.
func New() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id.String()
}

// Parse parses a UUID string into a uuid.UUID. It accepts all standard
// UUID string formats: canonical (with hyphens), without hyphens, with
// braces, and as a URN (urn:uuid:...).
func Parse(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

// MustParse is like Parse but panics if the string is not a valid UUID.
// It is intended for use in tests and with hard-coded constants where
// the input is known to be valid.
func MustParse(s string) uuid.UUID {
	return uuid.MustParse(s)
}
