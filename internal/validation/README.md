# internal/validation

Validators for indicator-of-compromise (IOC) values and related request inputs.

## Purpose

Provides strict, allocation-light validators dispatched by `types.IOCType`,
covering IPv4, IPv6, domain, URL, email, and file-hash indicators, plus
helpers for request body sizes and bounded string lengths.

## Architecture

Layer 0 utility package — depends only on the Go standard library and
`internal/types`. It must not import any service-level package. All functions
are pure and free of global mutable state.

## Functions

### Dispatch

- `ValidateIOC(iocType types.IOCType, value string) error` — dispatches to the
  type-specific validator; returns an error for unknown IOC types.

### Network indicators

- `ValidateIPv4(s string) error` — strict IPv4: four octets (0–255), no leading
  zeros (the octet `0` is allowed).
- `ValidateIPv6(s string) error` — uses `net.ParseIP` and requires a colon so
  IPv4 literals are rejected.
- `ValidateDomain(s string) error` — RFC 1035: max 253 chars, no trailing dot,
  at least one dot, labels of 1–63 letters/digits/hyphens with no leading or
  trailing hyphen.
- `ValidateURL(s string) error` — absolute `http` or `https` URL with a
  non-empty host.

### Email

- `ValidateEmail(s string) error` — simplified RFC 5322: max 254 chars total,
  local part 1–64 chars of `[A-Za-z0-9._+-]` with no leading, trailing, or
  consecutive dots, and a valid RFC 1035 domain part (single label permitted).

### Hashes

- `ValidateHash(hashType types.IOCType, s string) error` — MD5 (32 hex),
  SHA-1 (40 hex), SHA-256 (64 hex); lowercase only.
- `IsLowercaseHex(s string) bool` — reports whether `s` is non-empty lowercase
  hexadecimal.

### Generic helpers

- `ValidateRequestSize(body []byte, maxBytes int) error` — rejects bodies
  larger than `maxBytes`; a negative `maxBytes` is a programming error.
- `ValidateStringLength(s string, minLen, maxLen int) error` — rejects lengths
  outside `[minLen, maxLen]`; invalid bounds are programming errors.

## Usage

```go
import (
	"github.com/project-t/projectt/internal/types"
	"github.com/project-t/projectt/internal/validation"
)

if err := validation.ValidateIOC(types.IOCTypeDomain, "example.com"); err != nil {
	// handle invalid indicator
}

if err := validation.ValidateHash(types.IOCTypeSHA256, digest); err != nil {
	// handle invalid digest
}
```

## Testing

- `validation_test.go` — table-driven tests covering valid, invalid, and edge
  cases for every validator.
- `validation_bench_test.go` — benchmarks for `ValidateIOC`, `ValidateDomain`,
  `ValidateEmail`, `ValidateIPv4`, and `IsLowercaseHex`.
