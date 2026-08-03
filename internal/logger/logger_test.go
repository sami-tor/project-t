package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	libctx "github.com/project-t/projectt/internal/context"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		level  string
		format string
	}{
		{"json info", "INFO", "json"},
		{"text debug", "DEBUG", "text"},
		{"json warn", "WARN", "json"},
		{"text error", "ERROR", "text"},
		{"unknown defaults", "UNKNOWN", "json"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			l := New(tc.level, tc.format, "test-service")
			if l == nil {
				t.Fatal("New returned nil")
			}
			if l.Logger == nil {
				t.Fatal("Logger is nil")
			}
		})
	}
}

func TestDefault(t *testing.T) {
	t.Parallel()
	l := Default("gateway")
	if l == nil {
		t.Fatal("Default returned nil")
	}
}

func TestParseLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  slog.Level
	}{
		{"DEBUG", slog.LevelDebug},
		{"INFO", slog.LevelInfo},
		{"WARN", slog.LevelWarn},
		{"ERROR", slog.LevelError},
		{"unknown", slog.LevelInfo},
		{"", slog.LevelInfo},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			got := ParseLevel(tc.input)
			if got != tc.want {
				t.Fatalf("ParseLevel(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestWithContext(t *testing.T) {
	t.Parallel()

	t.Run("with all correlation IDs", func(t *testing.T) {
		t.Parallel()
		l := New("DEBUG", "json", "test")

		ctx := context.Background()
		ctx = libctx.WithTraceID(ctx, "trace-123")
		ctx = libctx.WithRequestID(ctx, "req-456")
		ctx = libctx.WithTenantID(ctx, "tenant-789")
		ctx = libctx.WithCorrelationID(ctx, "corr-abc")

		ctxLogger := l.WithContext(ctx)
		if ctxLogger == nil {
			t.Fatal("WithContext returned nil")
		}

		var buf bytes.Buffer
		// Use a handler that writes to buffer
		handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
		baseLogger := slog.New(handler).With("service", "test")
		l2 := &Logger{Logger: baseLogger}
		ctxLogger = l2.WithContext(ctx)
		ctxLogger.Info("test message")

		var entry map[string]any
		if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
			t.Fatalf("failed to parse log output: %v\noutput: %s", err, buf.String())
		}

		if entry["trace_id"] != "trace-123" {
			t.Errorf("trace_id = %v, want trace-123", entry["trace_id"])
		}
		if entry["request_id"] != "req-456" {
			t.Errorf("request_id = %v, want req-456", entry["request_id"])
		}
		if entry["tenant_id"] != "tenant-789" {
			t.Errorf("tenant_id = %v, want tenant-789", entry["tenant_id"])
		}
		if entry["correlation_id"] != "corr-abc" {
			t.Errorf("correlation_id = %v, want corr-abc", entry["correlation_id"])
		}
	})

	t.Run("without any correlation IDs", func(t *testing.T) {
		t.Parallel()
		l := New("INFO", "json", "test")
		ctxLogger := l.WithContext(context.Background())
		if ctxLogger == nil {
			t.Fatal("WithContext returned nil")
		}
	})

	t.Run("with partial correlation IDs", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		ctx = libctx.WithRequestID(ctx, "req-only")

		var buf bytes.Buffer
		handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
		baseLogger := slog.New(handler).With("service", "test")
		l2 := &Logger{Logger: baseLogger}
		ctxLogger := l2.WithContext(ctx)
		ctxLogger.Info("test")

		var entry map[string]any
		if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
			t.Fatalf("failed to parse: %v", err)
		}

		if entry["request_id"] != "req-only" {
			t.Errorf("request_id = %v, want req-only", entry["request_id"])
		}
		if _, exists := entry["trace_id"]; exists {
			t.Error("trace_id should not be present")
		}
	})
}

func TestWith(t *testing.T) {
	t.Parallel()
	l := New("INFO", "json", "test")
	l2 := l.With("component", "handler")
	if l2 == nil {
		t.Fatal("With returned nil")
	}
}

func TestLoggerMethods(t *testing.T) {
	t.Parallel()

	t.Run("Info does not panic", func(t *testing.T) {
		t.Parallel()
		l := New("INFO", "json", "test")
		l.Info("info message", "key", "value")
	})

	t.Run("Warn does not panic", func(t *testing.T) {
		t.Parallel()
		l := New("WARN", "json", "test")
		l.Warn("warn message")
	})

	t.Run("Error does not panic", func(t *testing.T) {
		t.Parallel()
		l := New("ERROR", "json", "test")
		l.Error("error message")
	})

	t.Run("Debug does not panic", func(t *testing.T) {
		t.Parallel()
		l := New("DEBUG", "json", "test")
		l.Debug("debug message")
	})
}

func TestLoggerOutput(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	l := &Logger{Logger: slog.New(handler).With("service", "test-svc")}

	l.Info("hello", "key", "val")

	output := buf.String()
	if !strings.Contains(output, "hello") {
		t.Errorf("output does not contain message: %s", output)
	}
	if !strings.Contains(output, "test-svc") {
		t.Errorf("output does not contain service: %s", output)
	}
	if !strings.Contains(output, "key") {
		t.Errorf("output does not contain key: %s", output)
	}
}
