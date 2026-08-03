package types

import "testing"

func TestIsValidIOCType(t *testing.T) {
	tests := []struct {
		name  string
		value IOCType
		want  bool
	}{
		{"ipv4", IOCTypeIPv4, true},
		{"ipv6", IOCTypeIPv6, true},
		{"domain", IOCTypeDomain, true},
		{"url", IOCTypeURL, true},
		{"email", IOCTypeEmail, true},
		{"md5", IOCTypeMD5, true},
		{"sha1", IOCTypeSHA1, true},
		{"sha256", IOCTypeSHA256, true},
		{"unknown", IOCType("unknown"), false},
		{"empty", IOCType(""), false},
		{"cidr", IOCType("cidr"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidIOCType(tc.value); got != tc.want {
				t.Fatalf("IsValidIOCType(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestIsValidVerdict(t *testing.T) {
	tests := []struct {
		name  string
		value Verdict
		want  bool
	}{
		{"benign", VerdictBenign, true},
		{"suspicious", VerdictSuspicious, true},
		{"malicious", VerdictMalicious, true},
		{"unknown", VerdictUnknown, true},
		{"empty", Verdict(""), false},
		{"invalid", Verdict("definitely-malicious"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidVerdict(tc.value); got != tc.want {
				t.Fatalf("IsValidVerdict(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestIsValidSeverity(t *testing.T) {
	tests := []struct {
		name  string
		value Severity
		want  bool
	}{
		{"info", SeverityInfo, true},
		{"low", SeverityLow, true},
		{"medium", SeverityMedium, true},
		{"high", SeverityHigh, true},
		{"critical", SeverityCritical, true},
		{"empty", Severity(""), false},
		{"invalid", Severity("extreme"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidSeverity(tc.value); got != tc.want {
				t.Fatalf("IsValidSeverity(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestIsValidTLP(t *testing.T) {
	tests := []struct {
		name  string
		value TLP
		want  bool
	}{
		{"clear", TLPClear, true},
		{"green", TLPGreen, true},
		{"amber", TLPAmber, true},
		{"red", TLPRed, true},
		{"empty", TLP(""), false},
		{"invalid", TLP("black"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidTLP(tc.value); got != tc.want {
				t.Fatalf("IsValidTLP(%q) = %v, want %v", tc.value, got, tc.want)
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
		{"ipv4", IOCTypeIPv4, "ipv4"},
		{"ipv6", IOCTypeIPv6, "ipv6"},
		{"domain", IOCTypeDomain, "domain"},
		{"url", IOCTypeURL, "url"},
		{"email", IOCTypeEmail, "email"},
		{"md5", IOCTypeMD5, "md5"},
		{"sha1", IOCTypeSHA1, "sha1"},
		{"sha256", IOCTypeSHA256, "sha256"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.got) != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestVerdictValues(t *testing.T) {
	tests := []struct {
		name string
		got  Verdict
		want string
	}{
		{"benign", VerdictBenign, "benign"},
		{"suspicious", VerdictSuspicious, "suspicious"},
		{"malicious", VerdictMalicious, "malicious"},
		{"unknown", VerdictUnknown, "unknown"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.got) != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestSeverityValues(t *testing.T) {
	tests := []struct {
		name string
		got  Severity
		want string
	}{
		{"info", SeverityInfo, "info"},
		{"low", SeverityLow, "low"},
		{"medium", SeverityMedium, "medium"},
		{"high", SeverityHigh, "high"},
		{"critical", SeverityCritical, "critical"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.got) != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestTLPValues(t *testing.T) {
	tests := []struct {
		name string
		got  TLP
		want string
	}{
		{"clear", TLPClear, "clear"},
		{"green", TLPGreen, "green"},
		{"amber", TLPAmber, "amber"},
		{"red", TLPRed, "red"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.got) != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestNormalizedRecordFields(t *testing.T) {
	rec := NormalizedRecord{
		IOC: IOC{
			Type:  IOCTypeIPv4,
			Value: "203.0.113.10",
			Raw:   "203.0.113.10",
		},
		Verdict:            VerdictMalicious,
		Severity:           SeverityHigh,
		Confidence:         87.5,
		Scores:             Scores{Threat: 90, Confidence: 87.5, Reputation: 20, Evidence: 80},
		Stale:              false,
		NeedsHumanReview:   true,
		DegradedComponents: []string{"geoip", "whois"},
	}

	if rec.IOC.Type != IOCTypeIPv4 {
		t.Fatalf("IOC.Type = %q, want %q", rec.IOC.Type, IOCTypeIPv4)
	}
	if rec.IOC.Value != "203.0.113.10" {
		t.Fatalf("IOC.Value = %q", rec.IOC.Value)
	}
	if rec.Verdict != VerdictMalicious {
		t.Fatalf("Verdict = %q", rec.Verdict)
	}
	if rec.Severity != SeverityHigh {
		t.Fatalf("Severity = %q", rec.Severity)
	}
	if rec.Confidence != 87.5 {
		t.Fatalf("Confidence = %v", rec.Confidence)
	}
	if rec.Scores.Threat != 90 {
		t.Fatalf("Scores.Threat = %v", rec.Scores.Threat)
	}
	if !rec.NeedsHumanReview {
		t.Fatal("NeedsHumanReview = false, want true")
	}
	if len(rec.DegradedComponents) != 2 {
		t.Fatalf("DegradedComponents len = %d, want 2", len(rec.DegradedComponents))
	}
}
