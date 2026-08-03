package provider

import (
	"context"
	"testing"
	"time"
)

// --- MockProvider tests ----------------------------------------------------

func TestMockProviderCapabilities(t *testing.T) {
	m := NewMockProvider()
	caps := m.Capabilities()

	if caps.ID != "mock" {
		t.Errorf("Capabilities().ID = %q, want %q", caps.ID, "mock")
	}
	if caps.Version != "1.0.0" {
		t.Errorf("Capabilities().Version = %q, want %q", caps.Version, "1.0.0")
	}
	if len(caps.SupportedTypes) != len(AllIOCTypes) {
		t.Errorf("len(SupportedTypes) = %d, want %d", len(caps.SupportedTypes), len(AllIOCTypes))
	}
	if len(caps.Operations) != len(AllOperations) {
		t.Errorf("len(Operations) = %d, want %d", len(caps.Operations), len(AllOperations))
	}
	if caps.RateLimitRPS <= 0 {
		t.Errorf("RateLimitRPS = %d, want > 0", caps.RateLimitRPS)
	}
	if caps.RateLimitBurst <= 0 {
		t.Errorf("RateLimitBurst = %d, want > 0", caps.RateLimitBurst)
	}
}

func TestMockProviderQueryIPv4(t *testing.T) {
	m := NewMockProvider()
	resp, err := m.Query(context.Background(), QueryRequest{
		IOCType:  IOCTypeIPv4,
		IOCValue: "203.0.113.1",
	})
	if err != nil {
		t.Fatalf("Query() err = %v", err)
	}
	if resp.ProviderID != "mock" {
		t.Errorf("ProviderID = %q, want %q", resp.ProviderID, "mock")
	}
	if resp.IOCType != IOCTypeIPv4 {
		t.Errorf("IOCType = %q, want %q", resp.IOCType, IOCTypeIPv4)
	}
	if resp.IOCValue != "203.0.113.1" {
		t.Errorf("IOCValue = %q, want %q", resp.IOCValue, "203.0.113.1")
	}
	fields := evidenceFields(resp.Evidence)
	if _, ok := fields["reputation_score"]; !ok {
		t.Error("missing reputation_score evidence for ipv4")
	}
	if _, ok := fields["is_malicious"]; !ok {
		t.Error("missing is_malicious evidence for ipv4")
	}
	if _, ok := fields["country"]; !ok {
		t.Error("missing country evidence for ipv4")
	}
}

func TestMockProviderQueryDomain(t *testing.T) {
	m := NewMockProvider()
	resp, err := m.Query(context.Background(), QueryRequest{
		IOCType:  IOCTypeDomain,
		IOCValue: "example.com",
	})
	if err != nil {
		t.Fatalf("Query() err = %v", err)
	}
	fields := evidenceFields(resp.Evidence)
	if _, ok := fields["registrar"]; !ok {
		t.Error("missing registrar evidence for domain")
	}
	if _, ok := fields["created_date"]; !ok {
		t.Error("missing created_date evidence for domain")
	}
}

func TestMockProviderQueryURL(t *testing.T) {
	m := NewMockProvider()
	resp, err := m.Query(context.Background(), QueryRequest{
		IOCType:  IOCTypeURL,
		IOCValue: "https://example.com/path",
	})
	if err != nil {
		t.Fatalf("Query() err = %v", err)
	}
	fields := evidenceFields(resp.Evidence)
	if _, ok := fields["reputation_score"]; !ok {
		t.Error("missing reputation_score evidence for url")
	}
	if _, ok := fields["ssl_valid"]; !ok {
		t.Error("missing ssl_valid evidence for url")
	}
}

func TestMockProviderQueryHash(t *testing.T) {
	m := NewMockProvider()
	resp, err := m.Query(context.Background(), QueryRequest{
		IOCType:  IOCTypeHashSHA256,
		IOCValue: "deadbeef",
	})
	if err != nil {
		t.Fatalf("Query() err = %v", err)
	}
	fields := evidenceFields(resp.Evidence)
	if _, ok := fields["malware_family"]; !ok {
		t.Error("missing malware_family evidence for hash")
	}
	if _, ok := fields["detection_ratio"]; !ok {
		t.Error("missing detection_ratio evidence for hash")
	}
}

func TestMockProviderQueryEmail(t *testing.T) {
	m := NewMockProvider()
	resp, err := m.Query(context.Background(), QueryRequest{
		IOCType:  IOCTypeEmail,
		IOCValue: "user@example.com",
	})
	if err != nil {
		t.Fatalf("Query() err = %v", err)
	}
	fields := evidenceFields(resp.Evidence)
	if _, ok := fields["reputation_score"]; !ok {
		t.Error("missing reputation_score evidence for email")
	}
	if _, ok := fields["is_malicious"]; !ok {
		t.Error("missing is_malicious evidence for email")
	}
}

func TestMockProviderQueryCancelledContext(t *testing.T) {
	m := NewMockProvider()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := m.Query(ctx, QueryRequest{IOCType: IOCTypeIPv4, IOCValue: "1.2.3.4"}); err == nil {
		t.Fatal("Query() with cancelled context: expected error, got nil")
	}
}

func TestMockProviderHealth(t *testing.T) {
	m := NewMockProvider()
	status, err := m.Health(context.Background())
	if err != nil {
		t.Fatalf("Health() err = %v", err)
	}
	if status.Status != HealthStatusHealthy {
		t.Errorf("Status = %q, want %q", status.Status, HealthStatusHealthy)
	}
	if status.CheckedAt.IsZero() {
		t.Error("CheckedAt is zero")
	}
}

func TestMockProviderHealthCancelledContext(t *testing.T) {
	m := NewMockProvider()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := m.Health(ctx); err == nil {
		t.Fatal("Health() with cancelled context: expected error, got nil")
	}
}

func TestMockProviderShutdown(t *testing.T) {
	m := NewMockProvider()
	if err := m.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown() err = %v, want nil", err)
	}
}

// --- MockProviderWithFailures tests ----------------------------------------

// TestMockProviderWithFailuresFailEvery2 verifies that with FailEvery=2 the
// query sequence succeeds, fails, succeeds, fails (count%2==0 fails).
func TestMockProviderWithFailuresFailEvery2(t *testing.T) {
	m := NewMockProviderWithFailures(2, "error_500", 0)
	req := QueryRequest{IOCType: IOCTypeIPv4, IOCValue: "203.0.113.1"}

	// Query 1 (count=1): 1%2 != 0 -> succeeds.
	if _, err := m.Query(context.Background(), req); err != nil {
		t.Fatalf("Query 1 err = %v, want nil", err)
	}

	// Query 2 (count=2): 2%2 == 0 -> fails.
	if _, err := m.Query(context.Background(), req); err == nil {
		t.Fatal("Query 2 err = nil, want error")
	}

	// Query 3 (count=3): 3%2 != 0 -> succeeds.
	if _, err := m.Query(context.Background(), req); err != nil {
		t.Fatalf("Query 3 err = %v, want nil", err)
	}

	// Query 4 (count=4): 4%2 == 0 -> fails.
	if _, err := m.Query(context.Background(), req); err == nil {
		t.Fatal("Query 4 err = nil, want error")
	}
}

func TestMockProviderWithFailuresTimeout(t *testing.T) {
	m := NewMockProviderWithFailures(1, "timeout", 0)
	req := QueryRequest{IOCType: IOCTypeIPv4, IOCValue: "203.0.113.1"}

	if _, err := m.Query(context.Background(), req); err == nil {
		t.Fatal("Query err = nil, want error for timeout failure type")
	}
}

func TestMockProviderWithFailuresError429(t *testing.T) {
	m := NewMockProviderWithFailures(1, "error_429", 0)
	req := QueryRequest{IOCType: IOCTypeIPv4, IOCValue: "203.0.113.1"}

	if _, err := m.Query(context.Background(), req); err == nil {
		t.Fatal("Query err = nil, want error for error_429 failure type")
	}
}

func TestMockProviderWithFailuresLatency(t *testing.T) {
	m := NewMockProviderWithFailures(0, "", 50)
	req := QueryRequest{IOCType: IOCTypeIPv4, IOCValue: "203.0.113.1"}

	start := time.Now()
	if _, err := m.Query(context.Background(), req); err != nil {
		t.Fatalf("Query() err = %v, want nil", err)
	}
	elapsed := time.Since(start)

	if elapsed < 50*time.Millisecond {
		t.Errorf("elapsed = %v, want >= %v", elapsed, 50*time.Millisecond)
	}
}

func TestMockProviderWithFailuresLatencyCancelledContext(t *testing.T) {
	m := NewMockProviderWithFailures(0, "", 1000)
	req := QueryRequest{IOCType: IOCTypeIPv4, IOCValue: "203.0.113.1"}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	start := time.Now()
	if _, err := m.Query(ctx, req); err == nil {
		t.Fatal("Query() with short context: expected error, got nil")
	}
	elapsed := time.Since(start)

	if elapsed >= 1000*time.Millisecond {
		t.Errorf("elapsed = %v, expected to bail out well before latency", elapsed)
	}
}

func TestMockProviderWithFailuresNoFailure(t *testing.T) {
	m := NewMockProviderWithFailures(0, "", 0)
	req := QueryRequest{IOCType: IOCTypeDomain, IOCValue: "example.com"}

	for i := 0; i < 5; i++ {
		if _, err := m.Query(context.Background(), req); err != nil {
			t.Fatalf("Query %d err = %v, want nil", i+1, err)
		}
	}
}

// --- helpers ---------------------------------------------------------------

// evidenceFields returns a set of evidence Field values for assertion.
func evidenceFields(ev []Evidence) map[string]struct{} {
	out := make(map[string]struct{}, len(ev))
	for _, e := range ev {
		out[e.Field] = struct{}{}
	}
	return out
}
