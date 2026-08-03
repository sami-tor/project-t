package validation

import (
	"strings"
	"testing"

	"github.com/project-t/projectt/internal/types"
)

func TestValidateIOC(t *testing.T) {
	tests := []struct {
		name    string
		iocType types.IOCType
		value   string
		wantErr bool
	}{
		{"ipv4 valid", types.IOCTypeIPv4, "192.0.2.1", false},
		{"ipv4 invalid", types.IOCTypeIPv4, "192.0.2.999", true},
		{"ipv6 valid", types.IOCTypeIPv6, "2001:db8::1", false},
		{"ipv6 invalid", types.IOCTypeIPv6, "2001:zzz::1", true},
		{"domain valid", types.IOCTypeDomain, "example.com", false},
		{"domain invalid", types.IOCTypeDomain, "example", true},
		{"url valid", types.IOCTypeURL, "https://example.com/path", false},
		{"url invalid scheme", types.IOCTypeURL, "ftp://example.com", true},
		{"email valid", types.IOCTypeEmail, "user@example.com", false},
		{"email invalid", types.IOCTypeEmail, "user@@example.com", true},
		{"md5 valid", types.IOCTypeMD5, "d41d8cd98f00b204e9800998ecf8427e", false},
		{"md5 invalid length", types.IOCTypeMD5, "d41d8cd98f00b204e9800998ecf842", true},
		{"sha1 valid", types.IOCTypeSHA1, "da39a3ee5e6b4b0d3255bfef95601890afd80709", false},
		{"sha1 uppercase", types.IOCTypeSHA1, "DA39A3EE5E6B4B0D3255BFEF95601890AFD80709", true},
		{"sha256 valid", types.IOCTypeSHA256, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", false},
		{"sha256 invalid", types.IOCTypeSHA256, "xyz", true},
		{"unknown type", types.IOCType("cidr"), "1.2.3.4", true},
		{"empty type", types.IOCType(""), "1.2.3.4", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateIOC(tc.iocType, tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateIOC(%q, %q) error = %v, wantErr %v", tc.iocType, tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateIPv4(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"simple", "192.0.2.1", false},
		{"zeros", "0.0.0.0", false},
		{"max octets", "255.255.255.255", false},
		{"documentation range", "203.0.113.42", false},
		{"empty", "", true},
		{"three octets", "192.0.2", true},
		{"five octets", "192.0.2.1.5", true},
		{"leading zero octet", "192.0.2.01", true},
		{"double leading zero", "192.0.02.1", true},
		{"octet zero allowed", "10.0.0.0", false},
		{"octet over 255", "192.0.2.256", true},
		{"octet 300", "1.2.3.300", true},
		{"non-digit", "192.0.2.a", true},
		{"negative octet", "192.0.-2.1", true},
		{"empty octet", "192..2.1", true},
		{"trailing dot", "192.0.2.1.", true},
		{"spaces", " 192.0.2.1", true},
		{"ipv6 passed", "2001:db8::1", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateIPv4(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateIPv4(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateIPv6(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"full", "2001:0db8:0000:0000:0000:0000:0000:0001", false},
		{"compressed", "2001:db8::1", false},
		{"loopback", "::1", false},
		{"all zeros", "::", false},
		{"link local", "fe80::1", false},
		{"empty", "", true},
		{"no colon", "192.0.2.1", true},
		{"too many groups", "2001:db8::1:2:3:4:5:6:7", true},
		{"invalid hex", "2001:zzzz::1", true},
		{"trailing triple colon", "2001:db8:::1", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateIPv6(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateIPv6(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateDomain(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"simple", "example.com", false},
		{"subdomain", "a.b.example.com", false},
		{"single char label", "x.com", false},
		{"numeric label", "123.com", false},
		{"hyphen in middle", "ex-ample.com", false},
		{"long label", strings.Repeat("a", 63) + ".com", false},
		{"max length 253", strings.Repeat("a", 63) + "." + strings.Repeat("a", 63) + "." + strings.Repeat("a", 63) + "." + strings.Repeat("a", 61), false},
		{"empty", "", true},
		{"no dot", "localhost", true},
		{"trailing dot", "example.com.", true},
		{"label too long", strings.Repeat("a", 64) + ".com", true},
		{"too long overall", strings.Repeat("a", 63) + "." + strings.Repeat("a", 63) + "." + strings.Repeat("a", 63) + "." + strings.Repeat("a", 62), true},
		{"leading hyphen", "-example.com", true},
		{"trailing hyphen label", "example-.com", true},
		{"empty label", "example..com", true},
		{"invalid char", "exa_mple.com", true},
		{"uppercase allowed", "Example.COM", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDomain(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateDomain(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"https", "https://example.com", false},
		{"http with path", "http://example.com/path/to/resource", false},
		{"http with query", "http://example.com/search?q=1&page=2", false},
		{"http with port", "http://example.com:8080", false},
		{"http with userinfo", "https://user:pass@example.com", false},
		{"empty", "", true},
		{"no scheme", "example.com/path", true},
		{"ftp scheme", "ftp://example.com", true},
		{"file scheme", "file:///etc/passwd", true},
		{"no host", "https://", true},
		{"http no host slash", "http:///", true},
		{"javascript scheme", "javascript:alert(1)", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateURL(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateURL(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"simple", "user@example.com", false},
		{"dotted local", "first.last@example.com", false},
		{"plus addressing", "user+tag@example.com", false},
		{"underscore local", "user_name@example.com", false},
		{"hyphen local", "user-name@example.com", false},
		{"numeric local", "123@example.com", false},
		{"subdomain", "user@mail.example.com", false},
		{"single label domain", "user@localhost", false},
		{"empty", "", true},
		{"no at", "userexample.com", true},
		{"leading at", "@example.com", true},
		{"trailing at", "user@", true},
		{"double at", "user@@example.com", true},
		{"leading dot local", ".user@example.com", true},
		{"trailing dot local", "user.@example.com", true},
		{"consecutive dots local", "user..name@example.com", true},
		{"invalid char local", "user name@example.com", true},
		{"local too long", strings.Repeat("a", 65) + "@example.com", true},
		{"too long overall", strings.Repeat("a", 255) + "@x", true},
		{"empty domain label", "user@example..com", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateEmail(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateEmail(%q) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateHash(t *testing.T) {
	md5 := "d41d8cd98f00b204e9800998ecf8427e"
	sha1 := "da39a3ee5e6b4b0d3255bfef95601890afd80709"
	sha256 := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

	tests := []struct {
		name     string
		hashType types.IOCType
		value    string
		wantErr  bool
	}{
		{"md5 valid", types.IOCTypeMD5, md5, false},
		{"sha1 valid", types.IOCTypeSHA1, sha1, false},
		{"sha256 valid", types.IOCTypeSHA256, sha256, false},
		{"md5 too short", types.IOCTypeMD5, md5[:31], true},
		{"md5 too long", types.IOCTypeMD5, md5 + "a", true},
		{"sha1 too short", types.IOCTypeSHA1, sha1[:39], true},
		{"sha256 too short", types.IOCTypeSHA256, sha256[:63], true},
		{"md5 uppercase", types.IOCTypeMD5, strings.ToUpper(md5), true},
		{"sha1 uppercase", types.IOCTypeSHA1, strings.ToUpper(sha1), true},
		{"sha256 uppercase", types.IOCTypeSHA256, strings.ToUpper(sha256), true},
		{"md5 non-hex", types.IOCTypeMD5, strings.Repeat("z", 32), true},
		{"empty md5", types.IOCTypeMD5, "", true},
		{"unsupported type", types.IOCTypeIPv4, md5, true},
		{"unknown type", types.IOCType("crc32"), md5, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateHash(tc.hashType, tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateHash(%q, %q) error = %v, wantErr %v", tc.hashType, tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateRequestSize(t *testing.T) {
	tests := []struct {
		name     string
		body     []byte
		maxBytes int
		wantErr  bool
	}{
		{"empty under limit", []byte{}, 100, false},
		{"equal to limit", []byte("hello"), 5, false},
		{"under limit", []byte("hello"), 100, false},
		{"over limit", []byte("hello world"), 5, true},
		{"zero max empty body", []byte{}, 0, false},
		{"zero max nonempty", []byte("x"), 0, true},
		{"negative max", []byte("x"), -1, true},
		{"nil body", nil, 100, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateRequestSize(tc.body, tc.maxBytes)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateRequestSize(len=%d, max=%d) error = %v, wantErr %v", len(tc.body), tc.maxBytes, err, tc.wantErr)
			}
		})
	}
}

func TestValidateStringLength(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		min     int
		max     int
		wantErr bool
	}{
		{"within range", "hello", 1, 10, false},
		{"exact min", "ab", 2, 5, false},
		{"exact max", "abcde", 1, 5, false},
		{"empty allowed", "", 0, 5, false},
		{"too short", "a", 2, 5, true},
		{"too long", "abcdef", 1, 5, true},
		{"negative min", "a", -1, 5, true},
		{"max less than min", "a", 5, 2, true},
		{"zero length min zero", "", 0, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateStringLength(tc.value, tc.min, tc.max)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateStringLength(%q, min=%d, max=%d) error = %v, wantErr %v", tc.value, tc.min, tc.max, err, tc.wantErr)
			}
		})
	}
}

func TestIsLowercaseHex(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"lowercase", "deadbeef", true},
		{"digits", "0123456789", true},
		{"mixed case", "DeadBeef", false},
		{"uppercase", "DEADBEEF", false},
		{"non-hex letter", "deadbeefg", false},
		{"empty", "", false},
		{"with space", "dead beef", false},
		{"single char", "a", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsLowercaseHex(tc.value); got != tc.want {
				t.Fatalf("IsLowercaseHex(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}
