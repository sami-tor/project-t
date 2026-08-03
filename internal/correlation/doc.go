// Package correlation implements the in-memory threat knowledge graph for
// Project-T's Correlation Engine.
//
// It provides deterministic edge extractors that turn normalized enrichment
// evidence into typed graph edges, bounded (1–2 hop) graph inference for
// infrastructure/ASN/certificate clustering, and traversal helpers (neighbors,
// k-hop BFS, shortest-path search) for analyst pivoting.
//
// The graph is the in-memory projection of the authoritative graph stored in
// Postgres; this package is intentionally free of storage dependencies so it
// can be unit-tested in isolation and reused by workers, the coordinator, and
// the Search & Graph API.
//
// Architecture: this is a Layer 0 leaf package that depends only on the
// standard library. It must not import any other internal package.
package correlation
