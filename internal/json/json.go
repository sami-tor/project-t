package json

import (
	"bytes"
	"encoding/json"
	"io"
)

// Encode serializes the value v to JSON bytes with HTML escaping disabled
// and compact output (no trailing newline). It is the preferred encoding
// function for all Project-T services.
func Encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	// json.Encoder.Encode appends a trailing newline; trim it for
	// compact output.
	b := buf.Bytes()
	if len(b) > 0 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
	}
	return b, nil
}

// Marshal is an alias for Encode. It serializes v to JSON bytes with HTML
// escaping disabled and compact output.
func Marshal(v any) ([]byte, error) {
	return Encode(v)
}

// Decode deserializes JSON data into the value pointed to by v.
func Decode(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

// Unmarshal is an alias for Decode. It deserializes JSON data into the
// value pointed to by v.
func Unmarshal(data []byte, v any) error {
	return Decode(data, v)
}

// NewEncoder creates a new JSON encoder writing to w with HTML escaping
// disabled. The returned encoder produces compact output by default.
func NewEncoder(w io.Writer) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc
}

// NewDecoder creates a new JSON decoder reading from r.
func NewDecoder(r io.Reader) *json.Decoder {
	return json.NewDecoder(r)
}
