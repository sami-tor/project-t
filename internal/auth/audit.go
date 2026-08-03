package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// AuditEventType categorises audit events per docs §13.8.
type AuditEventType string

const (
	// AuditAuthSuccess records a successful authentication.
	AuditAuthSuccess AuditEventType = "auth.success"
	// AuditAuthFailure records a failed authentication.
	AuditAuthFailure AuditEventType = "auth.failure"
	// AuditAuthzAllow records a successful authorization decision.
	AuditAuthzAllow AuditEventType = "authz.allow"
	// AuditAuthzDeny records a denied authorization decision.
	AuditAuthzDeny AuditEventType = "authz.deny"
	// AuditTokenRevoked records a token revocation.
	AuditTokenRevoked AuditEventType = "token.revoked"
	// AuditAPIKeyCreated records API key creation.
	AuditAPIKeyCreated AuditEventType = "apikey.created"
	// AuditAPIKeyRotated records API key rotation.
	AuditAPIKeyRotated AuditEventType = "apikey.rotated"
	// AuditAPIKeyRevoked records API key revocation.
	AuditAPIKeyRevoked AuditEventType = "apikey.revoked"
	// AuditPrivilegedAction records a privileged action.
	AuditPrivilegedAction AuditEventType = "privileged.action"
	// AuditDataAccess records data access (read of sensitive data).
	AuditDataAccess AuditEventType = "data.access"
	// AuditConfigChange records a configuration or policy change.
	AuditConfigChange AuditEventType = "config.change"
)

// AuditEvent is a single audit record per docs §13.8. Every record carries
// request_id, trace_id, actor, and tenant_id for correlation.
type AuditEvent struct {
	// Type is the event type.
	Type AuditEventType `json:"type"`
	// Timestamp is when the event occurred (Unix nanoseconds).
	Timestamp int64 `json:"timestamp"`
	// Actor is the user or service that performed the action.
	Actor string `json:"actor"`
	// TenantID is the tenant context.
	TenantID string `json:"tenant_id"`
	// RequestID is the request correlation ID.
	RequestID string `json:"request_id"`
	// TraceID is the trace correlation ID.
	TraceID string `json:"trace_id"`
	// Action is the specific action performed.
	Action string `json:"action"`
	// Resource is the resource affected.
	Resource string `json:"resource"`
	// Result is "success" or "failure".
	Result string `json:"result"`
	// Reason is an optional human-readable explanation.
	Reason string `json:"reason,omitempty"`
	// Metadata is additional event-specific data.
	Metadata map[string]any `json:"metadata,omitempty"`
	// PrevHash is the hash of the previous event in the chain (for tamper
	// detection per docs §13.8).
	PrevHash string `json:"prev_hash"`
	// Hash is the hash of this event (computed over all fields except
	// Hash itself).
	Hash string `json:"hash"`
}

// AuditLogger is the interface for audit logging per docs §13.8. The
// implementation writes to an append-only audit_events table with a hash
// chain. The full persistence implementation is in Phase 16; this interface
// is defined now so that auth middleware can emit audit events.
type AuditLogger interface {
	// Log records an audit event. The implementation computes the hash
	// chain and persists the event. It should not block the request path;
	// implementations may buffer events asynchronously.
	Log(ctx context.Context, event *AuditEvent) error
}

// InMemoryAuditLogger is an in-memory implementation of AuditLogger. It
// maintains a hash chain for tamper detection and is intended for testing
// and development. In production, use the Postgres-backed implementation
// (Phase 16).
type InMemoryAuditLogger struct {
	mu     sync.Mutex
	events []AuditEvent
}

// NewInMemoryAuditLogger creates an empty in-memory audit logger.
func NewInMemoryAuditLogger() *InMemoryAuditLogger {
	return &InMemoryAuditLogger{
		events: make([]AuditEvent, 0),
	}
}

// Log records an audit event with a computed hash chain. The hash is
// computed over the JSON encoding of the event (with PrevHash set and Hash
// empty), using SHA-256.
func (l *InMemoryAuditLogger) Log(_ context.Context, event *AuditEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Set timestamp if not already set.
	if event.Timestamp == 0 {
		event.Timestamp = time.Now().UnixNano()
	}

	// Set PrevHash from the last event.
	if len(l.events) > 0 {
		event.PrevHash = l.events[len(l.events)-1].Hash
	}

	// Compute hash over the event (with Hash empty).
	event.Hash = computeAuditHash(event)

	l.events = append(l.events, *event)
	return nil
}

// Events returns a copy of all recorded events.
func (l *InMemoryAuditLogger) Events() []AuditEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	result := make([]AuditEvent, len(l.events))
	copy(result, l.events)
	return result
}

// VerifyChain reports whether the hash chain is intact. Each event's
// PrevHash must match the previous event's Hash, and each event's Hash must
// match the recomputed hash.
func (l *InMemoryAuditLogger) VerifyChain() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	for i := range l.events {
		event := &l.events[i]
		// Verify hash.
		expectedHash := computeAuditHash(event)
		if event.Hash != expectedHash {
			return false
		}
		// Verify prev_hash chain.
		if i > 0 && event.PrevHash != l.events[i-1].Hash {
			return false
		}
	}
	return true
}

// Size returns the number of recorded events.
func (l *InMemoryAuditLogger) Size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.events)
}

// computeAuditHash computes the SHA-256 hash of an AuditEvent. The hash is
// computed over the JSON encoding of the event with the Hash field set to
// empty string, ensuring the hash is deterministic and does not include
// itself.
func computeAuditHash(event *AuditEvent) string {
	// Zero out the Hash field for hashing.
	toHash := *event
	toHash.Hash = ""
	data, err := json.Marshal(toHash)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// NewAuditEvent is a convenience function for creating an AuditEvent with
// the given fields and the current timestamp.
func NewAuditEvent(eventType AuditEventType, actor, tenantID, requestID, traceID, action, resource, result string) AuditEvent {
	return AuditEvent{
		Type:      eventType,
		Timestamp: time.Now().UnixNano(),
		Actor:     actor,
		TenantID:  tenantID,
		RequestID: requestID,
		TraceID:   traceID,
		Action:    action,
		Resource:  resource,
		Result:    result,
	}
}

// FormatTimestamp returns the event timestamp as an RFC3339 string.
func (e *AuditEvent) FormatTimestamp() string {
	return time.Unix(0, e.Timestamp).UTC().Format(time.RFC3339)
}

// String returns a human-readable representation of the event.
func (e *AuditEvent) String() string {
	return fmt.Sprintf("[%s] %s actor=%s tenant=%s action=%s resource=%s result=%s",
		e.FormatTimestamp(), e.Type, e.Actor, e.TenantID, e.Action, e.Resource, e.Result)
}

// Compile-time interface check.
var _ AuditLogger = (*InMemoryAuditLogger)(nil)

// NoopAuditLogger is an AuditLogger that discards all events. It is the
// default when no audit logger is configured.
type NoopAuditLogger struct{}

// NewNoopAuditLogger creates a NoopAuditLogger.
func NewNoopAuditLogger() *NoopAuditLogger {
	return &NoopAuditLogger{}
}

// Log discards the event and returns nil.
func (n *NoopAuditLogger) Log(_ context.Context, _ *AuditEvent) error {
	return nil
}

// Compile-time interface check.
var _ AuditLogger = (*NoopAuditLogger)(nil)
