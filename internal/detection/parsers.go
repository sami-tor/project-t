package detection

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

// parsedURL is a lightweight representation of a parsed URL used internally
// for validation and canonicalization.
type parsedURL struct {
	scheme   string
	host     string
	port     string
	path     string
	rawQuery string
}

// parseURL parses rawURL into a parsedURL struct, normalizing the scheme to
// lowercase. It returns an error if the URL is not absolute.
func parseURL(rawURL string) (parsedURL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return parsedURL{}, err
	}
	if u.Scheme == "" {
		return parsedURL{}, errors.New("detection: URL is not absolute")
	}
	host := u.Hostname()
	port := u.Port()
	return parsedURL{
		scheme:   strings.ToLower(u.Scheme),
		host:     host,
		port:     port,
		path:     u.Path,
		rawQuery: u.RawQuery,
	}, nil
}

// ParseIPv4 validates, canonicalizes, and checks s for bogon ranges. It
// returns a DetectionResult with the canonical IPv4 form or an error if the
// input is invalid or a bogon.
func ParseIPv4(s string) (*DetectionResult, error) {
	if err := ValidateIPv4(s); err != nil {
		return nil, err
	}
	addr, _ := netip.ParseAddr(s)
	canonical := addr.String()
	if !addr.Is4() {
		return nil, fmt.Errorf("detection: %q is not an IPv4 address", s)
	}
	if IsBogonIP(canonical) {
		return nil, fmt.Errorf("detection: IPv4 address %q is a bogon (non-globally-routable)", s)
	}
	return &DetectionResult{
		Type:       TypeIPv4,
		Value:      canonical,
		Original:   s,
		Confidence: 1.0,
	}, nil
}

// ParseIPv6 validates and canonicalizes s into the standard compressed IPv6
// form. Unlike IPv4, bogon IPv6 addresses are accepted (e.g., loopback) and
// flagged via a reduced confidence score.
func ParseIPv6(s string) (*DetectionResult, error) {
	if err := ValidateIPv6(s); err != nil {
		return nil, err
	}
	addr, _ := netip.ParseAddr(s)
	canonical := addr.String()
	confidence := 1.0
	if IsBogonIP(canonical) {
		confidence = 0.5
	}
	return &DetectionResult{
		Type:       TypeIPv6,
		Value:      canonical,
		Original:   s,
		Confidence: confidence,
	}, nil
}

// ParseDomain validates, lowercases, and canonicalizes s. Trailing dots are
// stripped and the result is checked against the public suffix list. A domain
// that is itself a public suffix is rejected.
func ParseDomain(s string) (*DetectionResult, error) {
	// Strip trailing dot before validation, per docs §8.2 canonicalization.
	trimmed := strings.TrimSuffix(s, ".")
	if err := ValidateDomain(trimmed); err != nil {
		return nil, err
	}
	canonical := strings.ToLower(trimmed)
	if IsPublicSuffix(canonical) {
		return nil, fmt.Errorf("detection: %q is a public suffix, not a registrable domain", s)
	}
	return &DetectionResult{
		Type:       TypeDomain,
		Value:      canonical,
		Original:   s,
		Confidence: 1.0,
	}, nil
}

// ParseURL validates s, enforces the scheme allowlist (http, https, ftp),
// lowercases the scheme and host, strips default ports (:80 for http, :443
// for https, :21 for ftp), and preserves the path and query.
func ParseURL(s string) (*DetectionResult, error) {
	if err := ValidateURL(s); err != nil {
		return nil, err
	}
	p, _ := parseURL(s)

	// Strip default ports.
	host := p.host
	switch {
	case p.scheme == "http" && p.port == "80":
		// default port — strip
	case p.scheme == "https" && p.port == "443":
		// default port — strip
	case p.scheme == "ftp" && p.port == "21":
		// default port — strip
	case p.port != "":
		host = host + ":" + p.port
	}

	host = strings.ToLower(host)
	path := p.path
	if path == "" {
		path = "/"
	}

	var canonical strings.Builder
	canonical.WriteString(p.scheme)
	canonical.WriteString("://")
	canonical.WriteString(host)
	canonical.WriteString(path)
	if p.rawQuery != "" {
		canonical.WriteByte('?')
		canonical.WriteString(p.rawQuery)
	}

	return &DetectionResult{
		Type:       TypeURL,
		Value:      canonical.String(),
		Original:   s,
		Confidence: 1.0,
	}, nil
}

// ParseEmail validates s and canonicalizes it by lowercasing the domain part.
// The local part is preserved as-is (case-sensitive per RFC 5321 in practice).
func ParseEmail(s string) (*DetectionResult, error) {
	if err := ValidateEmail(s); err != nil {
		return nil, err
	}
	at := strings.LastIndex(s, "@")
	local := s[:at]
	domain := strings.ToLower(s[at+1:])
	canonical := local + "@" + domain
	return &DetectionResult{
		Type:       TypeEmail,
		Value:      canonical,
		Original:   s,
		Confidence: 1.0,
	}, nil
}

// ParseHash detects the hash algorithm from the length of s (32 = MD5,
// 40 = SHA-1, 64 = SHA-256), validates it, and returns a DetectionResult with
// the lowercase canonical form.
func ParseHash(s string) (*DetectionResult, error) {
	switch len(s) {
	case 32:
		if err := ValidateHash(s, TypeHashMD5); err != nil {
			return nil, err
		}
		return &DetectionResult{
			Type:       TypeHashMD5,
			Value:      strings.ToLower(s),
			Original:   s,
			Confidence: 1.0,
		}, nil
	case 40:
		if err := ValidateHash(s, TypeHashSHA1); err != nil {
			return nil, err
		}
		return &DetectionResult{
			Type:       TypeHashSHA1,
			Value:      strings.ToLower(s),
			Original:   s,
			Confidence: 1.0,
		}, nil
	case 64:
		if err := ValidateHash(s, TypeHashSHA256); err != nil {
			return nil, err
		}
		return &DetectionResult{
			Type:       TypeHashSHA256,
			Value:      strings.ToLower(s),
			Original:   s,
			Confidence: 1.0,
		}, nil
	default:
		return nil, fmt.Errorf("detection: %q is not a recognized hash length (expected 32, 40, or 64)", s)
	}
}

// Detect auto-detects the IOC type from input by trying each parser in order
// of specificity: hash (most specific by length), IPv4, IPv6, URL, email, and
// domain. It returns the first successful DetectionResult or an error if no
// parser accepts the input.
func Detect(input string) (*DetectionResult, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, errors.New("detection: empty input")
	}

	// Try hash first: unambiguous by length and character set.
	if isHex(input) && (len(input) == 32 || len(input) == 40 || len(input) == 64) {
		if r, err := ParseHash(input); err == nil {
			return r, nil
		}
	}

	// Try IPv4.
	if r, err := ParseIPv4(input); err == nil {
		return r, nil
	}

	// Try IPv6.
	if r, err := ParseIPv6(input); err == nil {
		return r, nil
	}

	// Try URL (must have a scheme).
	if strings.Contains(input, "://") {
		if r, err := ParseURL(input); err == nil {
			return r, nil
		}
	}

	// Try email (must contain @).
	if strings.Contains(input, "@") {
		if r, err := ParseEmail(input); err == nil {
			return r, nil
		}
	}

	// Try domain.
	if r, err := ParseDomain(input); err == nil {
		return r, nil
	}

	return nil, fmt.Errorf("detection: could not detect IOC type for %q", input)
}
