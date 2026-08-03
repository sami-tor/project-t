package provider

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

// AllIOCTypes is the complete set of well-known IOC types supported by the
// mock provider, used to populate MockProvider capabilities.
var AllIOCTypes = []IOCType{
	IOCTypeIPv4,
	IOCTypeIPv6,
	IOCTypeDomain,
	IOCTypeURL,
	IOCTypeEmail,
	IOCTypeHashMD5,
	IOCTypeHashSHA1,
	IOCTypeHashSHA256,
}

// AllOperations is the complete set of well-known enrichment operations
// supported by the mock provider, used to populate MockProvider capabilities.
var AllOperations = []Operation{
	OperationReputation,
	OperationWhois,
	OperationSSL,
	OperationGeo,
	OperationMalware,
}

// mockProviderID is the identifier reported by MockProvider.
const mockProviderID = "mock"

// mockProviderVersion is the version reported by MockProvider.
const mockProviderVersion = "1.0.0"

// MockProvider is a deterministic Provider implementation that returns canned
// evidence based on the IOC type of each query. It supports every well-known
// IOC type and operation, reports healthy status, and performs no work on
// shutdown. It is safe for concurrent use by multiple goroutines.
//
// MockProvider is intended for tests, demos, and the provider conformance
// suite. It never performs network I/O.
type MockProvider struct {
	caps Capabilities
}

// Compile-time interface checks.
var (
	_ Provider = (*MockProvider)(nil)
	_ Provider = (*MockProviderWithFailures)(nil)
)

// NewMockProvider returns a MockProvider configured to support all well-known
// IOC types and operations with sensible default rate limits.
func NewMockProvider() *MockProvider {
	return &MockProvider{
		caps: Capabilities{
			ID:             mockProviderID,
			Version:        mockProviderVersion,
			SupportedTypes: AllIOCTypes,
			Operations:     AllOperations,
			RateLimitRPS:   100,
			RateLimitBurst: 200,
		},
	}
}

// Capabilities returns the provider declared capabilities.
func (m *MockProvider) Capabilities() Capabilities { return m.caps }

// Query enriches a single IOC and returns canned evidence selected by IOC
// type. The context is honoured: a cancelled context returns the context
// error promptly.
func (m *MockProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return m.buildResponse(req), nil
}

// Health reports the mock provider as healthy.
func (m *MockProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "mock provider is ready",
		CheckedAt: time.Now(),
	}, nil
}

// Shutdown is a no-op and always returns nil.
func (m *MockProvider) Shutdown(_ context.Context) error { return nil }

// buildResponse constructs a canned QueryResponse for the given request based
// on its IOC type.
func (m *MockProvider) buildResponse(req QueryRequest) *QueryResponse {
	now := time.Now()
	resp := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: m.caps.ID,
	}

	switch req.IOCType {
	case IOCTypeIPv4, IOCTypeIPv6:
		resp.Evidence = []Evidence{
			{Field: "reputation_score", Value: 75, Source: mockProviderID, Confidence: 0.9, ObservedAt: now},
			{Field: "is_malicious", Value: true, Source: mockProviderID, Confidence: 0.85, ObservedAt: now},
			{Field: "country", Value: "US", Source: mockProviderID, Confidence: 0.95, ObservedAt: now},
		}
	case IOCTypeDomain:
		resp.Evidence = []Evidence{
			{Field: "registrar", Value: "Example Registrar", Source: mockProviderID, Confidence: 0.95, ObservedAt: now},
			{Field: "created_date", Value: "2020-01-01", Source: mockProviderID, Confidence: 0.9, ObservedAt: now},
		}
	case IOCTypeURL:
		resp.Evidence = []Evidence{
			{Field: "reputation_score", Value: 60, Source: mockProviderID, Confidence: 0.9, ObservedAt: now},
			{Field: "is_malicious", Value: true, Source: mockProviderID, Confidence: 0.85, ObservedAt: now},
			{Field: "ssl_valid", Value: false, Source: mockProviderID, Confidence: 0.8, ObservedAt: now},
		}
	case IOCTypeHashMD5, IOCTypeHashSHA1, IOCTypeHashSHA256:
		resp.Evidence = []Evidence{
			{Field: "malware_family", Value: "Emotet", Source: mockProviderID, Confidence: 0.92, ObservedAt: now},
			{Field: "detection_ratio", Value: "15/70", Source: mockProviderID, Confidence: 0.88, ObservedAt: now},
		}
	case IOCTypeEmail:
		resp.Evidence = []Evidence{
			{Field: "reputation_score", Value: 80, Source: mockProviderID, Confidence: 0.9, ObservedAt: now},
			{Field: "is_malicious", Value: false, Source: mockProviderID, Confidence: 0.85, ObservedAt: now},
		}
	default:
		resp.Evidence = nil
	}

	return resp
}

// MockProviderWithFailures wraps MockProvider with configurable failure
// injection. It is used to exercise middleware (retries, circuit breaking,
// rate limiting) and error-handling paths without a real upstream.
//
// Failure behaviour is controlled by FailEvery, FailureType, and LatencyMS.
// The wrapped query count is tracked with an atomic counter so the type is
// safe for concurrent use.
type MockProviderWithFailures struct {
	MockProvider

	// FailEvery fails every Nth query when greater than zero. A value of 0
	// disables failure injection.
	FailEvery int

	// FailureType selects the kind of failure to inject on a failing query.
	// Supported values are "timeout", "error_500", and "error_429".
	FailureType string

	// LatencyMS is the artificial delay added before each query responds. A
	// value of 0 adds no delay.
	LatencyMS int

	queryCount atomic.Int64
}

// NewMockProviderWithFailures returns a MockProviderWithFailures configured
// with the given failure injection parameters.
func NewMockProviderWithFailures(failEvery int, failureType string, latencyMS int) *MockProviderWithFailures {
	return &MockProviderWithFailures{
		MockProvider: *NewMockProvider(),
		FailEvery:    failEvery,
		FailureType:  failureType,
		LatencyMS:    latencyMS,
	}
}

// Query enriches a single IOC, applying configured latency and failure
// injection. The context is honoured: a cancelled context returns the
// context error promptly, even before latency or failure logic runs.
func (m *MockProviderWithFailures) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	count := m.queryCount.Add(1)

	if m.LatencyMS > 0 {
		select {
		case <-time.After(time.Duration(m.LatencyMS) * time.Millisecond):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	if m.FailEvery > 0 && count%int64(m.FailEvery) == 0 {
		return nil, m.injectFailure()
	}

	return m.buildResponse(req), nil
}

// injectFailure returns the error corresponding to the configured FailureType.
func (m *MockProviderWithFailures) injectFailure() error {
	switch m.FailureType {
	case "timeout":
		return context.DeadlineExceeded
	case "error_500":
		return errors.New("mock provider: internal server error (500)")
	case "error_429":
		return errors.New("mock provider: rate limit exceeded (429)")
	default:
		return fmt.Errorf("mock provider: unknown failure type %q", m.FailureType)
	}
}
