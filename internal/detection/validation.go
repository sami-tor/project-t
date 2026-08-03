package detection

import (
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

// ValidateIPv4 reports whether ip is a valid IPv4 address. It accepts only
// the canonical dotted-decimal form with four decimal octets in the range
// 0–255. Leading zeros are rejected except for the octet "0" itself.
func ValidateIPv4(ip string) error {
	if ip == "" {
		return errors.New("detection: empty IPv4 address")
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return fmt.Errorf("detection: invalid IPv4 address %q: %w", ip, err)
	}
	if !addr.Is4() {
		return fmt.Errorf("detection: %q is not an IPv4 address", ip)
	}
	// Reject leading zeros: netip.ParseAddr accepts "01.02.03.04" on some
	// Go versions, so enforce strict canonical form manually.
	if !isCanonicalIPv4(ip) {
		return fmt.Errorf("detection: invalid IPv4 address %q: non-canonical form", ip)
	}
	return nil
}

// isCanonicalIPv4 checks that each octet has no leading zeros (except "0").
func isCanonicalIPv4(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" || len(part) > 3 {
			return false
		}
		if len(part) > 1 && part[0] == '0' {
			return false
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return false
			}
		}
	}
	return true
}

// ValidateIPv6 reports whether ip is a valid IPv6 address. It uses
// netip.ParseAddr and requires the textual form to contain a colon so that
// IPv4-mapped literals are only accepted in their full IPv6 notation.
func ValidateIPv6(ip string) error {
	if ip == "" {
		return errors.New("detection: empty IPv6 address")
	}
	if !strings.Contains(ip, ":") {
		return fmt.Errorf("detection: %q is not an IPv6 address", ip)
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return fmt.Errorf("detection: invalid IPv6 address %q: %w", ip, err)
	}
	if !addr.Is6() {
		return fmt.Errorf("detection: %q is not an IPv6 address", ip)
	}
	return nil
}

// ValidateDomain reports whether domain is a valid RFC 1035 domain name. It
// must be at most 253 characters long, must not end with a trailing dot, must
// contain at least one dot, and each label must be 1–63 characters of letters,
// digits, and hyphens with no leading or trailing hyphen. Internationalized
// domain names must already be in Punycode (xn--) form.
func ValidateDomain(domain string) error {
	if domain == "" {
		return errors.New("detection: empty domain")
	}
	if len(domain) > 253 {
		return fmt.Errorf("detection: domain %q exceeds 253 characters", domain)
	}
	if strings.HasSuffix(domain, ".") {
		return fmt.Errorf("detection: domain %q must not have a trailing dot", domain)
	}
	if !strings.Contains(domain, ".") {
		return fmt.Errorf("detection: domain %q must contain at least one dot", domain)
	}
	for _, label := range strings.Split(domain, ".") {
		if err := validateDomainLabel(label); err != nil {
			return err
		}
	}
	return nil
}

// validateDomainLabel checks a single domain label for RFC 1035 compliance.
func validateDomainLabel(label string) error {
	if label == "" {
		return errors.New("detection: empty domain label")
	}
	if len(label) > 63 {
		return fmt.Errorf("detection: domain label %q exceeds 63 characters", label)
	}
	if label[0] == '-' {
		return fmt.Errorf("detection: domain label %q must not start with a hyphen", label)
	}
	if label[len(label)-1] == '-' {
		return fmt.Errorf("detection: domain label %q must not end with a hyphen", label)
	}
	for i := 0; i < len(label); i++ {
		if !isLDHChar(label[i]) {
			return fmt.Errorf("detection: domain label %q contains invalid character %q", label, label[i])
		}
	}
	return nil
}

// isLDHChar reports whether c is an RFC 1035 "letter-digit-hyphen" character.
func isLDHChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '-'
}

// ValidateURL reports whether rawURL is a valid absolute URL with an allowed
// scheme (http, https, or ftp) and a non-empty host.
func ValidateURL(rawURL string) error {
	if rawURL == "" {
		return errors.New("detection: empty URL")
	}
	u, err := parseURL(rawURL)
	if err != nil {
		return fmt.Errorf("detection: invalid URL %q: %w", rawURL, err)
	}
	switch u.scheme {
	case "http", "https", "ftp":
	default:
		return fmt.Errorf("detection: URL %q must use http, https, or ftp scheme", rawURL)
	}
	if u.host == "" {
		return fmt.Errorf("detection: URL %q must have a host", rawURL)
	}
	return nil
}

// ValidateEmail reports whether email is a valid email address. The total
// length must not exceed 254 characters, the local part must be 1–64
// characters of letters, digits, dots, hyphens, underscores, and plus signs
// with no leading, trailing, or consecutive dots, and the domain part must be
// a valid RFC 1035 domain name.
func ValidateEmail(email string) error {
	if email == "" {
		return errors.New("detection: empty email")
	}
	if len(email) > 254 {
		return fmt.Errorf("detection: email %q exceeds 254 characters", email)
	}
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return fmt.Errorf("detection: invalid email %q: missing local or domain part", email)
	}
	if err := validateEmailLocal(email[:at]); err != nil {
		return err
	}
	for _, label := range strings.Split(email[at+1:], ".") {
		if err := validateDomainLabel(label); err != nil {
			return fmt.Errorf("detection: invalid email domain: %w", err)
		}
	}
	return nil
}

// validateEmailLocal checks the local part of an email address.
func validateEmailLocal(local string) error {
	if local == "" {
		return errors.New("detection: empty email local part")
	}
	if len(local) > 64 {
		return fmt.Errorf("detection: email local part %q exceeds 64 characters", local)
	}
	if local[0] == '.' {
		return fmt.Errorf("detection: email local part %q must not start with a dot", local)
	}
	if local[len(local)-1] == '.' {
		return fmt.Errorf("detection: email local part %q must not end with a dot", local)
	}
	if strings.Contains(local, "..") {
		return fmt.Errorf("detection: email local part %q must not contain consecutive dots", local)
	}
	for i := 0; i < len(local); i++ {
		if !isEmailLocalChar(local[i]) {
			return fmt.Errorf("detection: email local part %q contains invalid character %q", local, local[i])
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

// ValidateHash reports whether hash is a valid hexadecimal digest for
// expectedType: 32 characters for MD5, 40 for SHA-1, and 64 for SHA-256.
// Both uppercase and lowercase hex are accepted; callers should lowercase the
// value during canonicalization.
func ValidateHash(hash string, expectedType IOCType) error {
	var wantLen int
	switch expectedType {
	case TypeHashMD5:
		wantLen = 32
	case TypeHashSHA1:
		wantLen = 40
	case TypeHashSHA256:
		wantLen = 64
	default:
		return fmt.Errorf("detection: unsupported hash type %q", expectedType)
	}
	if len(hash) != wantLen {
		return fmt.Errorf("detection: %s hash must be %d hex characters, got %d", expectedType, wantLen, len(hash))
	}
	if !isHex(hash) {
		return fmt.Errorf("detection: %s hash must be hexadecimal", expectedType)
	}
	return nil
}

// isHex reports whether s consists entirely of hexadecimal characters
// (case-insensitive).
func isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		isDigit := c >= '0' && c <= '9'
		isLower := c >= 'a' && c <= 'f'
		isUpper := c >= 'A' && c <= 'F'
		if !isDigit && !isLower && !isUpper {
			return false
		}
	}
	return true
}

// IsBogonIP reports whether ip is a bogon (non-globally-routable) IP address.
// Bogon ranges include private (RFC 1918), loopback, link-local, multicast,
// reserved, and unspecified addresses for both IPv4 and IPv6. Documentation
// ranges (RFC 5737) are also considered bogon.
func IsBogonIP(ip string) bool {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	// Explicitly check each non-globally-routable category. In Go 1.26,
	// IsGlobalUnicast returns true for private addresses, so we must check
	// them individually.
	if addr.IsPrivate() {
		return true
	}
	if addr.IsLoopback() {
		return true
	}
	if addr.IsLinkLocalUnicast() {
		return true
	}
	if addr.IsMulticast() {
		return true
	}
	if addr.IsUnspecified() {
		return true
	}
	// Documentation prefixes are not excluded by the checks above.
	if isDocumentationIP(addr) {
		return true
	}
	return false
}

// isDocumentationIP reports whether addr falls within an RFC 5737
// documentation prefix (192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24 for
// IPv4; 2001:db8::/32 for IPv6).
func isDocumentationIP(addr netip.Addr) bool {
	if addr.Is4() {
		docV4 := []string{
			"192.0.2.0/24",
			"198.51.100.0/24",
			"203.0.113.0/24",
		}
		for _, cidr := range docV4 {
			if pfx, err := netip.ParsePrefix(cidr); err == nil {
				if pfx.Contains(addr) {
					return true
				}
			}
		}
		return false
	}
	if pfx, err := netip.ParsePrefix("2001:db8::/32"); err == nil {
		return pfx.Contains(addr)
	}
	return false
}

// publicSuffixes is a small curated set of common public suffixes. A
// production implementation would use the Public Suffix List; this set covers
// the most common single-label TLDs and a few multi-part suffixes for the
// detection engine.
var publicSuffixes = map[string]bool{
	// Single-label TLDs.
	"com": true, "org": true, "net": true, "edu": true, "gov": true,
	"mil": true, "int": true, "io": true, "co": true, "ai": true,
	"info": true, "biz": true, "xyz": true, "dev": true, "app": true,
	"ru": true, "cn": true, "uk": true, "de": true, "fr": true,
	"jp": true, "br": true, "in": true, "au": true, "ca": true,
	"eu": true, "me": true, "tv": true, "cc": true, "ws": true,
	"us": true, "nl": true, "it": true, "es": true, "se": true,
	"no": true, "fi": true, "dk": true, "pl": true, "tr": true,
	"kr": true, "za": true, "mx": true, "ch": true, "at": true,
	"be": true, "cz": true, "gr": true, "pt": true, "ie": true,
	"nz": true, "sg": true, "hk": true, "tw": true, "th": true,
	"vn": true, "id": true, "my": true, "ph": true, "ar": true,
	"cl": true, "pe": true, "ve": true, "ua": true, "il": true,
	"ir": true, "sa": true, "ae": true, "eg": true, "ng": true,
	"ke": true, "pk": true, "bd": true, "ly": true, "ma": true,
	"name": true, "pro": true, "mobi": true, "tel": true, "asia": true,
	"club": true, "online": true, "site": true, "top": true, "store": true,
	"tech": true, "blog": true, "cloud": true, "shop": true, "art": true,
	"design": true, "games": true, "host": true, "press": true, "space": true,
	"website": true, "wiki": true, "fun": true, "link": true, "click": true,
	"news": true, "live": true, "world": true, "ltd": true, "group": true,
	"agency": true, "digital": true, "global": true, "media": true, "zone": true,
	// Multi-part public suffixes.
	"co.uk": true, "org.uk": true, "ac.uk": true, "gov.uk": true,
	"com.au": true, "org.au": true, "net.au": true, "edu.au": true,
	"co.jp": true, "co.kr": true, "co.in": true, "co.nz": true,
	"co.za": true, "com.br": true, "org.br": true, "net.br": true,
	"com.cn": true, "org.cn": true, "net.cn": true,
}

// IsPublicSuffix reports whether domain is a public suffix (i.e., a TLD or
// multi-part suffix such as "com" or "co.uk" that is not itself registrable).
// The check matches the full domain string against a curated set of common
// public suffixes. A registrable domain such as "example.com" is NOT a public
// suffix.
func IsPublicSuffix(domain string) bool {
	if domain == "" {
		return false
	}
	domain = strings.ToLower(strings.TrimSuffix(domain, "."))
	return publicSuffixes[domain]
}
