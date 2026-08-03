// Package logger provides structured logging with slog and correlation ID
// extraction from context. It wraps the standard library slog package with
// helpers that automatically add trace_id, request_id, tenant_id, and
// correlation_id fields from the request context.
//
// Architecture: Layer 2 package. Depends on internal/context and
// internal/constants. No package may import this from Layer 0 or Layer 1.
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/project-t/projectt/internal/constants"
	libctx "github.com/project-t/projectt/internal/context"
)

// Logger wraps *slog.Logger and provides context-aware logging methods.
type Logger struct {
	*slog.Logger
}

// New creates a Logger with the given log level, format, and service slug.
// Level must be one of constants.LogLevelDebug, LogLevelInfo, LogLevelWarn,
// or LogLevelError. Format must be constants.LogFormatJSON or
// constants.LogFormatText. Unknown values default to INFO level and JSON
// format respectively.
func New(level, format, serviceSlug string) *Logger {
	slogLevel := ParseLevel(level)

	handlerOpts := &slog.HandlerOptions{
		Level: slogLevel,
	}

	var handler slog.Handler
	writer := io.Writer(os.Stderr)
	if format == constants.LogFormatText {
		handler = slog.NewTextHandler(writer, handlerOpts)
	} else {
		handler = slog.NewJSONHandler(writer, handlerOpts)
	}

	return &Logger{
		Logger: slog.New(handler).With("service", serviceSlug),
	}
}

// Default returns a JSON Logger at INFO level for the given service slug.
func Default(serviceSlug string) *Logger {
	return New(constants.LogLevelInfo, constants.LogFormatJSON, serviceSlug)
}

// WithContext returns a *slog.Logger with correlation IDs (trace_id,
// request_id, tenant_id, correlation_id) extracted from the context. Empty
// values are omitted.
func (l *Logger) WithContext(ctx context.Context) *slog.Logger {
	args := make([]any, 0, 8)

	if traceID := libctx.TraceID(ctx); traceID != "" {
		args = append(args, "trace_id", traceID)
	}
	if requestID := libctx.RequestID(ctx); requestID != "" {
		args = append(args, "request_id", requestID)
	}
	if tenantID := libctx.TenantID(ctx); tenantID != "" {
		args = append(args, "tenant_id", tenantID)
	}
	if correlationID := libctx.CorrelationID(ctx); correlationID != "" {
		args = append(args, "correlation_id", correlationID)
	}

	if len(args) == 0 {
		return l.Logger
	}
	return l.Logger.With(args...)
}

// With returns a new Logger with the given persistent attributes added to
// every subsequent log entry.
func (l *Logger) With(args ...any) *Logger {
	return &Logger{
		Logger: l.Logger.With(args...),
	}
}

// ParseLevel converts a string log level to slog.Level. Unknown values
// default to slog.LevelInfo.
func ParseLevel(s string) slog.Level {
	switch s {
	case constants.LogLevelDebug:
		return slog.LevelDebug
	case constants.LogLevelInfo:
		return slog.LevelInfo
	case constants.LogLevelWarn:
		return slog.LevelWarn
	case constants.LogLevelError:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
