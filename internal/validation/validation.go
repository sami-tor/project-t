package validation

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/project-t/projectt/internal/types"
)

// ValidateIOC dispatches value to the type-specific validator for iocType.
// It returns an error describing why value is invalid, or nil when it is
// valid for the given type. An unknown iocType yields an error.
func ValidateIOC(iocType types.IOCType, value string) error {
	switch iocType {
	case types.IOCTypeIPv4:
		return ValidateIPv4(value)
	case types.IOCTypeIPv6:
		return ValidateIPv6(value)
	case types.IOCTypeDomain:
		return ValidateDomain(value)
	case types.IOCTypeURL:
		return ValidateURL(value)
	case types.IOCTypeEmail:
		return ValidateEmail(value)
	case types.IOCTypeMD5, types.IOCTypeSHA1, types.IOCTypeSHA256:
		return ValidateHash(iocType, value)
	default:
		return fmt.Errorf("validation: unknown IOC type %q", iocType)
	}
}

// ValidateIPv4 reports whether s is a strict IPv4 address: exactly four
// decimal octets in the range 0–255 separated by single dots, with no leading
// zeros (the octet "0" itself is permitted).
func ValidateIPv4(s string) error {
	if s == "" {
		return errors.New("validation: empty IPv4 address")
	}
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return fmt.Errorf("validation: invalid IPv4 address %q: expected 4 octets", s)
	}
	for _, part := range parts {
		if part == "" || len(part) > 3 {
			return fmt.Errorf("validation: invalid IPv4 octet %q in %q", part, s)
		}
		if len(part) > 1 && part[0] == '0' {
			return fmt.Errorf("validation: invalid IPv4 octet %q in %q: leading zero", part, s)
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return fmt.Errorf("validation: invalid IPv4 octet %q in %q: non-digit", part, s)
			}
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			return fmt.Errorf("validation: invalid IPv4 octet %q in %q", part, s)
		}
		if n > 255 {
			return fmt.Errorf("validation: invalid IPv4 octet %q in %q: out of range", part, s)
		}
	}
	return nil
}

// ValidateIPv6 reports whether s is a valid IPv6 address. It uses net.ParseIP
// and requires the textual form to contain a colon so that IPv4 literals are
// rejected.
func ValidateIPv6(s string) error {
	if s == "" {
		return errors.New("validation: empty IPv6 address")
	}
	if !strings.Contains(s, ":") {
		return fmt.Errorf("validation: %q is not an IPv6 address", s)
	}
	if net.ParseIP(s) == nil {
		return fmt.Errorf("validation: invalid IPv6 address %q", s)
	}
	return nil
}

// ValidateDomain reports whether s is a valid RFC 1035 domain name. It must be
// at most 253 characters long, must not end with a trailing dot, must contain
// at least one dot, and each label must be 1–63 characters of letters, digits,
// and hyphens with no leading or trailing hyphen.
func ValidateDomain(s string) error {
	if s == "" {
		return errors.New("validation: empty domain")
	}
	if len(s) > 253 {
		return fmt.Errorf("validation: domain %q exceeds 253 characters", s)
	}
	if strings.HasSuffix(s, ".") {
		return fmt.Errorf("validation: domain %q must not have a trailing dot", s)
	}
	if !strings.Contains(s, ".") {
		return fmt.Errorf("validation: domain %q must contain at least one dot", s)
	}
	return validateDomainLabels(s)
}

// validateDomainLabels checks every label of s for RFC 1035 compliance.
func validateDomainLabels(s string) error {
	labels := strings.Split(s, ".")
	for _, label := range labels {
		if err := validateDomainLabel(label); err != nil {
			return err
		}
	}
	return nil
}

// validateDomainLabel checks a single domain label for RFC 1035 compliance.
func validateDomainLabel(label string) error {
	if label == "" {
		return errors.New("validation: empty domain label")
	}
	if len(label) > 63 {
		return fmt.Errorf("validation: domain label %q exceeds 63 characters", label)
	}
	if label[0] == '-' {
		return fmt.Errorf("validation: domain label %q must not start with a hyphen", label)
	}
	if label[len(label)-1] == '-' {
		return fmt.Errorf("validation: domain label %q must not end with a hyphen", label)
	}
	for i := 0; i < len(label); i++ {
		if !isLDHChar(label[i]) {
			return fmt.Errorf("validation: domain label %q contains invalid character %q", label, label[i])
		}
	}
	return nil
}

// isLDHChar reports whether c is an RFC 1035 "letter-digit-hyphen" character.
func isLDHChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '-'
}

// ValidateURL reports whether s is an absolute http or https URL with a
// non-empty host.
func ValidateURL(s string) error {
	if s == "" {
		return errors.New("validation: empty URL")
	}
	u, err := url.Parse(s)
	if err != nil {
		return fmt.Errorf("validation: invalid URL %q: %w", s, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("validation: URL %q must use http or https scheme", s)
	}
	if u.Host == "" {
		return fmt.Errorf("validation: URL %q must have a host", s)
	}
	return nil
}

// ValidateEmail reports whether s is a simplified RFC 5322 email address. The
// total length must not exceed 254 characters, the local part must be 1–64
// characters of letters, digits, dots, hyphens, underscores, and plus signs
// with no leading, trailing, or consecutive dots, and the domain part must be
// a valid RFC 1035 domain name (a single label is permitted).
func ValidateEmail(s string) error {
	if s == "" {
		return errors.New("validation: empty email")
	}
	if len(s) > 254 {
		return fmt.Errorf("validation: email %q exceeds 254 characters", s)
	}
	at := strings.LastIndex(s, "@")
	if at <= 0 || at == len(s)-1 {
		return fmt.Errorf("validation: invalid email %q: missing local or domain part", s)
	}
	if err := validateEmailLocal(s[:at]); err != nil {
		return err
	}
	if err := validateDomainLabels(s[at+1:]); err != nil {
		return fmt.Errorf("validation: invalid email domain: %w", err)
	}
	return nil
}

// validateEmailLocal checks the local part of an email address.
func validateEmailLocal(local string) error {
	if local == "" {
		return errors.New("validation: empty email local part")
	}
	if len(local) > 64 {
		return fmt.Errorf("validation: email local part %q exceeds 64 characters", local)
	}
	if local[0] == '.' {
		return fmt.Errorf("validation: email local part %q must not start with a dot", local)
	}
	if local[len(local)-1] == '.' {
		return fmt.Errorf("validation: email local part %q must not end with a dot", local)
	}
	if strings.Contains(local, "..") {
		return fmt.Errorf("validation: email local part %q must not contain consecutive dots", local)
	}
	for i := 0; i < len(local); i++ {
		if !isEmailLocalChar(local[i]) {
			return fmt.Errorf("validation: email local part %q contains invalid character %q", local, local[i])
		}
	}
	return nil
}

// isEmailLocalChar reports whether c is allowed in a simplified email local
// part.
func isEmailLocalChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '.' || c == '-' ||
		c == '_' || c == '+'
}

// ValidateHash reports whether s is a valid lowercase hexadecimal digest for
// hashType: 32 characters for MD5, 40 for SHA-1, and 64 for SHA-256.
func ValidateHash(hashType types.IOCType, s string) error {
	var wantLen int
	switch hashType {
	case types.IOCTypeMD5:
		wantLen = 32
	case types.IOCTypeSHA1:
		wantLen = 40
	case types.IOCTypeSHA256:
		wantLen = 64
	default:
		return fmt.Errorf("validation: unsupported hash type %q", hashType)
	}
	if len(s) != wantLen {
		return fmt.Errorf("validation: %s hash must be %d hex characters, got %d", hashType, wantLen, len(s))
	}
	if !IsLowercaseHex(s) {
		return fmt.Errorf("validation: %s hash must be lowercase hexadecimal", hashType)
	}
	return nil
}

// ValidateRequestSize reports whether len(body) is within maxBytes. A negative
// maxBytes is treated as a programming error.
func ValidateRequestSize(body []byte, maxBytes int) error {
	if maxBytes < 0 {
		return fmt.Errorf("validation: maxBytes must be non-negative, got %d", maxBytes)
	}
	if len(body) > maxBytes {
		return fmt.Errorf("validation: request body size %d exceeds maximum %d bytes", len(body), maxBytes)
	}
	return nil
}

// ValidateStringLength reports whether the length of s falls within
// [minLen, maxLen]. A negative minLen or a maxLen smaller than minLen is
// treated as a programming error.
func ValidateStringLength(s string, minLen, maxLen int) error {
	if minLen < 0 {
		return fmt.Errorf("validation: min must be non-negative, got %d", minLen)
	}
	if maxLen < minLen {
		return fmt.Errorf("validation: max (%d) must be >= min (%d)", maxLen, minLen)
	}
	n := len(s)
	if n < minLen {
		return fmt.Errorf("validation: string length %d is below minimum %d", n, minLen)
	}
	if n > maxLen {
		return fmt.Errorf("validation: string length %d exceeds maximum %d", n, maxLen)
	}
	return nil
}

// IsLowercaseHex reports whether s is non-empty and consists only of lowercase
// hexadecimal characters (0-9, a-f).
func IsLowercaseHex(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
