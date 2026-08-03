package correlation

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"
)

// EntityKind is the set of supported graph node kinds. The empty string is
// treated as a generic "ioc" node so that callers can store arbitrary IOCs
// without picking a more specific kind.
const (
	KindDomain        = "domain"
	KindIP            = "ip"
	KindURL           = "url"
	KindHash          = "hash"
	KindCert          = "cert"
	KindASN           = "asn"
	KindRegistrar     = "registrar"
	KindEmail         = "email"
	KindFile          = "file"
	KindMalwareFamily = "malware_family"
	KindIOC           = "ioc"
)

// EdgeKind is the set of supported graph edge (relationship) types, aligned
// with docs/10-correlation-engine.md §10.2.
const (
	EdgeResolvesTo    = "resolves_to"
	EdgeRegisteredBy  = "registered_by"
	EdgeHostedOn      = "hosted_on"
	EdgeMemberOfASN   = "member_of_asn"
	EdgeCertSeen      = "cert_seen"
	EdgeHashesTo      = "hashes_to"
	EdgeMalwareFamily = "malware_family"
	EdgeSeenWith      = "seen_with"
	EdgeUsesRegistrar = "uses_registrar"
)

// Entity represents a graph entity (IP, domain, URL, hash, cert, ASN, etc.).
// IDs are deterministic and derived from Kind and Value via EntityID, so the
// same logical entity always maps to the same node regardless of which
// extractor produced it.
type Entity struct {
	ID       string
	Kind     string
	Value    string
	TenantID string
}

// Edge represents a relationship between two entities. Edges are typed,
// weighted by Confidence (0–1), and carry a temporal validity window plus the
// Source that produced them. Edge IDs are deterministic and derived from the
// endpoints and kind via EdgeID, supporting idempotent upserts.
type Edge struct {
	ID         string
	FromID     string
	ToID       string
	Kind       string
	Confidence float64
	ValidFrom  time.Time
	ValidTo    *time.Time
	Source     string
}

// Graph is the in-memory correlation graph. It indexes entities by ID and
// keeps edges in insertion order. Graph operations are not safe for concurrent
// use by multiple goroutines; callers must synchronize access externally.
type Graph struct {
	entities map[string]*Entity
	edges    []*Edge
}

// EntityID returns a deterministic, stable identifier for an entity of the
// given kind and value. The same (kind, value) pair always yields the same ID,
// which lets independent extractors refer to the same node without coordination.
func EntityID(kind, value string) string {
	return kind + ":" + value
}

// EdgeID returns a deterministic, stable identifier for an edge of the given
// kind between two entity IDs. The same (from, to, kind) triple always yields
// the same ID, supporting idempotent upserts as required by §10.3.
func EdgeID(fromID, toID, kind string) string {
	return fromID + ":" + toID + ":" + kind
}

// StableID returns a short, stable hash of a set of member IDs, used to derive
// reproducible cluster identifiers per §10.5 ("hash of canonical member set").
// The input is canonicalized (sorted and deduplicated) before hashing, so the
// result is independent of input order or duplicates.
func StableID(members []string) string {
	seen := make(map[string]struct{}, len(members))
	unique := make([]string, 0, len(members))
	for _, m := range members {
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		unique = append(unique, m)
	}
	sort.Strings(unique)
	h := sha256.New()
	for _, m := range unique {
		_, _ = h.Write([]byte(m))
		_, _ = h.Write([]byte{0})
	}
	return "cluster:" + hex.EncodeToString(h.Sum(nil))[:16]
}

// String returns a human-readable representation of an entity for logging and
// debugging.
func (e *Entity) String() string {
	if e == nil {
		return "<nil entity>"
	}
	return fmt.Sprintf("%s(%s)", e.Kind, e.Value)
}

// String returns a human-readable representation of an edge for logging and
// debugging.
func (ed *Edge) String() string {
	if ed == nil {
		return "<nil edge>"
	}
	return fmt.Sprintf("%s -[%s]-> %s (%.2f)", ed.FromID, ed.Kind, ed.ToID, ed.Confidence)
}
