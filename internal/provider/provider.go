// Package provider defines the core types, interfaces, and runtime support
// for the Project-T provider SDK and plugin system.
//
// A provider is an enrichment source that accepts an IOC (indicator of
// compromise) and returns structured evidence. Providers are registered in a
// Registry, composed with middleware (rate limiting, circuit breaking,
// retries, logging), and supervised by a Manager that discovers them from a
// plugin directory and supports hot-swapping.
//
// Architecture: this is a Layer 4 package. It depends on the standard library
// and several lower-layer internal packages (backoff, circuitbreaker, errors,
// logger, ratelimit, retry, time). It must not be imported by any package
// below it.
package provider

import (
	"context"
	"time"
)

// IOCType represents the type of an IOC (indicator of compromise). Well-known
// values include "ipv4", "ipv6", "domain", "url", "email", "hash_md5",
// "hash_sha1", and "hash_sha256".
type IOCType string

// Well-known IOC types. Providers and callers should prefer these constants
// over ad-hoc string literals.
const (
	IOCTypeIPv4       IOCType = "ipv4"
	IOCTypeIPv6       IOCType = "ipv6"
	IOCTypeDomain     IOCType = "domain"
	IOCTypeURL        IOCType = "url"
	IOCTypeEmail      IOCType = "email"
	IOCTypeHashMD5    IOCType = "hash_md5"
	IOCTypeHashSHA1   IOCType = "hash_sha1"
	IOCTypeHashSHA256 IOCType = "hash_sha256"
)

// Operation represents an enrichment operation that a provider can perform on
// an IOC. Well-known values include "reputation", "whois", "ssl", "geo", and
// "malware".
type Operation string

// Well-known enrichment operations. Providers and callers should prefer these
// constants over ad-hoc string literals.
const (
	OperationReputation Operation = "reputation"
	OperationWhois      Operation = "whois"
	OperationSSL        Operation = "ssl"
	OperationGeo        Operation = "geo"
	OperationMalware    Operation = "malware"
)

// QueryRequest is the request to enrich a single IOC. TenantID identifies the
// requesting tenant for multi-tenant isolation and Options carries
// provider-specific tuning (for example, a preferred data set or verbosity
// level).
type QueryRequest struct {
	IOCType  IOCType
	IOCValue string
	TenantID string
	Options  map[string]any
}

// Evidence represents a single piece of intelligence returned by a provider
// for a given IOC. Field names the logical attribute (for example,
// "reputation_score"), Value is the attribute value, Source identifies the
// upstream feed or dataset, Confidence is a [0,1] score, ObservedAt is when
// the intelligence was gathered, and RawRef optionally points to the raw
// artifact in the provider response.
type Evidence struct {
	Field      string
	Value      any
	Source     string
	Confidence float64
	ObservedAt time.Time
	RawRef     string
}

// QueryResponse is the enrichment result for a single IOC. Evidence is the
// list of structured intelligence items, Raw is the provider raw response
// payload (for audit/debugging), and Cached indicates whether the response was
// served from a cache rather than the live provider.
type QueryResponse struct {
	IOCType    IOCType
	IOCValue   string
	ProviderID string
	Evidence   []Evidence
	Raw        []byte
	Cached     bool
}

// Capabilities describes what a provider can do. SupportedTypes lists the IOC
// types the provider accepts, Operations lists the enrichment operations it
// performs, and RateLimitRPS / RateLimitBurst describe the provider
// self-declared rate limits (used by middleware to throttle traffic).
type Capabilities struct {
	ID             string
	Version        string
	SupportedTypes []IOCType
	Operations     []Operation
	RateLimitRPS   int
	RateLimitBurst int
}

// Supports reports whether the provider can handle the given IOC type and
// operation. A zero-valued SupportedTypes or Operations slice is treated as
// "supports everything" so that trivial providers do not need to enumerate
// every capability.
//
//nolint:gocritic // hugeParam: Capabilities is returned by value from the Provider interface.
func (c Capabilities) Supports(iocType IOCType, op Operation) bool {
	if len(c.SupportedTypes) > 0 {
		typeMatched := false
		for _, t := range c.SupportedTypes {
			if t == iocType {
				typeMatched = true
				break
			}
		}
		if !typeMatched {
			return false
		}
	}
	// Empty operation means "any operation" (wildcard).
	if op == "" {
		return true
	}
	if len(c.Operations) == 0 {
		return true
	}
	for _, o := range c.Operations {
		if o == op {
			return true
		}
	}
	return false
}

// HealthStatus represents the health of a provider at a point in time. Status
// is one of "healthy", "degraded", or "unhealthy", Message is a
// human-readable detail, and CheckedAt is when the check was performed.
type HealthStatus struct {
	Status    string
	Message   string
	CheckedAt time.Time
}

// Well-known health status values.
const (
	HealthStatusHealthy   = "healthy"
	HealthStatusDegraded  = "degraded"
	HealthStatusUnhealthy = "unhealthy"
)

// Provider is the core interface that all providers implement. A provider
// declares its Capabilities, answers Query requests, reports its Health, and
// releases resources on Shutdown. Implementations must be safe for concurrent
// use by multiple goroutines.
type Provider interface {
	// Capabilities returns the provider declared capabilities. The return
	// value must be safe to read without locking and should not be mutated by
	// the caller.
	Capabilities() Capabilities

	// Query enriches a single IOC and returns the provider evidence. The
	// context must be honoured: a cancelled context should return the
	// context error promptly.
	Query(ctx context.Context, req QueryRequest) (*QueryResponse, error)

	// Health performs a lightweight liveness check against the provider and
	// returns the current status.
	Health(ctx context.Context) (*HealthStatus, error)

	// Shutdown releases any resources held by the provider (connections,
	// goroutines, etc.). It must be idempotent.
	Shutdown(ctx context.Context) error
}
