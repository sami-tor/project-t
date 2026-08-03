// Package uuid provides UUIDv7 generation and parsing utilities.
//
// UUIDv7 is a time-ordered UUID that combines a 48-bit Unix timestamp
// (in milliseconds) with random bits, producing identifiers that are
// lexicographically sortable by creation time. This makes UUIDv7
// suitable for use as a sortable primary key in databases while
// maintaining the uniqueness guarantees of random UUIDs.
//
// Architecture: this is a Layer 0 leaf package that depends only on
// github.com/google/uuid. It must not import any other internal package.
package uuid
