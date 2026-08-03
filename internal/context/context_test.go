package context

import (
	"context"
	"testing"
)

func TestTraceID(t *testing.T) {
	if got := TraceID(context.Background()); got != "" {
		t.Fatalf("TraceID on unset context = %q, want %q", got, "")
	}
	ctx := WithTraceID(context.Background(), "trace-123")
	if got := TraceID(ctx); got != "trace-123" {
		t.Fatalf("TraceID = %q, want %q", got, "trace-123")
	}
}

func TestRequestID(t *testing.T) {
	if got := RequestID(context.Background()); got != "" {
		t.Fatalf("RequestID on unset context = %q, want %q", got, "")
	}
	ctx := WithRequestID(context.Background(), "req-456")
	if got := RequestID(ctx); got != "req-456" {
		t.Fatalf("RequestID = %q, want %q", got, "req-456")
	}
}

func TestTenantID(t *testing.T) {
	if got := TenantID(context.Background()); got != "" {
		t.Fatalf("TenantID on unset context = %q, want %q", got, "")
	}
	ctx := WithTenantID(context.Background(), "tenant-789")
	if got := TenantID(ctx); got != "tenant-789" {
		t.Fatalf("TenantID = %q, want %q", got, "tenant-789")
	}
}

func TestUserID(t *testing.T) {
	if got := UserID(context.Background()); got != "" {
		t.Fatalf("UserID on unset context = %q, want %q", got, "")
	}
	ctx := WithUserID(context.Background(), "user-012")
	if got := UserID(ctx); got != "user-012" {
		t.Fatalf("UserID = %q, want %q", got, "user-012")
	}
}

func TestAPIKey(t *testing.T) {
	if got := APIKey(context.Background()); got != "" {
		t.Fatalf("APIKey on unset context = %q, want %q", got, "")
	}
	ctx := WithAPIKey(context.Background(), "secret-key")
	if got := APIKey(ctx); got != "secret-key" {
		t.Fatalf("APIKey = %q, want %q", got, "secret-key")
	}
}

func TestCorrelationID(t *testing.T) {
	if got := CorrelationID(context.Background()); got != "" {
		t.Fatalf("CorrelationID on unset context = %q, want %q", got, "")
	}
	ctx := WithCorrelationID(context.Background(), "corr-345")
	if got := CorrelationID(ctx); got != "corr-345" {
		t.Fatalf("CorrelationID = %q, want %q", got, "corr-345")
	}
}

func TestServiceSlug(t *testing.T) {
	if got := ServiceSlug(context.Background()); got != "" {
		t.Fatalf("ServiceSlug on unset context = %q, want %q", got, "")
	}
	ctx := WithServiceSlug(context.Background(), "gateway")
	if got := ServiceSlug(ctx); got != "gateway" {
		t.Fatalf("ServiceSlug = %q, want %q", got, "gateway")
	}
}

func TestNestedContexts(t *testing.T) {
	ctx := context.Background()
	ctx = WithTraceID(ctx, "trace-1")
	ctx = WithRequestID(ctx, "req-1")
	ctx = WithTenantID(ctx, "tenant-1")
	ctx = WithUserID(ctx, "user-1")
	ctx = WithAPIKey(ctx, "key-1")
	ctx = WithCorrelationID(ctx, "corr-1")
	ctx = WithServiceSlug(ctx, "gateway")

	if got := TraceID(ctx); got != "trace-1" {
		t.Fatalf("TraceID = %q, want %q", got, "trace-1")
	}
	if got := RequestID(ctx); got != "req-1" {
		t.Fatalf("RequestID = %q, want %q", got, "req-1")
	}
	if got := TenantID(ctx); got != "tenant-1" {
		t.Fatalf("TenantID = %q, want %q", got, "tenant-1")
	}
	if got := UserID(ctx); got != "user-1" {
		t.Fatalf("UserID = %q, want %q", got, "user-1")
	}
	if got := APIKey(ctx); got != "key-1" {
		t.Fatalf("APIKey = %q, want %q", got, "key-1")
	}
	if got := CorrelationID(ctx); got != "corr-1" {
		t.Fatalf("CorrelationID = %q, want %q", got, "corr-1")
	}
	if got := ServiceSlug(ctx); got != "gateway" {
		t.Fatalf("ServiceSlug = %q, want %q", got, "gateway")
	}
}

func TestOverwriteValue(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-a")
	ctx = WithTraceID(ctx, "trace-b")
	if got := TraceID(ctx); got != "trace-b" {
		t.Fatalf("TraceID after overwrite = %q, want %q", got, "trace-b")
	}
}

func TestKeysAreDistinct(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-x")
	// Setting trace must not leak into request ID.
	if got := RequestID(ctx); got != "" {
		t.Fatalf("RequestID after only TraceID set = %q, want %q", got, "")
	}
}

func TestEmptyValueRoundTrip(t *testing.T) {
	ctx := WithTenantID(context.Background(), "")
	if got := TenantID(ctx); got != "" {
		t.Fatalf("TenantID after empty set = %q, want %q", got, "")
	}
}
