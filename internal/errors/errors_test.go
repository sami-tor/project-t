package errors

import (
	"errors"
	"fmt"
	"testing"
)

func TestNew(t *testing.T) {
	e := New(CodeNotFound, "resource missing")
	if e.Code != CodeNotFound {
		t.Fatalf("Code = %q, want %q", e.Code, CodeNotFound)
	}
	if e.Message != "resource missing" {
		t.Fatalf("Message = %q, want %q", e.Message, "resource missing")
	}
	if e.Cause != nil {
		t.Fatalf("Cause = %v, want nil", e.Cause)
	}
	if e.Details != nil {
		t.Fatalf("Details = %v, want nil", e.Details)
	}
}

func TestWrap(t *testing.T) {
	cause := errors.New("disk full")
	e := Wrap(CodeInternal, "write failed", cause)
	if e.Code != CodeInternal {
		t.Fatalf("Code = %q, want %q", e.Code, CodeInternal)
	}
	if e.Message != "write failed" {
		t.Fatalf("Message = %q, want %q", e.Message, "write failed")
	}
	if !errors.Is(e, cause) {
		t.Fatalf("errors.Is(e, cause) = false, want true")
	}
}

func TestErrorString(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{
			name: "without cause",
			err:  New(CodeNotFound, "user missing"),
			want: "not_found: user missing",
		},
		{
			name: "with cause",
			err:  Wrap(CodeInternal, "write failed", errors.New("disk full")),
			want: "internal: write failed: disk full",
		},
		{
			name: "nil error",
			err:  nil,
			want: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.err.Error()
			if got != tc.want {
				t.Fatalf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUnwrap(t *testing.T) {
	cause := errors.New("root")
	e := Wrap(CodeInternal, "wrapped", cause)
	if unwrapped := e.Unwrap(); !errors.Is(unwrapped, cause) {
		t.Fatalf("Unwrap() = %v, want %v", unwrapped, cause)
	}

	noCause := New(CodeNotFound, "missing")
	if err := noCause.Unwrap(); err != nil {
		t.Fatalf("Unwrap() = %v, want nil", err)
	}

	var nilErr *Error
	if err := nilErr.Unwrap(); err != nil {
		t.Fatalf("nil Unwrap() = %v, want nil", err)
	}
}

func TestHTTPStatus(t *testing.T) {
	tests := []struct {
		name     string
		code     ErrorCode
		wantStat int
	}{
		{"invalid input", CodeInvalidInput, 400},
		{"not found", CodeNotFound, 404},
		{"unauthorized", CodeUnauthorized, 401},
		{"forbidden", CodeForbidden, 403},
		{"conflict", CodeConflict, 409},
		{"rate limited", CodeRateLimited, 429},
		{"internal", CodeInternal, 500},
		{"service unavailable", CodeServiceUnavailable, 503},
		{"timeout", CodeTimeout, 504},
		{"circuit open", CodeCircuitOpen, 503},
		{"provider error", CodeProviderError, 502},
		{"validation failed", CodeValidationFailed, 422},
		{"unknown defaults to 500", ErrorCode("unknown"), 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := HTTPStatus(tc.code); got != tc.wantStat {
				t.Fatalf("HTTPStatus(%q) = %d, want %d", tc.code, got, tc.wantStat)
			}
		})
	}
}

func TestIsCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		code ErrorCode
		want bool
	}{
		{"matching code", New(CodeNotFound, "missing"), CodeNotFound, true},
		{"non-matching code", New(CodeNotFound, "missing"), CodeInternal, false},
		{"wrapped matching code", Wrap(CodeTimeout, "slow", errors.New("ctx")), CodeTimeout, true},
		{"plain error", errors.New("plain"), CodeNotFound, false},
		{"nil error", nil, CodeNotFound, false},
		{"doubly wrapped matching", Wrap(CodeConflict, "dup", Wrap(CodeConflict, "inner", errors.New("base"))), CodeConflict, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsCode(tc.err, tc.code); got != tc.want {
				t.Fatalf("IsCode(%v, %q) = %v, want %v", tc.err, tc.code, got, tc.want)
			}
		})
	}
}

func TestAsError(t *testing.T) {
	t.Run("direct error", func(t *testing.T) {
		e := New(CodeNotFound, "missing")
		got, ok := AsError(e)
		if !ok {
			t.Fatal("AsError() ok = false, want true")
		}
		if got != e {
			t.Fatalf("AsError() = %p, want %p", got, e)
		}
	})

	t.Run("wrapped error", func(t *testing.T) {
		inner := New(CodeInternal, "db down")
		wrapped := fmt.Errorf("handler: %w", inner)
		got, ok := AsError(wrapped)
		if !ok {
			t.Fatal("AsError() ok = false, want true")
		}
		if got != inner {
			t.Fatalf("AsError() = %p, want %p", got, inner)
		}
	})

	t.Run("plain error", func(t *testing.T) {
		got, ok := AsError(errors.New("plain"))
		if ok {
			t.Fatalf("AsError() ok = true, want false; got %v", got)
		}
		if got != nil {
			t.Fatalf("AsError() = %v, want nil", got)
		}
	})

	t.Run("nil error", func(t *testing.T) {
		got, ok := AsError(nil)
		if ok {
			t.Fatalf("AsError() ok = true, want false; got %v", got)
		}
		if got != nil {
			t.Fatalf("AsError() = %v, want nil", got)
		}
	})
}

func TestErrorsIsIntegration(t *testing.T) {
	// Verify standard library errors.Is traverses through *Error.
	cause := errors.New("root")
	wrapped := Wrap(CodeInternal, "outer", cause)
	if !errors.Is(wrapped, cause) {
		t.Fatal("errors.Is did not traverse *Error chain")
	}
}
