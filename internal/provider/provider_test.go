package provider

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/project-t/projectt/internal/circuitbreaker"
	liberrors "github.com/project-t/projectt/internal/errors"
)

// mockProvider is a configurable Provider implementation for tests. It records
// the number of Query calls and can be programmed to return a fixed response,
// a fixed error, or an error after N calls.
type mockProvider struct {
	caps       Capabilities
	queryFn    func(ctx context.Context, req QueryRequest) (*QueryResponse, error)
	healthFn   func(ctx context.Context) (*HealthStatus, error)
	shutdownFn func(ctx context.Context) error
	queryCalls atomic.Int64
	shutDown   atomic.Bool
}

func newMockProvider(id string, types []IOCType, ops []Operation) *mockProvider {
	return &mockProvider{
		caps: Capabilities{
			ID:             id,
			Version:        "1.0.0",
			SupportedTypes: types,
			Operations:     ops,
		},
		queryFn: func(_ context.Context, _ QueryRequest) (*QueryResponse, error) {
			return &QueryResponse{
				IOCType:    IOCTypeDomain,
				IOCValue:   "example.com",
				ProviderID: id,
				Evidence: []Evidence{
					{
						Field:      "reputation_score",
						Value:      95,
						Source:     "mock",
						Confidence: 0.9,
						ObservedAt: time.Now(),
					},
				},
			}, nil
		},
		healthFn: func(_ context.Context) (*HealthStatus, error) {
			return &HealthStatus{
				Status:    HealthStatusHealthy,
				CheckedAt: time.Now(),
			}, nil
		},
		shutdownFn: func(_ context.Context) error { return nil },
	}
}

func (m *mockProvider) Capabilities() Capabilities { return m.caps }

func (m *mockProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	m.queryCalls.Add(1)
	return m.queryFn(ctx, req)
}

func (m *mockProvider) Health(ctx context.Context) (*HealthStatus, error) {
	return m.healthFn(ctx)
}

func (m *mockProvider) Shutdown(ctx context.Context) error {
	m.shutDown.Store(true)
	return m.shutdownFn(ctx)
}

// Compile-time interface check.
var _ Provider = (*mockProvider)(nil)

// --- Registry tests --------------------------------------------------------

func TestRegistryRegisterAndGet(t *testing.T) {
	r := NewRegistry()
	p := newMockProvider("alpha", []IOCType{IOCTypeDomain}, []Operation{OperationReputation})

	if err := r.Register(p); err != nil {
		t.Fatalf("Register() err = %v", err)
	}

	got, err := r.Get("alpha")
	if err != nil {
		t.Fatalf("Get() err = %v", err)
	}
	if got != p {
		t.Fatal("Get() returned a different provider")
	}
}

func TestRegistryRegisterDuplicate(t *testing.T) {
	r := NewRegistry()
	p := newMockProvider("alpha", nil, nil)

	if err := r.Register(p); err != nil {
		t.Fatalf("first Register() err = %v", err)
	}
	if err := r.Register(p); err == nil {
		t.Fatal("second Register() = nil, want error for duplicate")
	}
}

func TestRegistryRegisterNil(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(nil); err == nil {
		t.Fatal("Register(nil) = nil, want error")
	}
}

func TestRegistryGetNotFound(t *testing.T) {
	r := NewRegistry()
	if _, err := r.Get("missing"); err == nil {
		t.Fatal("Get(missing) = nil, want error")
	}
}

func TestRegistryList(t *testing.T) {
	r := NewRegistry()
	_ = r.Register(newMockProvider("a", nil, nil))
	_ = r.Register(newMockProvider("b", nil, nil))

	list := r.List()
	if len(list) != 2 {
		t.Fatalf("List() len = %d, want 2", len(list))
	}
	if r.Count() != 2 {
		t.Fatalf("Count() = %d, want 2", r.Count())
	}
}

func TestRegistryRoute(t *testing.T) {
	r := NewRegistry()
	_ = r.Register(newMockProvider("domain-rep", []IOCType{IOCTypeDomain}, []Operation{OperationReputation}))
	_ = r.Register(newMockProvider("domain-whois", []IOCType{IOCTypeDomain}, []Operation{OperationWhois}))
	_ = r.Register(newMockProvider("ip-rep", []IOCType{IOCTypeIPv4}, []Operation{OperationReputation}))
	_ = r.Register(newMockProvider("wildcard", nil, nil))

	matched := r.Route(IOCTypeDomain, OperationReputation)
	// domain-rep matches explicitly; wildcard matches implicitly.
	ids := providerIDs(matched)
	if !contains(ids, "domain-rep") {
		t.Errorf("Route(domain, reputation) missing domain-rep, got %v", ids)
	}
	if !contains(ids, "wildcard") {
		t.Errorf("Route(domain, reputation) missing wildcard, got %v", ids)
	}
	if contains(ids, "domain-whois") {
		t.Errorf("Route(domain, reputation) should not match domain-whois, got %v", ids)
	}
	if contains(ids, "ip-rep") {
		t.Errorf("Route(domain, reputation) should not match ip-rep, got %v", ids)
	}
}

func TestRegistryReplace(t *testing.T) {
	r := NewRegistry()
	old := newMockProvider("alpha", []IOCType{IOCTypeDomain}, nil)
	if err := r.Register(old); err != nil {
		t.Fatalf("Register() err = %v", err)
	}

	newP := newMockProvider("alpha", []IOCType{IOCTypeIPv4}, nil)
	if err := r.Replace("alpha", newP); err != nil {
		t.Fatalf("Replace() err = %v", err)
	}

	got, err := r.Get("alpha")
	if err != nil {
		t.Fatalf("Get() err = %v", err)
	}
	if got != newP {
		t.Fatal("Replace() did not swap the provider")
	}
}

func TestRegistryReplaceIDMismatch(t *testing.T) {
	r := NewRegistry()
	_ = r.Register(newMockProvider("alpha", nil, nil))
	if err := r.Replace("alpha", newMockProvider("beta", nil, nil)); err == nil {
		t.Fatal("Replace with mismatched ID = nil, want error")
	}
}

func TestRegistryReplaceNotFound(t *testing.T) {
	r := NewRegistry()
	if err := r.Replace("missing", newMockProvider("missing", nil, nil)); err == nil {
		t.Fatal("Replace(missing) = nil, want error")
	}
}

func TestRegistryUnregister(t *testing.T) {
	r := NewRegistry()
	_ = r.Register(newMockProvider("alpha", nil, nil))
	if err := r.Unregister("alpha"); err != nil {
		t.Fatalf("Unregister() err = %v", err)
	}
	if _, err := r.Get("alpha"); err == nil {
		t.Fatal("Get after Unregister = nil, want error")
	}
}

// --- Rate limit middleware tests -------------------------------------------

func TestRateLimitMiddlewareAllowsWithinBurst(t *testing.T) {
	base := newMockProvider("rl", nil, nil)
	p := RateLimitMiddleware(100, 5)(base)

	for i := 0; i < 5; i++ {
		resp, err := p.Query(context.Background(), QueryRequest{IOCType: IOCTypeDomain, IOCValue: "x"})
		if err != nil {
			t.Fatalf("Query %d err = %v", i, err)
		}
		if resp == nil {
			t.Fatalf("Query %d resp = nil", i)
		}
	}
}

func TestRateLimitMiddlewareRejectsOverBurst(t *testing.T) {
	base := newMockProvider("rl", nil, nil)
	p := RateLimitMiddleware(1, 2)(base)

	// Two requests fit within burst.
	for i := 0; i < 2; i++ {
		if _, err := p.Query(context.Background(), QueryRequest{IOCType: IOCTypeDomain, IOCValue: "x"}); err != nil {
			t.Fatalf("Query %d err = %v", i, err)
		}
	}
	// Third should be rejected.
	if _, err := p.Query(context.Background(), QueryRequest{IOCType: IOCTypeDomain, IOCValue: "x"}); err == nil {
		t.Fatal("Query over burst = nil, want rate-limit error")
	}
}

// --- Circuit breaker middleware tests --------------------------------------

func TestCircuitBreakerOpensAfterFailures(t *testing.T) {
	base := newMockProvider("cb", nil, nil)
	base.queryFn = func(_ context.Context, _ QueryRequest) (*QueryResponse, error) {
		return nil, NewProviderError("cb", 500, "internal", nil)
	}
	p := CircuitBreakerMiddleware(3, 50*time.Millisecond)(base)

	// Three failures trip the circuit.
	for i := 0; i < 3; i++ {
		if _, err := p.Query(context.Background(), QueryRequest{}); err == nil {
			t.Fatalf("Query %d = nil, want error", i)
		}
	}
	// Subsequent calls should fast-fail with circuit-open.
	_, err := p.Query(context.Background(), QueryRequest{})
	if err == nil {
		t.Fatal("Query after circuit open = nil, want error")
	}
	if !errors.Is(err, circuitbreaker.ErrCircuitOpen) {
		t.Fatalf("err = %v, want circuitbreaker.ErrCircuitOpen", err)
	}
}

func TestCircuitBreakerHalfOpenRecovers(t *testing.T) {
	base := newMockProvider("cb", nil, nil)
	var fail atomic.Bool
	base.queryFn = func(_ context.Context, _ QueryRequest) (*QueryResponse, error) {
		if fail.Load() {
			return nil, NewProviderError("cb", 500, "boom", nil)
		}
		return &QueryResponse{ProviderID: "cb"}, nil
	}
	p := CircuitBreakerMiddleware(2, 30*time.Millisecond)(base)

	// Trip the circuit.
	fail.Store(true)
	for i := 0; i < 2; i++ {
		_, _ = p.Query(context.Background(), QueryRequest{})
	}

	// Wait for cooldown -> half-open.
	time.Sleep(40 * time.Millisecond)

	// Now succeed; circuit should close.
	fail.Store(false)
	resp, err := p.Query(context.Background(), QueryRequest{})
	if err != nil {
		t.Fatalf("Query after recovery err = %v", err)
	}
	if resp == nil {
		t.Fatal("Query after recovery resp = nil")
	}
}

// --- Retry middleware tests ------------------------------------------------

func TestRetryMiddlewareRetriesTransientErrors(t *testing.T) {
	base := newMockProvider("retry", nil, nil)
	var calls atomic.Int64
	base.queryFn = func(_ context.Context, _ QueryRequest) (*QueryResponse, error) {
		n := calls.Add(1)
		if n < 3 {
			return nil, NewProviderError("retry", 500, "transient", nil)
		}
		return &QueryResponse{ProviderID: "retry"}, nil
	}
	p := RetryMiddleware(3, time.Millisecond, 10*time.Millisecond)(base)

	resp, err := p.Query(context.Background(), QueryRequest{})
	if err != nil {
		t.Fatalf("Query err = %v", err)
	}
	if resp == nil {
		t.Fatal("Query resp = nil")
	}
	if calls.Load() != 3 {
		t.Fatalf("call count = %d, want 3", calls.Load())
	}
}

func TestRetryMiddlewareDoesNotRetryPermanentErrors(t *testing.T) {
	base := newMockProvider("retry", nil, nil)
	var calls atomic.Int64
	base.queryFn = func(_ context.Context, _ QueryRequest) (*QueryResponse, error) {
		calls.Add(1)
		return nil, NewProviderError("retry", 404, "not found", nil)
	}
	p := RetryMiddleware(3, time.Millisecond, 10*time.Millisecond)(base)

	_, err := p.Query(context.Background(), QueryRequest{})
	if err == nil {
		t.Fatal("Query = nil, want 404 error")
	}
	if calls.Load() != 1 {
		t.Fatalf("call count = %d, want 1 (no retries for 404)", calls.Load())
	}
}

func TestRetryMiddlewareExhaustsAttempts(t *testing.T) {
	base := newMockProvider("retry", nil, nil)
	var calls atomic.Int64
	base.queryFn = func(_ context.Context, _ QueryRequest) (*QueryResponse, error) {
		calls.Add(1)
		return nil, NewProviderError("retry", 503, "down", nil)
	}
	p := RetryMiddleware(2, time.Millisecond, 5*time.Millisecond)(base)

	_, err := p.Query(context.Background(), QueryRequest{})
	if err == nil {
		t.Fatal("Query = nil, want error after retries exhausted")
	}
	// 1 initial + 2 retries = 3 total.
	if calls.Load() != 3 {
		t.Fatalf("call count = %d, want 3", calls.Load())
	}
}

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"500", NewProviderError("p", 500, "x", nil), true},
		{"429", NewProviderError("p", 429, "x", nil), true},
		{"404", NewProviderError("p", 404, "x", nil), false},
		{"400", NewProviderError("p", 400, "x", nil), false},
		{"rate_limited code", liberrors.New(liberrors.CodeRateLimited, "x"), true},
		{"timeout code", liberrors.New(liberrors.CodeTimeout, "x"), true},
		{"not_found code", liberrors.New(liberrors.CodeNotFound, "x"), false},
		{"deadline", context.DeadlineExceeded, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsRetryableError(tc.err); got != tc.want {
				t.Fatalf("IsRetryableError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// --- Logging middleware tests ----------------------------------------------

func TestLoggingMiddlewareSucceeds(t *testing.T) {
	base := newMockProvider("log", nil, nil)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	p := LoggingMiddleware(logger)(base)

	resp, err := p.Query(context.Background(), QueryRequest{IOCType: IOCTypeDomain, IOCValue: "x"})
	if err != nil {
		t.Fatalf("Query err = %v", err)
	}
	if resp == nil {
		t.Fatal("Query resp = nil")
	}
}

func TestLoggingMiddlewareFails(t *testing.T) {
	base := newMockProvider("log", nil, nil)
	base.queryFn = func(_ context.Context, _ QueryRequest) (*QueryResponse, error) {
		return nil, errors.New("boom")
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	p := LoggingMiddleware(logger)(base)

	if _, err := p.Query(context.Background(), QueryRequest{}); err == nil {
		t.Fatal("Query = nil, want error")
	}
}

// --- Compose tests ---------------------------------------------------------

func TestComposeChainsMiddlewares(t *testing.T) {
	base := newMockProvider("comp", nil, nil)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Compose rate limit (outer), logging (middle), retry (inner).
	chain := Compose(
		RateLimitMiddleware(100, 10),
		LoggingMiddleware(logger),
		RetryMiddleware(1, time.Millisecond, 5*time.Millisecond),
	)
	p := chain(base)

	resp, err := p.Query(context.Background(), QueryRequest{IOCType: IOCTypeDomain, IOCValue: "x"})
	if err != nil {
		t.Fatalf("Query err = %v", err)
	}
	if resp == nil {
		t.Fatal("Query resp = nil")
	}
}

func TestComposeEmpty(t *testing.T) {
	base := newMockProvider("comp", nil, nil)
	p := Compose()(base)
	if p != base {
		t.Fatal("Compose() with no middlewares should return the base provider")
	}
}

// --- Manifest parsing tests ------------------------------------------------

func TestParseManifestFromBytesValid(t *testing.T) {
	data := []byte(`
id: abuseipdb
version: 1.2.0
binary: ./bin/abuseipdb
capabilities:
  supported_types: [ipv4, ipv6, domain]
  operations: [reputation, malware]
rate_limits:
  rps: 5
  burst: 10
credential_requirements:
  - name: API_KEY
    env_var: ABUSEIPDB_API_KEY
    required: true
    description: "AbuseIPDB API key"
signing:
  public_key: "-----BEGIN PUBLIC KEY-----..."
  signature: "deadbeef"
  algorithm: "ed25519"
`)
	m, err := ParseManifestFromBytes(data)
	if err != nil {
		t.Fatalf("ParseManifestFromBytes() err = %v", err)
	}
	if m.ID != "abuseipdb" {
		t.Errorf("ID = %q, want abuseipdb", m.ID)
	}
	if m.Version != "1.2.0" {
		t.Errorf("Version = %q, want 1.2.0", m.Version)
	}
	if m.Binary != "./bin/abuseipdb" {
		t.Errorf("Binary = %q", m.Binary)
	}
	if len(m.Capabilities.SupportedTypes) != 3 {
		t.Errorf("SupportedTypes len = %d, want 3", len(m.Capabilities.SupportedTypes))
	}
	if len(m.Capabilities.Operations) != 2 {
		t.Errorf("Operations len = %d, want 2", len(m.Capabilities.Operations))
	}
	if m.RateLimits.RPS != 5 || m.RateLimits.Burst != 10 {
		t.Errorf("RateLimits = %+v", m.RateLimits)
	}
	if len(m.CredentialRequirements) != 1 {
		t.Fatalf("CredentialRequirements len = %d", len(m.CredentialRequirements))
	}
	if m.CredentialRequirements[0].Name != "API_KEY" {
		t.Errorf("CredentialRequirements[0].Name = %q", m.CredentialRequirements[0].Name)
	}
	if m.Signing.Algorithm != "ed25519" {
		t.Errorf("Signing.Algorithm = %q", m.Signing.Algorithm)
	}
}

func TestParseManifestFromBytesMissingID(t *testing.T) {
	data := []byte("version: 1.0.0\nbinary: ./bin/x\n")
	if _, err := ParseManifestFromBytes(data); err == nil {
		t.Fatal("ParseManifestFromBytes missing ID = nil, want error")
	}
}

func TestParseManifestFromBytesMissingVersion(t *testing.T) {
	data := []byte("id: x\nbinary: ./bin/x\n")
	if _, err := ParseManifestFromBytes(data); err == nil {
		t.Fatal("ParseManifestFromBytes missing version = nil, want error")
	}
}

func TestParseManifestFromBytesMissingBinary(t *testing.T) {
	data := []byte("id: x\nversion: 1.0.0\n")
	if _, err := ParseManifestFromBytes(data); err == nil {
		t.Fatal("ParseManifestFromBytes missing binary = nil, want error")
	}
}

func TestParseManifestFromBytesInvalidYAML(t *testing.T) {
	data := []byte("id: x: bad: yaml: [")
	if _, err := ParseManifestFromBytes(data); err == nil {
		t.Fatal("ParseManifestFromBytes invalid yaml = nil, want error")
	}
}

func TestManifestToCapabilities(t *testing.T) {
	m := &Manifest{
		ID:      "test",
		Version: "2.0.0",
		Binary:  "./bin/test",
		Capabilities: ManifestCapabilities{
			SupportedTypes: []IOCType{IOCTypeDomain},
			Operations:     []Operation{OperationReputation},
		},
		RateLimits: ManifestRateLimits{RPS: 7, Burst: 14},
	}
	caps := m.ToCapabilities()
	if caps.ID != "test" || caps.Version != "2.0.0" {
		t.Errorf("caps = %+v", caps)
	}
	if caps.RateLimitRPS != 7 || caps.RateLimitBurst != 14 {
		t.Errorf("rate limits = %+v", caps)
	}
	if !caps.Supports(IOCTypeDomain, OperationReputation) {
		t.Error("Supports(domain, reputation) = false, want true")
	}
	if caps.Supports(IOCTypeIPv4, OperationReputation) {
		t.Error("Supports(ipv4, reputation) = true, want false")
	}
}

// --- Capabilities tests ----------------------------------------------------

func TestCapabilitiesSupportsWildcard(t *testing.T) {
	c := Capabilities{ID: "wild", Version: "1.0.0"}
	if !c.Supports(IOCTypeDomain, OperationReputation) {
		t.Error("wildcard Supports = false, want true")
	}
	if !c.Supports(IOCTypeIPv4, OperationWhois) {
		t.Error("wildcard Supports = false, want true")
	}
}

// --- Manager tests ---------------------------------------------------------

func TestManagerLoadFromDir(t *testing.T) {
	dir := t.TempDir()
	providerDir := filepath.Join(dir, "alpha")
	if err := os.Mkdir(providerDir, 0o755); err != nil {
		t.Fatalf("Mkdir err = %v", err)
	}
	manifest := []byte(`
id: alpha
version: 1.0.0
binary: ./bin/alpha
capabilities:
  supported_types: [domain]
  operations: [reputation]
rate_limits:
  rps: 10
  burst: 20
`)
	if err := os.WriteFile(filepath.Join(providerDir, "provider.yaml"), manifest, 0o644); err != nil {
		t.Fatalf("WriteFile err = %v", err)
	}

	factory := func(m *Manifest) (Provider, error) {
		return newMockProvider(m.ID, m.Capabilities.SupportedTypes, m.Capabilities.Operations), nil
	}
	mgr := NewManager(factory, DefaultManagerConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := mgr.LoadFromDir(dir); err != nil {
		t.Fatalf("LoadFromDir err = %v", err)
	}
	if mgr.Registry().Count() != 1 {
		t.Fatalf("Count = %d, want 1", mgr.Registry().Count())
	}
	p, err := mgr.Registry().Get("alpha")
	if err != nil {
		t.Fatalf("Get err = %v", err)
	}
	if p.Capabilities().ID != "alpha" {
		t.Errorf("ID = %q, want alpha", p.Capabilities().ID)
	}
}

func TestManagerStartStop(t *testing.T) {
	factory := func(_ *Manifest) (Provider, error) {
		return newMockProvider("x", nil, nil), nil
	}
	mgr := NewManager(factory, ManagerConfig{
		HealthCheckInterval: 10 * time.Millisecond,
		WatchInterval:       10 * time.Millisecond,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if err := mgr.Start(context.Background()); err != nil {
		t.Fatalf("Start err = %v", err)
	}
	// Starting again is a no-op.
	if err := mgr.Start(context.Background()); err != nil {
		t.Fatalf("second Start err = %v", err)
	}
	if err := mgr.Stop(); err != nil {
		t.Fatalf("Stop err = %v", err)
	}
	// Stopping again is a no-op.
	if err := mgr.Stop(); err != nil {
		t.Fatalf("second Stop err = %v", err)
	}
}

// --- Helpers ---------------------------------------------------------------

func providerIDs(ps []Provider) []string {
	ids := make([]string, 0, len(ps))
	for _, p := range ps {
		ids = append(ids, p.Capabilities().ID)
	}
	return ids
}

func contains(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

// Ensure the mock is safe for concurrent use.
func TestMockProviderConcurrent(t *testing.T) {
	p := newMockProvider("conc", nil, nil)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = p.Query(context.Background(), QueryRequest{})
		}()
	}
	wg.Wait()
	if p.queryCalls.Load() != 10 {
		t.Fatalf("queryCalls = %d, want 10", p.queryCalls.Load())
	}
}
