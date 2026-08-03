package detection

import (
	"strings"
	"testing"
	"time"
)

func TestParseIPv4(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantVal string
		wantErr bool
	}{
		{"valid", "8.8.8.8", "8.8.8.8", false},
		{"valid canonical", "1.2.3.4", "1.2.3.4", false},
		{"valid zero octet", "10.0.0.0", "", true}, // bogon (private)
		{"empty", "", "", true},
		{"three octets", "1.2.3", "", true},
		{"five octets", "1.2.3.4.5", "", true},
		{"out of range", "256.1.1.1", "", true},
		{"leading zero", "01.02.03.04", "", true},
		{"non-digit", "1.2.3.a", "", true},
		{"loopback", "127.0.0.1", "", true}, // bogon
		{"private 192.168", "192.168.1.1", "", true},
		{"private 172.16", "172.16.0.1", "", true},
		{"link-local", "169.254.1.1", "", true},
		{"documentation", "192.0.2.1", "", true}, // bogon (doc range)
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ParseIPv4(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseIPv4(%q) expected error, got nil (value=%q)", tc.input, res.Value)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseIPv4(%q) unexpected error: %v", tc.input, err)
			}
			if res.Type != TypeIPv4 {
				t.Fatalf("ParseIPv4(%q) type = %q, want %q", tc.input, res.Type, TypeIPv4)
			}
			if res.Value != tc.wantVal {
				t.Fatalf("ParseIPv4(%q) value = %q, want %q", tc.input, res.Value, tc.wantVal)
			}
			if res.Original != tc.input {
				t.Fatalf("ParseIPv4(%q) original = %q, want %q", tc.input, res.Original, tc.input)
			}
			if res.Confidence != 1.0 {
				t.Fatalf("ParseIPv4(%q) confidence = %v, want 1.0", tc.input, res.Confidence)
			}
		})
	}
}

func TestParseIPv6(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantVal     string
		wantErr     bool
		wantConfLte float64 // confidence should be <= this
	}{
		{"valid full", "2001:0db8:0000:0000:0000:0000:0000:0001", "2001:db8::1", false, 0.5},
		{"valid compressed", "2001:db8::1", "2001:db8::1", false, 0.5},
		{"valid global", "2606:4700:4700::1111", "2606:4700:4700::1111", false, 1.0},
		{"loopback", "::1", "::1", false, 0.5},
		{"empty", "", "", true, 0},
		{"no colon", "1.2.3.4", "", true, 0},
		{"invalid", "2001:zzzz::1", "", true, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ParseIPv6(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseIPv6(%q) expected error, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseIPv6(%q) unexpected error: %v", tc.input, err)
			}
			if res.Type != TypeIPv6 {
				t.Fatalf("ParseIPv6(%q) type = %q, want %q", tc.input, res.Type, TypeIPv6)
			}
			if res.Value != tc.wantVal {
				t.Fatalf("ParseIPv6(%q) value = %q, want %q", tc.input, res.Value, tc.wantVal)
			}
			if res.Confidence > tc.wantConfLte {
				t.Fatalf("ParseIPv6(%q) confidence = %v, want <= %v", tc.input, res.Confidence, tc.wantConfLte)
			}
		})
	}
}

func TestParseDomain(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantVal string
		wantErr bool
	}{
		{"valid", "example.com", "example.com", false},
		{"uppercase", "Example.COM", "example.com", false},
		{"trailing dot", "example.com.", "example.com", false}, //nolint:testify // trailing dot is stripped
		{"subdomain", "a.b.example.com", "a.b.example.com", false},
		{"punycode", "xn--fsq.com", "xn--fsq.com", false},
		{"empty", "", "", true},
		{"no dot", "localhost", "", true},
		{"trailing dot only", ".", "", true},
		{"public suffix", "com", "", true},
		{"public suffix org", "org", "", true},
		{"label too long", "a" + strings.Repeat("x", 63) + ".com", "", true},
		{"leading hyphen", "-example.com", "", true},
		{"trailing hyphen", "example-.com", "", true},
		{"invalid char", "exa mple.com", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ParseDomain(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseDomain(%q) expected error, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseDomain(%q) unexpected error: %v", tc.input, err)
			}
			if res.Type != TypeDomain {
				t.Fatalf("ParseDomain(%q) type = %q, want %q", tc.input, res.Type, TypeDomain)
			}
			if res.Value != tc.wantVal {
				t.Fatalf("ParseDomain(%q) value = %q, want %q", tc.input, res.Value, tc.wantVal)
			}
		})
	}
}

func TestParseURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantVal string
		wantErr bool
	}{
		{"http default port", "http://example.com:80/path", "http://example.com/path", false},
		{"https default port", "https://example.com:443/path", "https://example.com/path", false},
		{"ftp default port", "ftp://example.com:21/file", "ftp://example.com/file", false},
		{"http no port", "http://example.com/path", "http://example.com/path", false},
		{"https with query", "https://example.com/search?q=1", "https://example.com/search?q=1", false},
		{"uppercase scheme", "HTTP://Example.COM/", "http://example.com/", false},
		{"non-default port", "http://example.com:8080/path", "http://example.com:8080/path", false},
		{"root path added", "http://example.com", "http://example.com/", false},
		{"empty", "", "", true},
		{"file scheme", "file:///etc/passwd", "", true},
		{"javascript scheme", "javascript:alert(1)", "", true},
		{"no scheme", "example.com/path", "", true},
		{"no host", "http:///path", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ParseURL(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseURL(%q) expected error, got nil (value=%q)", tc.input, res.Value)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseURL(%q) unexpected error: %v", tc.input, err)
			}
			if res.Type != TypeURL {
				t.Fatalf("ParseURL(%q) type = %q, want %q", tc.input, res.Type, TypeURL)
			}
			if res.Value != tc.wantVal {
				t.Fatalf("ParseURL(%q) value = %q, want %q", tc.input, res.Value, tc.wantVal)
			}
		})
	}
}

func TestParseEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantVal string
		wantErr bool
	}{
		{"valid", "user@example.com", "user@example.com", false},
		{"uppercase domain", "user@Example.COM", "user@example.com", false},
		{"with plus", "user+tag@example.com", "user+tag@example.com", false},
		{"with dots", "first.last@example.com", "first.last@example.com", false},
		{"empty", "", "", true},
		{"no at", "userexample.com", "", true},
		{"leading at", "@example.com", "", true},
		{"trailing at", "user@", "", true},
		{"consecutive dots local", "user..name@example.com", "", true},
		{"leading dot local", ".user@example.com", "", true},
		{"invalid char local", "us er@example.com", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ParseEmail(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseEmail(%q) expected error, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseEmail(%q) unexpected error: %v", tc.input, err)
			}
			if res.Type != TypeEmail {
				t.Fatalf("ParseEmail(%q) type = %q, want %q", tc.input, res.Type, TypeEmail)
			}
			if res.Value != tc.wantVal {
				t.Fatalf("ParseEmail(%q) value = %q, want %q", tc.input, res.Value, tc.wantVal)
			}
		})
	}
}

func TestParseHash(t *testing.T) {
	md5 := "d41d8cd98f00b204e9800998ecf8427e"
	sha1 := "da39a3ee5e6b4b0d3255bfef95601890afd80709"
	sha256 := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	sha256Upper := "E3B0C44298FC1C149AFBF4C8996FB92427AE41E4649B934CA495991B7852B855"

	tests := []struct {
		name     string
		input    string
		wantType IOCType
		wantVal  string
		wantErr  bool
	}{
		{"md5", md5, TypeHashMD5, md5, false},
		{"sha1", sha1, TypeHashSHA1, sha1, false},
		{"sha256", sha256, TypeHashSHA256, sha256, false},
		{"sha256 uppercase", sha256Upper, TypeHashSHA256, sha256, false},
		{"empty", "", "", "", true},
		{"wrong length", "abc123", "", "", true},
		{"non-hex 32", "g" + "0123456789abcdef0123456789abcde", "", "", true},
		{"non-hex 40", "g" + "0123456789abcdef0123456789abcdef01234567", "", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ParseHash(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseHash(%q) expected error, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseHash(%q) unexpected error: %v", tc.input, err)
			}
			if res.Type != tc.wantType {
				t.Fatalf("ParseHash(%q) type = %q, want %q", tc.input, res.Type, tc.wantType)
			}
			if res.Value != tc.wantVal {
				t.Fatalf("ParseHash(%q) value = %q, want %q", tc.input, res.Value, tc.wantVal)
			}
		})
	}
}

func TestDetect(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantType IOCType
		wantErr  bool
	}{
		{"ipv4", "8.8.8.8", TypeIPv4, false},
		{"ipv6", "2606:4700:4700::1111", TypeIPv6, false},
		{"domain", "example.com", TypeDomain, false},
		{"url", "https://example.com/path", TypeURL, false},
		{"email", "user@example.com", TypeEmail, false},
		{"md5", "d41d8cd98f00b204e9800998ecf8427e", TypeHashMD5, false},
		{"sha1", "da39a3ee5e6b4b0d3255bfef95601890afd80709", TypeHashSHA1, false},
		{"sha256", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", TypeHashSHA256, false},
		{"empty", "", "", true},
		{"whitespace", "   ", "", true},
		{"garbage", "!!!not-an-ioc!!!", "", true},
		{"trims spaces", "  8.8.8.8  ", TypeIPv4, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Detect(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Detect(%q) expected error, got nil (type=%q)", tc.input, res.Type)
				}
				return
			}
			if err != nil {
				t.Fatalf("Detect(%q) unexpected error: %v", tc.input, err)
			}
			if res.Type != tc.wantType {
				t.Fatalf("Detect(%q) type = %q, want %q", tc.input, res.Type, tc.wantType)
			}
		})
	}
}

func TestIsBogonIP(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{"public", "8.8.8.8", false},
		{"private 10", "10.0.0.1", true},
		{"private 172", "172.16.0.1", true},
		{"private 192.168", "192.168.1.1", true},
		{"loopback", "127.0.0.1", true},
		{"link-local", "169.254.1.1", true},
		{"doc 192.0.2", "192.0.2.1", true},
		{"doc 198.51.100", "198.51.100.1", true},
		{"doc 203.0.113", "203.0.113.1", true},
		{"ipv6 loopback", "::1", true},
		{"ipv6 link-local", "fe80::1", true},
		{"ipv6 doc", "2001:db8::1", true},
		{"ipv6 public", "2606:4700:4700::1111", false},
		{"invalid", "not-an-ip", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsBogonIP(tc.ip); got != tc.want {
				t.Fatalf("IsBogonIP(%q) = %v, want %v", tc.ip, got, tc.want)
			}
		})
	}
}

func TestIsPublicSuffix(t *testing.T) {
	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{"com", "com", true},
		{"org", "org", true},
		{"net", "net", true},
		{"io", "io", true},
		{"empty", "", false},
		{"registrable", "example.com", false},
		{"subdomain", "a.b.example.com", false},
		{"trailing dot", "com.", true},
		{"uppercase", "COM", true},
		{"unknown tld", "zzz", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsPublicSuffix(tc.domain); got != tc.want {
				t.Fatalf("IsPublicSuffix(%q) = %v, want %v", tc.domain, got, tc.want)
			}
		})
	}
}

func TestValidateIPv4(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "8.8.8.8", false},
		{"empty", "", true},
		{"leading zero", "01.01.01.01", true},
		{"out of range", "999.1.1.1", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateIPv4(tc.input)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateIPv4(%q) expected error", tc.input)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateIPv4(%q) unexpected error: %v", tc.input, err)
			}
		})
	}
}

func TestValidateIPv6(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "2001:db8::1", false},
		{"empty", "", true},
		{"no colon", "1.2.3.4", true},
		{"invalid", "2001:zzzz::1", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateIPv6(tc.input)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateIPv6(%q) expected error", tc.input)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateIPv6(%q) unexpected error: %v", tc.input, err)
			}
		})
	}
}

func TestValidateDomain(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "example.com", false},
		{"empty", "", true},
		{"no dot", "localhost", true},
		{"trailing dot", "example.com.", true},
		{"too long", strings.Repeat("a", 254), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDomain(tc.input)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateDomain(%q) expected error", tc.input)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateDomain(%q) unexpected error: %v", tc.input, err)
			}
		})
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid http", "http://example.com/", false},
		{"valid https", "https://example.com/", false},
		{"valid ftp", "ftp://example.com/file", false},
		{"empty", "", true},
		{"file scheme", "file:///etc/passwd", true},
		{"no scheme", "example.com/path", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateURL(tc.input)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateURL(%q) expected error", tc.input)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateURL(%q) unexpected error: %v", tc.input, err)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "user@example.com", false},
		{"empty", "", true},
		{"no at", "userexample.com", true},
		{"too long", strings.Repeat("a", 255) + "@b.com", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateEmail(tc.input)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateEmail(%q) expected error", tc.input)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateEmail(%q) unexpected error: %v", tc.input, err)
			}
		})
	}
}

func TestValidateHash(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedType IOCType
		wantErr      bool
	}{
		{"md5 valid", "d41d8cd98f00b204e9800998ecf8427e", TypeHashMD5, false},
		{"sha1 valid", "da39a3ee5e6b4b0d3255bfef95601890afd80709", TypeHashSHA1, false},
		{"sha256 valid", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", TypeHashSHA256, false},
		{"md5 wrong len", "abc", TypeHashMD5, true},
		{"unknown type", "abc", IOCType("unknown"), true},
		{"non-hex", "g" + "0123456789abcdef0123456789abcde", TypeHashMD5, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateHash(tc.input, tc.expectedType)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateHash(%q, %q) expected error", tc.input, tc.expectedType)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateHash(%q, %q) unexpected error: %v", tc.input, tc.expectedType, err)
			}
		})
	}
}

func TestSourceConfidenceCompute(t *testing.T) {
	tests := []struct {
		name string
		sc   SourceConfidence
		want float64
	}{
		{"full", SourceConfidence{0.9, 1.0, 1.0}, 0.9},
		{"decayed", SourceConfidence{0.9, 0.5, 1.0}, 0.45},
		{"agreement boost", SourceConfidence{0.6, 1.0, 1.3}, 0.78},
		{"clamp high", SourceConfidence{1.0, 1.0, 2.0}, 1.0},
		{"clamp low", SourceConfidence{0.0, 1.0, 1.0}, 0.0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.sc.Compute()
			if got != tc.want {
				t.Fatalf("Compute() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvidenceMergerDedup(t *testing.T) {
	now := time.Now()
	later := now.Add(1 * time.Hour)

	tests := []struct {
		name     string
		evidence []Evidence
		wantLen  int
	}{
		{
			"no duplicates",
			[]Evidence{
				{Field: "geo.cc", Value: "US", Source: "providerA"},
				{Field: "reputation.score", Value: "10", Source: "providerA"},
			},
			2,
		},
		{
			"same field different source kept",
			[]Evidence{
				{Field: "geo.cc", Value: "US", Source: "providerA"},
				{Field: "geo.cc", Value: "US", Source: "providerB"},
			},
			2,
		},
		{
			"same field same source merged",
			[]Evidence{
				{Field: "geo.cc", Value: "US", Source: "providerA", ObservedAt: now},
				{Field: "geo.cc", Value: "US", Source: "providerA", ObservedAt: later},
			},
			1,
		},
		{
			"empty input",
			[]Evidence{},
			0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			merger := &EvidenceMerger{}
			merged := merger.MergeEvidence(tc.evidence)
			if len(merged) != tc.wantLen {
				t.Fatalf("MergeEvidence() len = %d, want %d", len(merged), tc.wantLen)
			}
		})
	}
}

func TestEvidenceMergerKeepsLatest(t *testing.T) {
	now := time.Now()
	later := now.Add(2 * time.Hour)

	merger := &EvidenceMerger{}
	merger.Add(&Evidence{Field: "geo.cc", Value: "US", Source: "pA", ObservedAt: now})
	merger.Add(&Evidence{Field: "geo.cc", Value: "US", Source: "pA", ObservedAt: later})

	merged := merger.Merge()
	if len(merged) != 1 {
		t.Fatalf("expected 1 merged evidence, got %d", len(merged))
	}
	if !merged[0].ObservedAt.Equal(later) {
		t.Fatalf("expected latest observed_at %v, got %v", later, merged[0].ObservedAt)
	}
}

func TestEvidenceMergerMergesMetadata(t *testing.T) {
	now := time.Now()

	merger := &EvidenceMerger{}
	merger.Add(&Evidence{
		Field:      "geo.cc",
		Value:      "US",
		Source:     "pA",
		ObservedAt: now,
		Metadata:   map[string]string{"a": "1"},
	})
	merger.Add(&Evidence{
		Field:      "geo.cc",
		Value:      "US",
		Source:     "pA",
		ObservedAt: now,
		Metadata:   map[string]string{"b": "2"},
	})

	merged := merger.Merge()
	if len(merged) != 1 {
		t.Fatalf("expected 1 merged evidence, got %d", len(merged))
	}
	if merged[0].Metadata["a"] != "1" {
		t.Fatalf("expected metadata a=1, got %q", merged[0].Metadata["a"])
	}
	if merged[0].Metadata["b"] != "2" {
		t.Fatalf("expected metadata b=2, got %q", merged[0].Metadata["b"])
	}
}

func TestNormalizerNormalize(t *testing.T) {
	now := time.Now()
	n := NewNormalizer()

	resp := &QueryResponse{
		IOCType:        TypeIPv4,
		IOCValue:       "8.8.8.8",
		SourceProvider: "testProvider",
		SourceClass:    ProviderClassCommunity,
		Evidence: []Evidence{
			{Field: "geo.cc", Value: "US", Source: "testProvider", ObservedAt: now},
			{Field: "reputation.score", Value: "10", Source: "testProvider", ObservedAt: now},
		},
	}

	rec := n.Normalize(resp)
	if rec == nil {
		t.Fatal("Normalize returned nil")
	}
	if rec.IOCType != TypeIPv4 {
		t.Fatalf("IOCType = %q, want %q", rec.IOCType, TypeIPv4)
	}
	if rec.IOCValue != "8.8.8.8" {
		t.Fatalf("IOCValue = %q, want %q", rec.IOCValue, "8.8.8.8")
	}
	if rec.Verdict != VerdictUnknown {
		t.Fatalf("Verdict = %q, want %q", rec.Verdict, VerdictUnknown)
	}
	if len(rec.Evidence) != 2 {
		t.Fatalf("Evidence len = %d, want 2", len(rec.Evidence))
	}
	if len(rec.SourceProviders) != 1 {
		t.Fatalf("SourceProviders len = %d, want 1", len(rec.SourceProviders))
	}
	if rec.SourceProviders[0] != "testProvider" {
		t.Fatalf("SourceProviders[0] = %q, want %q", rec.SourceProviders[0], "testProvider")
	}
	for _, ev := range rec.Evidence {
		if ev.SourceConfidence <= 0 || ev.SourceConfidence > 1 {
			t.Fatalf("SourceConfidence = %v, want in (0, 1]", ev.SourceConfidence)
		}
	}
}

func TestNormalizerNormalizeMulti(t *testing.T) {
	now := time.Now()
	n := NewNormalizer()

	resp1 := &QueryResponse{
		IOCType:        TypeDomain,
		IOCValue:       "example.com",
		SourceProvider: "providerA",
		SourceClass:    ProviderClassAuthoritative,
		Evidence: []Evidence{
			{Field: "geo.cc", Value: "US", Source: "providerA", ObservedAt: now},
		},
	}
	resp2 := &QueryResponse{
		IOCType:        TypeDomain,
		IOCValue:       "example.com",
		SourceProvider: "providerB",
		SourceClass:    ProviderClassCommunity,
		Evidence: []Evidence{
			{Field: "geo.cc", Value: "US", Source: "providerB", ObservedAt: now},
		},
	}

	rec := n.NormalizeMulti([]*QueryResponse{resp1, resp2})
	if rec == nil {
		t.Fatal("NormalizeMulti returned nil")
	}
	if len(rec.Evidence) != 2 {
		t.Fatalf("Evidence len = %d, want 2 (different sources)", len(rec.Evidence))
	}
	if len(rec.SourceProviders) != 2 {
		t.Fatalf("SourceProviders len = %d, want 2", len(rec.SourceProviders))
	}
}

func TestNormalizerNormalizeMultiNil(t *testing.T) {
	n := NewNormalizer()
	if rec := n.Normalize(nil); rec != nil {
		t.Fatalf("Normalize(nil) = %v, want nil", rec)
	}
	if rec := n.NormalizeMulti(nil); rec != nil {
		t.Fatalf("NormalizeMulti(nil) = %v, want nil", rec)
	}
	if rec := n.NormalizeMulti([]*QueryResponse{}); rec != nil {
		t.Fatalf("NormalizeMulti(empty) = %v, want nil", rec)
	}
}

func TestNormalizerFirstLastSeen(t *testing.T) {
	now := time.Now()
	earlier := now.Add(-48 * time.Hour)
	later := now.Add(1 * time.Hour)

	n := NewNormalizer()
	resp := &QueryResponse{
		IOCType:        TypeIPv4,
		IOCValue:       "8.8.8.8",
		SourceProvider: "pA",
		SourceClass:    ProviderClassCommunity,
		Evidence: []Evidence{
			{Field: "a", Value: "1", Source: "pA", ObservedAt: now},
			{Field: "b", Value: "2", Source: "pA", ObservedAt: earlier},
			{Field: "c", Value: "3", Source: "pA", ObservedAt: later},
		},
	}

	rec := n.Normalize(resp)
	if !rec.FirstSeen.Equal(earlier) {
		t.Fatalf("FirstSeen = %v, want %v", rec.FirstSeen, earlier)
	}
	if !rec.LastSeen.Equal(later) {
		t.Fatalf("LastSeen = %v, want %v", rec.LastSeen, later)
	}
}

func TestNormalizerAgreementBoost(t *testing.T) {
	now := time.Now()
	n := NewNormalizer()

	resp1 := &QueryResponse{
		IOCType:        TypeDomain,
		IOCValue:       "example.com",
		SourceProvider: "providerA",
		SourceClass:    ProviderClassCommunity,
		Evidence: []Evidence{
			{Field: "geo.cc", Value: "US", Source: "providerA", ObservedAt: now},
		},
	}
	resp2 := &QueryResponse{
		IOCType:        TypeDomain,
		IOCValue:       "example.com",
		SourceProvider: "providerB",
		SourceClass:    ProviderClassCommunity,
		Evidence: []Evidence{
			{Field: "geo.cc", Value: "US", Source: "providerB", ObservedAt: now},
		},
	}

	rec := n.NormalizeMulti([]*QueryResponse{resp1, resp2})
	if rec == nil {
		t.Fatal("NormalizeMulti returned nil")
	}
	// Both providers agree on geo.cc=US, so agreement factor > 1.0.
	for _, ev := range rec.Evidence {
		if ev.SourceConfidence <= 0.6 {
			t.Fatalf("agreement boost: SourceConfidence = %v, want > 0.6", ev.SourceConfidence)
		}
	}
}

func TestDedupEdges(t *testing.T) {
	now := time.Now()
	earlier := now.Add(-1 * time.Hour)
	later := now.Add(1 * time.Hour)

	edges := []Edge{
		{From: "a.com", To: "1.2.3.4", Type: "resolves_to", FirstSeen: now, LastSeen: now},
		{From: "a.com", To: "1.2.3.4", Type: "resolves_to", FirstSeen: earlier, LastSeen: later},
		{From: "a.com", To: "5.6.7.8", Type: "resolves_to", FirstSeen: now, LastSeen: now},
	}

	result := dedupEdges(edges)
	if len(result) != 2 {
		t.Fatalf("dedupEdges len = %d, want 2", len(result))
	}

	// Find the merged edge.
	for _, e := range result {
		if e.From == "a.com" && e.To == "1.2.3.4" && e.Type == "resolves_to" {
			if !e.FirstSeen.Equal(earlier) {
				t.Fatalf("merged FirstSeen = %v, want %v", e.FirstSeen, earlier)
			}
			if !e.LastSeen.Equal(later) {
				t.Fatalf("merged LastSeen = %v, want %v", e.LastSeen, later)
			}
		}
	}
}

func TestIsValidVerdict(t *testing.T) {
	tests := []struct {
		name string
		v    Verdict
		want bool
	}{
		{"benign", VerdictBenign, true},
		{"suspicious", VerdictSuspicious, true},
		{"malicious", VerdictMalicious, true},
		{"unknown", VerdictUnknown, true},
		{"invalid", Verdict("definitely"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidVerdict(tc.v); got != tc.want {
				t.Fatalf("IsValidVerdict(%q) = %v, want %v", tc.v, got, tc.want)
			}
		})
	}
}

func TestIsValidProviderClass(t *testing.T) {
	tests := []struct {
		name string
		c    ProviderClass
		want bool
	}{
		{"authoritative", ProviderClassAuthoritative, true},
		{"commercial", ProviderClassCommercialCTI, true},
		{"community", ProviderClassCommunity, true},
		{"aggregator", ProviderClassAggregator, true},
		{"user", ProviderClassUserGenerated, true},
		{"internal", ProviderClassInternalTelemetry, true},
		{"invalid", ProviderClass("fake"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidProviderClass(tc.c); got != tc.want {
				t.Fatalf("IsValidProviderClass(%q) = %v, want %v", tc.c, got, tc.want)
			}
		})
	}
}

func TestIsValidIOCType(t *testing.T) {
	tests := []struct {
		name string
		t    IOCType
		want bool
	}{
		{"ipv4", TypeIPv4, true},
		{"ipv6", TypeIPv6, true},
		{"domain", TypeDomain, true},
		{"url", TypeURL, true},
		{"email", TypeEmail, true},
		{"md5", TypeHashMD5, true},
		{"sha1", TypeHashSHA1, true},
		{"sha256", TypeHashSHA256, true},
		{"invalid", IOCType("fake"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidIOCType(tc.t); got != tc.want {
				t.Fatalf("IsValidIOCType(%q) = %v, want %v", tc.t, got, tc.want)
			}
		})
	}
}

func TestIOCTypeValues(t *testing.T) {
	tests := []struct {
		name string
		got  IOCType
		want string
	}{
		{"ipv4", TypeIPv4, "ipv4"},
		{"ipv6", TypeIPv6, "ipv6"},
		{"domain", TypeDomain, "domain"},
		{"url", TypeURL, "url"},
		{"email", TypeEmail, "email"},
		{"md5", TypeHashMD5, "hash_md5"},
		{"sha1", TypeHashSHA1, "hash_sha1"},
		{"sha256", TypeHashSHA256, "hash_sha256"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.got) != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestNewNormalizerWithHalfLife(t *testing.T) {
	n := NewNormalizerWithHalfLife(30 * 24 * time.Hour)
	if n == nil {
		t.Fatal("NewNormalizerWithHalfLife returned nil")
	}
	if n.recencyHalfLife != 30*24*time.Hour {
		t.Fatalf("recencyHalfLife = %v, want %v", n.recencyHalfLife, 30*24*time.Hour)
	}
}

func TestNormalizerRecencyFactor(t *testing.T) {
	n := NewNormalizer()

	// Recent evidence: factor should be ~1.0.
	recent := n.recencyFactor(time.Now())
	if recent > 1.0 || recent < 0.9 {
		t.Fatalf("recent recencyFactor = %v, want ~1.0", recent)
	}

	// Very old evidence (10 half-lives = 900 days): factor should be small.
	old := n.recencyFactor(time.Now().Add(-900 * 24 * time.Hour))
	if old > 0.01 {
		t.Fatalf("old recencyFactor = %v, want < 0.01", old)
	}

	// Zero time: factor should be 1.0.
	zero := n.recencyFactor(time.Time{})
	if zero != 1.0 {
		t.Fatalf("zero recencyFactor = %v, want 1.0", zero)
	}
}
