package database

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// mockDB is a test double for the DB interface.
type mockDB struct {
	pingErr error
	stats   Stats
	closed  bool
}

func (m *mockDB) Ping(context.Context) error { return m.pingErr }

func (m *mockDB) Close() error {
	m.closed = true
	return nil
}

func (m *mockDB) Stats() Stats { return m.stats }

func (m *mockDB) Exec(context.Context, string, ...any) (CommandTag, error) {
	return CommandTag{}, nil
}

func (m *mockDB) Query(context.Context, string, ...any) (Rows, error) {
	return nil, errors.New("mockDB: Query not implemented")
}

func (m *mockDB) QueryRow(context.Context, string, ...any) Row {
	return nil
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	tests := []struct {
		name string
		got  any
		want any
	}{
		{"MaxOpenConns", cfg.MaxOpenConns, 25},
		{"MaxIdleConns", cfg.MaxIdleConns, 5},
		{"ConnMaxLifetime", cfg.ConnMaxLifetime, 30 * time.Minute},
		{"ConnMaxIdleTime", cfg.ConnMaxIdleTime, 5 * time.Minute},
		{"URL empty", cfg.URL, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.got != tc.want {
				t.Fatalf("%s = %v, want %v", tc.name, tc.got, tc.want)
			}
		})
	}
}

func TestNewReturnsErrorWhenURLMissing(t *testing.T) {
	t.Parallel()
	db, err := New(DefaultConfig())
	if err == nil {
		t.Fatal("New() error = nil, want non-nil (URL is required)")
	}
	if db != nil {
		t.Fatalf("New() db = %v, want nil", db)
	}
	if !strings.Contains(err.Error(), "URL is required") {
		t.Fatalf("New() error = %q, want an error mentioning the missing URL", err)
	}
}

func TestHealthCheckerCheckHealthy(t *testing.T) {
	t.Parallel()
	db := &mockDB{pingErr: nil}
	hc := NewHealthChecker(db)

	if err := hc.Check(context.Background()); err != nil {
		t.Fatalf("Check() error = %v, want nil", err)
	}
}

func TestHealthCheckerCheckUnhealthy(t *testing.T) {
	t.Parallel()
	wantErr := errors.New("connection refused")
	db := &mockDB{pingErr: wantErr}
	hc := NewHealthChecker(db)

	if err := hc.Check(context.Background()); err == nil {
		t.Fatal("Check() error = nil, want non-nil")
	} else if !errors.Is(err, wantErr) {
		t.Fatalf("Check() error = %v, want %v", err, wantErr)
	}
}
