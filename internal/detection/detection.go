// Package detection provides IOC (Indicator of Compromise) detection,
// parsing, validation, and normalization for the Project-T platform.
//
// The package exposes pure-Go parsers for IPv4, IPv6, domain, URL, email, and
// file-hash indicators, an auto-detection entry point (Detect), validation
// rules with bogon and public-suffix awareness, and a normalization engine
// that maps provider responses into the universal schema defined in
// docs/08-normalization-engine.md.
//
// All functions are pure, allocation-light where practical, and free of global
// mutable state. The package depends only on the Go standard library.
package detection

// IOCType represents the type of an indicator of compromise.
type IOCType string

const (
	// TypeIPv4 is an IPv4 address indicator.
	TypeIPv4 IOCType = "ipv4"
	// TypeIPv6 is an IPv6 address indicator.
	TypeIPv6 IOCType = "ipv6"
	// TypeDomain is a domain name indicator.
	TypeDomain IOCType = "domain"
	// TypeURL is a uniform resource locator indicator.
	TypeURL IOCType = "url"
	// TypeEmail is an email address indicator.
	TypeEmail IOCType = "email"
	// TypeHashMD5 is an MD5 file hash indicator.
	TypeHashMD5 IOCType = "hash_md5"
	// TypeHashSHA1 is a SHA-1 file hash indicator.
	TypeHashSHA1 IOCType = "hash_sha1"
	// TypeHashSHA256 is a SHA-256 file hash indicator.
	TypeHashSHA256 IOCType = "hash_sha256"
)

// DetectionResult is the output of IOC detection. It captures the detected
// type, the canonicalized value, the original input, and a confidence score
// in the range [0.0, 1.0].
type DetectionResult struct {
	// Type is the classification of the detected indicator.
	Type IOCType
	// Value is the canonicalized form of the indicator.
	Value string
	// Original is the original input string before canonicalization.
	Original string
	// Confidence is the detection confidence in the range [0.0, 1.0].
	Confidence float64
}
