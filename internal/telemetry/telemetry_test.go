package telemetry

import (
	"context"
	"testing"
)

func TestNewConfig(t *testing.T) {
	t.Parallel()

	cfg := NewConfig("gateway", "localhost:4317", "production")

	if cfg.ServiceName != "gateway" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "gateway")
	}
	if cfg.OTLPEndpoint != "localhost:4317" {
		t.Errorf("OTLPEndpoint = %q, want %q", cfg.OTLPEndpoint, "localhost:4317")
	}
	if cfg.Environment != "production" {
		t.Errorf("Environment = %q, want %q", cfg.Environment, "production")
	}
	if cfg.SampleRatio != 1.0 {
		t.Errorf("SampleRatio = %v, want 1.0", cfg.SampleRatio)
	}
}

func TestNoopTracer(t *testing.T) {
	t.Parallel()

	tracer := NoopTracer()
	if tracer == nil {
		t.Fatal("NoopTracer returned nil")
	}

	// Verify it can start a span without panicking
	ctx, span := tracer.Start(context.Background(), "test-span")
	defer span.End()

	_ = ctx
}

func TestInitEmptyEndpoint(t *testing.T) {
	t.Parallel()

	cfg := NewConfig("test-service", "", "development")
	provider, err := Init(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Init with empty endpoint returned error: %v", err)
	}
	if provider == nil {
		t.Fatal("Init returned nil provider")
	}

	// Tracer should be a no-op
	tracer := provider.Tracer("test")
	if tracer == nil {
		t.Fatal("Tracer returned nil")
	}

	// Shutdown should be a no-op
	if err := provider.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown returned error: %v", err)
	}
}

func TestProviderShutdownNil(t *testing.T) {
	t.Parallel()

	// Nil provider should not panic
	var p *Provider
	if err := p.Shutdown(context.Background()); err != nil {
		t.Errorf("Nil provider Shutdown returned error: %v", err)
	}

	// Provider with nil shutdown should not panic
	p2 := &Provider{}
	if err := p2.Shutdown(context.Background()); err != nil {
		t.Errorf("Provider with nil shutdown returned error: %v", err)
	}
}

func TestProviderTracerNil(t *testing.T) {
	t.Parallel()

	// Nil provider should return a valid no-op tracer
	var p *Provider
	tracer := p.Tracer("test")
	if tracer == nil {
		t.Fatal("Nil provider Tracer returned nil")
	}
}

func TestErrNotInitialised(t *testing.T) {
	t.Parallel()

	if ErrNotInitialised == nil {
		t.Fatal("ErrNotInitialised is nil")
	}
	if ErrNotInitialised.Error() != "telemetry: provider not initialised" {
		t.Errorf("ErrNotInitialised.Error() = %q", ErrNotInitialised.Error())
	}
}
