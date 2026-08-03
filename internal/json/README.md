# internal/json

JSON encoding and decoding with consistent configuration.

## Purpose

Wraps `encoding/json` with HTML escaping disabled and compact output. This
ensures consistent JSON serialization across all Project-T services, preventing
unwanted HTML entity escaping in API responses and stored data.

## Architecture

Layer 0 leaf package — depends only on the standard library. No internal
Project-T dependencies.

## Usage

```go
import "github.com/project-t/projectt/internal/json"

data, err := json.Encode(map[string]any{"key": "<value>"})
// data = `{"key":"<value>"}` (no HTML escaping)

var result map[string]any
err = json.Decode(data, &result)

// Streaming
enc := json.NewEncoder(w)
enc.Encode(v)

dec := json.NewDecoder(r)
dec.Decode(&v)
```
