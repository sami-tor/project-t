package json

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	tests := []struct {
		name string
		in   item
	}{
		{"simple", item{ID: "abc", Name: "test"}},
		{"empty strings", item{ID: "", Name: ""}},
		{"special chars", item{ID: "x<y>&z", Name: "test"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := Encode(tc.in)
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}
			var out item
			if err := Decode(data, &out); err != nil {
				t.Fatalf("Decode failed: %v", err)
			}
			if out != tc.in {
				t.Fatalf("round-trip mismatch: got %+v, want %+v", out, tc.in)
			}
		})
	}
}

func TestEncodeHTMLEscapingDisabled(t *testing.T) {
	v := struct {
		HTML string `json:"html"`
	}{
		HTML: "<script>alert('xss')</script>",
	}

	data, err := Encode(v)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	s := string(data)
	if strings.Contains(s, `\u003c`) {
		t.Errorf("Encode escaped < to \\u003c: %s", s)
	}
	if strings.Contains(s, `\u003e`) {
		t.Errorf("Encode escaped > to \\u003e: %s", s)
	}
	if strings.Contains(s, `\u0026`) {
		t.Errorf("Encode escaped & to \\u0026: %s", s)
	}
	if !strings.Contains(s, "<script>") {
		t.Errorf("Encode did not preserve <script>: %s", s)
	}
}

func TestEncodeNoTrailingNewline(t *testing.T) {
	data, err := Encode(map[string]string{"k": "v"})
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Encode returned empty data")
	}
	if data[len(data)-1] == '\n' {
		t.Errorf("Encode appended trailing newline: %q", data)
	}
}

func TestEncodeNil(t *testing.T) {
	data, err := Encode(nil)
	if err != nil {
		t.Fatalf("Encode(nil) failed: %v", err)
	}
	if string(data) != "null" {
		t.Fatalf("Encode(nil) = %s, want null", string(data))
	}
}

func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	v := map[string]int{"a": 1, "b": 2}
	data, err := Marshal(v)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	var out map[string]int
	if err := Unmarshal(data, &out); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if len(out) != 2 || out["a"] != 1 || out["b"] != 2 {
		t.Fatalf("round-trip mismatch: got %v, want %v", out, v)
	}
}

func TestDecodeInvalidJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"invalid braces", "{invalid}"},
		{"truncated", `{"key":"val`},
		{"not json", "hello"},
		{"trailing comma", `{"a":1,}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var v any
			err := Decode([]byte(tc.input), &v)
			if err == nil {
				t.Fatalf("Decode(%q) expected error, got nil (v=%v)", tc.input, v)
			}
		})
	}
}

func TestEncodeComplexType(t *testing.T) {
	type nested struct {
		Items []string `json:"items"`
	}
	type complex struct {
		ID       string            `json:"id"`
		Count    int               `json:"count"`
		Tags     []string          `json:"tags"`
		Metadata map[string]string `json:"metadata"`
		Nested   nested            `json:"nested"`
	}

	v := complex{
		ID:    "abc-123",
		Count: 42,
		Tags:  []string{"tag1", "tag2"},
		Metadata: map[string]string{
			"env":  "prod",
			"team": "platform",
		},
		Nested: nested{Items: []string{"a", "b", "c"}},
	}

	data, err := Encode(v)
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	var out complex
	if err := Decode(data, &out); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if out.ID != v.ID || out.Count != v.Count {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", out, v)
	}
	if len(out.Tags) != len(v.Tags) {
		t.Fatalf("tags length mismatch: got %d, want %d", len(out.Tags), len(v.Tags))
	}
	if len(out.Metadata) != len(v.Metadata) {
		t.Fatalf("metadata length mismatch: got %d, want %d", len(out.Metadata), len(v.Metadata))
	}
	if len(out.Nested.Items) != len(v.Nested.Items) {
		t.Fatalf("nested items length mismatch: got %d, want %d", len(out.Nested.Items), len(v.Nested.Items))
	}
}

func TestNewEncoder(t *testing.T) {
	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	if err := enc.Encode(map[string]string{"k": "<v>"}); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	s := buf.String()
	if strings.Contains(s, `\u003c`) {
		t.Errorf("NewEncoder did not disable HTML escaping: %s", s)
	}
	if !strings.Contains(s, "<v>") {
		t.Errorf("NewEncoder did not preserve <v>: %s", s)
	}
}

func TestNewDecoder(t *testing.T) {
	input := `{"key":"value"}`
	dec := NewDecoder(strings.NewReader(input))
	var m map[string]string
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if m["key"] != "value" {
		t.Fatalf("Decode mismatch: got %q, want %q", m["key"], "value")
	}
}
