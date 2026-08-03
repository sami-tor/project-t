package auth

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryAuditLogger(t *testing.T) {
	t.Parallel()
	logger := NewInMemoryAuditLogger()

	event1 := NewAuditEvent(AuditAuthSuccess, "user-1", "tenant-1", "req-1", "trace-1", "authenticate", "/api/v1/iocs", "success")
	event2 := NewAuditEvent(AuditAuthzAllow, "user-1", "tenant-1", "req-1", "trace-1", "ioc:read", "/api/v1/iocs/123", "success")

	if err := logger.Log(context.Background(), &event1); err != nil {
		t.Fatalf("Log() error = %v", err)
	}
	if err := logger.Log(context.Background(), &event2); err != nil {
		t.Fatalf("Log() error = %v", err)
	}

	if logger.Size() != 2 {
		t.Fatalf("Size = %d, want 2", logger.Size())
	}

	events := logger.Events()
	if len(events) != 2 {
		t.Fatalf("Events() len = %d, want 2", len(events))
	}

	// First event should have empty prev_hash.
	if events[0].PrevHash != "" {
		t.Errorf("first event PrevHash = %q, want empty", events[0].PrevHash)
	}
	// Second event should have prev_hash matching first event's hash.
	if events[1].PrevHash != events[0].Hash {
		t.Errorf("second event PrevHash = %q, want %q", events[1].PrevHash, events[0].Hash)
	}
	// Both events should have non-empty hashes.
	if events[0].Hash == "" {
		t.Error("first event Hash is empty")
	}
	if events[1].Hash == "" {
		t.Error("second event Hash is empty")
	}
}

func TestInMemoryAuditLoggerVerifyChain(t *testing.T) {
	t.Parallel()
	logger := NewInMemoryAuditLogger()

	for i := 0; i < 5; i++ {
		event := NewAuditEvent(AuditAuthSuccess, "user-1", "tenant-1", "req-1", "trace-1", "authenticate", "/api", "success")
		if err := logger.Log(context.Background(), &event); err != nil {
			t.Fatalf("Log() error = %v", err)
		}
	}

	if !logger.VerifyChain() {
		t.Fatal("VerifyChain() = false, want true")
	}

	// Tamper with an event.
	logger.mu.Lock()
	logger.events[2].Result = "tampered"
	logger.mu.Unlock()

	if logger.VerifyChain() {
		t.Fatal("VerifyChain() = true after tampering, want false")
	}
}

func TestNoopAuditLogger(t *testing.T) {
	t.Parallel()
	logger := NewNoopAuditLogger()
	if err := logger.Log(context.Background(), &AuditEvent{}); err != nil {
		t.Fatalf("Log() error = %v", err)
	}
}

func TestAuditEventFormatTimestamp(t *testing.T) {
	t.Parallel()
	event := AuditEvent{Timestamp: time.Now().UnixNano()}
	ts := (&event).FormatTimestamp()
	if ts == "" {
		t.Fatal("FormatTimestamp() returned empty string")
	}
}

func TestAuditEventString(t *testing.T) {
	t.Parallel()
	event := NewAuditEvent(AuditAuthSuccess, "user-1", "tenant-1", "req-1", "trace-1", "authenticate", "/api", "success")
	s := (&event).String()
	if s == "" {
		t.Fatal("String() returned empty string")
	}
}
