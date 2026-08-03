package uuid

import "testing"

func TestNew(t *testing.T) {
	s := New()
	if s == "" {
		t.Fatal("New() returned empty string")
	}
	id, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(New()) failed: %v", err)
	}
	if id.Version() != 7 {
		t.Fatalf("UUID version = %d, want 7", id.Version())
	}
}

func TestNewUniqueness(t *testing.T) {
	seen := make(map[string]struct{}, 100)
	for i := 0; i < 100; i++ {
		s := New()
		if _, ok := seen[s]; ok {
			t.Fatalf("duplicate UUID generated: %s", s)
		}
		seen[s] = struct{}{}
	}
}

func TestNewReturnsString(t *testing.T) {
	s := New()
	if len(s) != 36 {
		t.Fatalf("New() length = %d, want 36 (canonical UUID string)", len(s))
	}
}

func TestParse(t *testing.T) {
	valid := "550e8400-e29b-41d4-a716-446655440000"
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"canonical", valid, false},
		{"no hyphens", "550e8400e29b41d4a716446655440000", false},
		{"braces", "{550e8400-e29b-41d4-a716-446655440000}", false},
		{"urn", "urn:uuid:550e8400-e29b-41d4-a716-446655440000", false},
		{"empty", "", true},
		{"too short", "123", true},
		{"not a uuid", "not-a-uuid", true},
		{"invalid hex char", "550e8400-e29b-41d4-a716-44665544000g", true},
		{"wrong length", "550e8400-e29b-41d4-a716", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			id, err := Parse(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) expected error, got nil (id=%s)", tc.input, id)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) failed: %v", tc.input, err)
			}
		})
	}
}

func TestMustParse(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		s := "550e8400-e29b-41d4-a716-446655440000"
		id := MustParse(s)
		if id.String() != s {
			t.Fatalf("MustParse(%q) = %s, want %s", s, id.String(), s)
		}
	})
	t.Run("invalid panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("MustParse(invalid) did not panic")
			}
		}()
		_ = MustParse("not-a-uuid")
	})
}

func TestParseRoundTrip(t *testing.T) {
	s := New()
	id, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q) failed: %v", s, err)
	}
	if id.String() != s {
		t.Fatalf("round-trip mismatch: got %s, want %s", id.String(), s)
	}
}
