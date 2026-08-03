// Package telemetry provides OpenTelemetry tracing setup with OTLP export.
// It wraps the OpenTelemetry SDK with a simplified API for initialising
// tracers, exporting spans via OTLP gRPC, and gracefully shutting down.
//
// Architecture: Layer 2 package. Depends on internal/context, internal/config,
// and internal/constants. No package may import this from Layer 0 or Layer 1.
package telemetry

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// Config holds the configuration for OpenTelemetry tracing.
type Config struct {
	// ServiceName is the name of the service used in trace resources.
	ServiceName string
	// OTLPEndpoint is the OTLP gRPC endpoint URL (e.g. "localhost:4317").
	// When empty, a no-op tracer is used.
	OTLPEndpoint string
	// Environment is the deployment environment (development, staging,
	// production).
	Environment string
	// SampleRatio is the trace sampling ratio (0.0 to 1.0). A value of 1.0
	// means all traces are sampled. Defaults to 1.0.
	SampleRatio float64
}

// NewConfig creates a Config with the given values and a default sample ratio
// of 1.0 (always sample).
func NewConfig(serviceName, otlpEndpoint, environment string) Config {
	return Config{
		ServiceName:  serviceName,
		OTLPEndpoint: otlpEndpoint,
		Environment:  environment,
		SampleRatio:  1.0,
	}
}

// Provider wraps the OpenTelemetry tracer provider and its shutdown function.
type Provider struct {
	// tp is the underlying tracer provider. It may be nil when using a
	// no-op tracer.
	tp *sdktrace.TracerProvider
	// shutdown is the function called to flush and shut down the provider.
	shutdown func(context.Context) error
}

// Tracer returns a named tracer from the provider. If the provider was
// initialised with a no-op tracer, this returns a no-op tracer.
func (p *Provider) Tracer(name string) trace.Tracer {
	if p == nil || p.tp == nil {
		return noop.NewTracerProvider().Tracer(name)
	}
	return p.tp.Tracer(name)
}

// Shutdown flushes pending spans and shuts down the tracer provider. It
// should be called during service graceful shutdown.
func (p *Provider) Shutdown(ctx context.Context) error {
	if p == nil || p.shutdown == nil {
		return nil
	}
	return p.shutdown(ctx)
}

// Init initialises OpenTelemetry tracing with the given configuration. If
// cfg.OTLPEndpoint is empty, a no-op tracer is returned without error. This
// allows services to run in development without a trace collector.
func Init(ctx context.Context, cfg Config) (*Provider, error) {
	if cfg.OTLPEndpoint == "" {
		return &Provider{
			tp:       nil,
			shutdown: nil,
		}, nil
	}

	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("telemetry: failed to create OTLP exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.DeploymentEnvironment(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("telemetry: failed to create resource: %w", err)
	}

	sampler := sdktrace.TraceIDRatioBased(cfg.SampleRatio)

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler),
	)

	otel.SetTracerProvider(tp)

	return &Provider{
		tp: tp,
		shutdown: func(shutdownCtx context.Context) error {
			if err := tp.Shutdown(shutdownCtx); err != nil {
				return fmt.Errorf("telemetry: tracer provider shutdown: %w", err)
			}
			return nil
		},
	}, nil
}

// NoopTracer returns a no-op tracer for use in tests or when telemetry is
// disabled.
func NoopTracer() trace.Tracer {
	return noop.NewTracerProvider().Tracer("noop")
}

// ErrNotInitialised is returned when the provider is used before Init.
var ErrNotInitialised = errors.New("telemetry: provider not initialised")
