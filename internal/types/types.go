package types

// IOCType classifies the kind of an indicator of compromise.
type IOCType string

const (
	// IOCTypeIPv4 is an IPv4 address indicator.
	IOCTypeIPv4 IOCType = "ipv4"
	// IOCTypeIPv6 is an IPv6 address indicator.
	IOCTypeIPv6 IOCType = "ipv6"
	// IOCTypeDomain is a domain name indicator.
	IOCTypeDomain IOCType = "domain"
	// IOCTypeURL is a uniform resource locator indicator.
	IOCTypeURL IOCType = "url"
	// IOCTypeEmail is an email address indicator.
	IOCTypeEmail IOCType = "email"
	// IOCTypeMD5 is an MD5 file hash indicator.
	IOCTypeMD5 IOCType = "md5"
	// IOCTypeSHA1 is a SHA-1 file hash indicator.
	IOCTypeSHA1 IOCType = "sha1"
	// IOCTypeSHA256 is a SHA-256 file hash indicator.
	IOCTypeSHA256 IOCType = "sha256"
)

// Verdict expresses the assessed disposition of an indicator.
type Verdict string

const (
	// VerdictBenign indicates the indicator is assessed as not malicious.
	VerdictBenign Verdict = "benign"
	// VerdictSuspicious indicates the indicator is likely malicious but
	// unconfirmed.
	VerdictSuspicious Verdict = "suspicious"
	// VerdictMalicious indicates the indicator is confirmed malicious.
	VerdictMalicious Verdict = "malicious"
	// VerdictUnknown indicates the indicator has not yet been assessed.
	VerdictUnknown Verdict = "unknown"
)

// Severity ranks the impact of an indicator on a five-point scale.
type Severity string

const (
	// SeverityInfo is informational severity.
	SeverityInfo Severity = "info"
	// SeverityLow is low severity.
	SeverityLow Severity = "low"
	// SeverityMedium is medium severity.
	SeverityMedium Severity = "medium"
	// SeverityHigh is high severity.
	SeverityHigh Severity = "high"
	// SeverityCritical is critical severity.
	SeverityCritical Severity = "critical"
)

// TLP is a Traffic Light Protocol sharing label controlling how information
// may be redistributed.
type TLP string

const (
	// TLPClear permits unrestricted sharing of the information.
	TLPClear TLP = "clear"
	// TLPGreen restricts sharing to the community and clients.
	TLPGreen TLP = "green"
	// TLPAmber restricts sharing to the organization on a need-to-know basis.
	TLPAmber TLP = "amber"
	// TLPRed restricts sharing to the named recipients only.
	TLPRed TLP = "red"
)

// IsValidIOCType reports whether t is a recognized IOCType.
func IsValidIOCType(t IOCType) bool {
	switch t {
	case IOCTypeIPv4, IOCTypeIPv6, IOCTypeDomain, IOCTypeURL,
		IOCTypeEmail, IOCTypeMD5, IOCTypeSHA1, IOCTypeSHA256:
		return true
	default:
		return false
	}
}

// IsValidVerdict reports whether v is a recognized Verdict.
func IsValidVerdict(v Verdict) bool {
	switch v {
	case VerdictBenign, VerdictSuspicious, VerdictMalicious, VerdictUnknown:
		return true
	default:
		return false
	}
}

// IsValidSeverity reports whether s is a recognized Severity.
func IsValidSeverity(s Severity) bool {
	switch s {
	case SeverityInfo, SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical:
		return true
	default:
		return false
	}
}

// IsValidTLP reports whether t is a recognized TLP label.
func IsValidTLP(t TLP) bool {
	switch t {
	case TLPClear, TLPGreen, TLPAmber, TLPRed:
		return true
	default:
		return false
	}
}

// IOC represents a single indicator of compromise extracted from a source.
type IOC struct {
	// Type is the classification of the indicator.
	Type IOCType
	// Value is the normalized indicator value.
	Value string
	// Raw is the original representation of the indicator as observed in
	// the source, before normalization.
	Raw string
}

// Scores holds the numeric assessments attached to a normalized record.
type Scores struct {
	// Threat is the assessed threat score (0–100).
	Threat float64
	// Confidence is the confidence in the assessment (0–100).
	Confidence float64
	// Reputation is the reputation score of the indicator (0–100).
	Reputation float64
	// Evidence is the strength of supporting evidence (0–100).
	Evidence float64
}

// NormalizedRecord is the canonical, enriched representation of an indicator
// used across the data plane.
type NormalizedRecord struct {
	// IOC is the indicator this record describes.
	IOC IOC
	// Verdict is the assessed disposition of the indicator.
	Verdict Verdict
	// Severity is the impact ranking of the indicator.
	Severity Severity
	// Confidence is the overall confidence in the record (0–100).
	Confidence float64
	// Scores contains the component scores contributing to the assessment.
	Scores Scores
	// Stale indicates the record is considered outdated and should be
	// refreshed.
	Stale bool
	// NeedsHumanReview indicates the record requires analyst attention.
	NeedsHumanReview bool
	// DegradedComponents lists components that failed during enrichment.
	DegradedComponents []string
}
