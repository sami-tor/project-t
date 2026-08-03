# internal/uuid

UUIDv7 generation and parsing utilities for Project-T.

## Purpose

Provides time-ordered UUIDv7 identifiers suitable for use as sortable primary
keys. UUIDv7 combines a 48-bit Unix timestamp (in milliseconds) with random
bits, producing identifiers that are lexicographically sortable by creation
time while maintaining high entropy for uniqueness.

## Architecture

Layer 0 leaf package — depends only on `github.com/google/uuid`. No internal
Project-T dependencies.

## Usage

```go
import "github.com/project-t/projectt/internal/uuid"

id := uuid.New() // "0190a5e0-0e44-7e3a-9c12-3a4b5c6d7e8f"

parsed, err := uuid.Parse(id)
if err != nil {
    log.Fatal(err)
}

fixed := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
```
