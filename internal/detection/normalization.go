package detection

import (
	"sort"
	"time"
)

// Verdict expresses the assessed disposition of an indicator, aligned with
// docs/08-normalization-engine.md §8.1.
type Verdict string

const (
	// VerdictBenign indicates the indicator is assessed as not malicious.
	VerdictBenign Verdict = "benign"
	// VerdictSuspicious indicates the indicator is likely malicious but
	// unconfirmed.
	VerdictSuspicious Verdict = "suspicious"
	// VerdictMalicious indicates the indicator is confirmed malicious.
	VerdictMalicious Verdict = "malicious"
	// VerdictUnknown indicates the indicator has not yet been assessed.
	VerdictUnknown Verdict = "unknown"
)

// ProviderClass classifies a provider for source-confidence assignment per
// docs/08-normalization-engine.md §8.4.
type ProviderClass string

const (
	// ProviderClassAuthoritative covers registrar RDAP, CT logs, RIPE, etc.
	ProviderClassAuthoritative ProviderClass = "authoritative"
	// ProviderClassCommercialCTI covers curated, paid commercial feeds.
	ProviderClassCommercialCTI ProviderClass = "commercial_cti"
	// ProviderClassCommunity covers reputable community feeds (abuse.ch, OTX).
	ProviderClassCommunity ProviderClass = "community"
	// ProviderClassAggregator covers aggregators such as VirusTotal.
	ProviderClassAggregator ProviderClass = "aggregator"
	// ProviderClassUserGenerated covers user-generated or community votes.
	ProviderClassUserGenerated ProviderClass = "user_generated"
	// ProviderClassInternalTelemetry covers customer-specific telemetry.
	ProviderClassInternalTelemetry ProviderClass = "internal_telemetry"
)

// SourceConfidence models the per-provider confidence described in
// docs/08-normalization-engine.md §8.4. BaseConfidence is the curated default
// for the provider class; the final confidence is computed as
// baseConfidence × recencyFactor × agreementFactor.
type SourceConfidence struct {
	// BaseConfidence is the curated default confidence for the provider class.
	BaseConfidence float64
	// RecencyFactor decays with evidence age (e.g., half-life 90 days).
	RecencyFactor float64
	// AgreementFactor boosts confidence when multiple independent providers
	// agree on the same fact.
	AgreementFactor float64
}

// baseConfidenceByClass returns the default base confidence for a provider
// class per docs §8.4.
func baseConfidenceByClass(class ProviderClass) float64 {
	switch class {
	case ProviderClassAuthoritative:
		return 0.9
	case ProviderClassCommercialCTI:
		return 0.8
	case ProviderClassCommunity:
		return 0.6
	case ProviderClassAggregator:
		return 0.6
	case ProviderClassUserGenerated:
		return 0.3
	case ProviderClassInternalTelemetry:
		return 0.7
	default:
		return 0.5
	}
}

// Compute returns the final source confidence as
// baseConfidence × recencyFactor × agreementFactor, clamped to [0, 1].
func (sc SourceConfidence) Compute() float64 {
	v := sc.BaseConfidence * sc.RecencyFactor * sc.AgreementFactor
	return clamp01(v)
}

// clamp01 clamps v to the range [0.0, 1.0].
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Evidence represents a single unit of evidence from a provider, aligned with
// docs/08-normalization-engine.md §8.1.1.
type Evidence struct {
	// Field is the canonical field name (e.g., "reputation.score", "geo.cc").
	Field string
	// Value is the typed value of the evidence.
	Value string
	// Source is the provider that contributed this evidence.
	Source string
	// SourceClass is the provider class for confidence assignment.
	SourceClass ProviderClass
	// ObservedAt is the timestamp when the evidence was observed.
	ObservedAt time.Time
	// SourceConfidence is the computed confidence for this evidence unit.
	SourceConfidence float64
	// Metadata is an optional map of provider-specific metadata.
	Metadata map[string]string
}

// Edge represents a relationship between two entities, aligned with
// docs/08-normalization-engine.md §8.1.2.
type Edge struct {
	// From is the source entity reference of the relationship.
	From string
	// To is the target entity reference of the relationship.
	To string
	// Type is the relationship type (e.g., "resolves_to", "hosted_on").
	Type string
	// Confidence is the confidence in the relationship in the range [0, 1].
	Confidence float64
	// FirstSeen is the earliest timestamp the relationship was observed.
	FirstSeen time.Time
	// LastSeen is the most recent timestamp the relationship was observed.
	LastSeen time.Time
}

// NormalizedRecord is the universal schema for a normalized IOC record,
// aligned with docs/08-normalization-engine.md §8.1 and §8.3. It captures the
// IOC identity, scores, verdict, merged evidence, relationships, provenance,
// and timing metadata.
type NormalizedRecord struct {
	// IOCType is the type of the indicator.
	IOCType IOCType
	// IOCValue is the canonical value of the indicator.
	IOCValue string
	// ThreatScore is the assessed threat score in the range [0, 100].
	ThreatScore float64
	// ConfidenceScore is the confidence in the assessment in the range
	// [0, 100].
	ConfidenceScore float64
	// ReputationScore is the reputation score in the range [0, 100].
	ReputationScore float64
	// EvidenceScore is the strength of supporting evidence in the range
	// [0, 100].
	EvidenceScore float64
	// Verdict is the assessed disposition of the indicator.
	Verdict Verdict
	// Evidence is the merged evidence from all providers.
	Evidence []Evidence
	// Edges is the list of relationships from the Correlation Engine.
	Edges []Edge
	// SourceProviders is the list of provider names that contributed evidence.
	SourceProviders []string
	// FirstSeen is the earliest timestamp the indicator was observed across
	// all providers.
	FirstSeen time.Time
	// LastSeen is the most recent timestamp the indicator was observed across
	// all providers.
	LastSeen time.Time
	// Metadata is an optional map of record-level metadata.
	Metadata map[string]string
}

// QueryResponse is a simplified provider response used as input to the
// Normalizer. It captures the raw indicator, per-provider evidence, and
// provider class for confidence assignment.
type QueryResponse struct {
	// IOCType is the type of the indicator being queried.
	IOCType IOCType
	// IOCValue is the canonical value of the indicator.
	IOCValue string
	// Evidence is the list of evidence units from the provider.
	Evidence []Evidence
	// Edges is the list of relationships from the provider.
	Edges []Edge
	// SourceProvider is the name of the provider that produced this response.
	SourceProvider string
	// SourceClass is the provider class for confidence assignment.
	SourceClass ProviderClass
}

// Normalizer maps provider responses into the universal NormalizedRecord
// schema. It is safe for concurrent use as it holds no mutable state.
type Normalizer struct {
	// recencyHalfLife is the half-life used for the recency factor (default
	// 90 days per docs §8.4).
	recencyHalfLife time.Duration
}

// NewNormalizer returns a Normalizer with the default 90-day recency half-life.
func NewNormalizer() *Normalizer {
	return &Normalizer{recencyHalfLife: 90 * 24 * time.Hour}
}

// NewNormalizerWithHalfLife returns a Normalizer with a custom recency
// half-life.
func NewNormalizerWithHalfLife(halfLife time.Duration) *Normalizer {
	return &Normalizer{recencyHalfLife: halfLife}
}

// Normalize maps a single QueryResponse to a NormalizedRecord. It assigns
// source confidence to each evidence unit, merges duplicate evidence, and
// computes first/last seen timestamps. For multiple provider responses, call
// NormalizeMulti instead.
func (n *Normalizer) Normalize(raw *QueryResponse) *NormalizedRecord {
	if raw == nil {
		return nil
	}
	return n.NormalizeMulti([]*QueryResponse{raw})
}

// NormalizeMulti maps multiple QueryResponses (from different providers) into
// a single merged NormalizedRecord. It assigns source confidence, merges
// duplicate evidence by (field, source), computes first/last seen, and
// collects the list of contributing providers.
func (n *Normalizer) NormalizeMulti(responses []*QueryResponse) *NormalizedRecord {
	if len(responses) == 0 {
		return nil
	}

	merger := &EvidenceMerger{}
	var allEdges []Edge
	providers := make([]string, 0, len(responses))
	var iocType IOCType
	var iocValue string

	for _, resp := range responses {
		if resp == nil {
			continue
		}
		iocType = resp.IOCType
		iocValue = resp.IOCValue
		providers = append(providers, resp.SourceProvider)

		for i := range resp.Evidence {
			ev := &resp.Evidence[i]
			if ev.SourceConfidence == 0 {
				ev.SourceConfidence = n.computeSourceConfidence(ev, resp.SourceClass, responses)
			}
			merger.Add(ev)
		}
		allEdges = append(allEdges, resp.Edges...)
	}

	merged := merger.Merge()
	edges := dedupEdges(allEdges)
	first, last := computeTimeRange(merged)

	return &NormalizedRecord{
		IOCType:         iocType,
		IOCValue:        iocValue,
		ThreatScore:     0,
		ConfidenceScore: 0,
		ReputationScore: 0,
		EvidenceScore:   float64(len(merged)),
		Verdict:         VerdictUnknown,
		Evidence:        merged,
		Edges:           edges,
		SourceProviders: dedupStrings(providers),
		FirstSeen:       first,
		LastSeen:        last,
		Metadata:        nil,
	}
}

// computeSourceConfidence computes the source confidence for an evidence unit
// using the formula baseConfidence × recencyFactor × agreementFactor per
// docs §8.4.
func (n *Normalizer) computeSourceConfidence(ev *Evidence, class ProviderClass, all []*QueryResponse) float64 {
	base := baseConfidenceByClass(class)
	recency := n.recencyFactor(ev.ObservedAt)
	agreement := n.agreementFactor(ev, all)
	return clamp01(base * recency * agreement)
}

// recencyFactor computes an exponential decay factor based on the age of the
// evidence relative to now, using the configured half-life.
func (n *Normalizer) recencyFactor(observedAt time.Time) float64 {
	if observedAt.IsZero() {
		return 1.0
	}
	age := time.Since(observedAt)
	if age <= 0 {
		return 1.0
	}
	// Exponential decay: factor = 0.5^(age / halfLife).
	halfLives := float64(age) / float64(n.recencyHalfLife)
	factor := 1.0
	for i := 0; i < int(halfLives); i++ {
		factor *= 0.5
	}
	// Apply the fractional remainder.
	remainder := halfLives - float64(int(halfLives))
	if remainder > 0 {
		factor *= 1.0 - remainder*0.5
	}
	return clamp01(factor)
}

// agreementFactor counts how many distinct providers contributed evidence for
// the same field and boosts confidence accordingly.
func (n *Normalizer) agreementFactor(ev *Evidence, all []*QueryResponse) float64 {
	agreeCount := 0
	for _, resp := range all {
		if resp == nil {
			continue
		}
		for _, other := range resp.Evidence {
			if other.Field == ev.Field && other.Value == ev.Value {
				agreeCount++
				break
			}
		}
	}
	if agreeCount <= 1 {
		return 1.0
	}
	// Boost by 0.1 per additional agreeing provider, capped at 1.3.
	boost := 1.0 + 0.1*float64(agreeCount-1)
	if boost > 1.3 {
		boost = 1.3
	}
	return boost
}

// EvidenceMerger collects and deduplicates Evidence units by (field, source).
// Evidence with the same field and source is merged (the latest observed_at
// wins, provenance is preserved). This implements docs §8.3 deduplication.
type EvidenceMerger struct {
	entries map[evidenceKey]Evidence
}

// evidenceKey is the deduplication key for evidence: (field, source).
type evidenceKey struct {
	field  string
	source string
}

// Add inserts or merges an Evidence unit into the merger. If an entry with
// the same (field, source) already exists, the one with the later ObservedAt
// is kept and metadata is merged.
func (m *EvidenceMerger) Add(ev *Evidence) {
	if m.entries == nil {
		m.entries = make(map[evidenceKey]Evidence)
	}
	key := evidenceKey{field: ev.Field, source: ev.Source}
	existing, ok := m.entries[key]
	if !ok {
		m.entries[key] = *ev
		return
	}
	// Merge: keep the later observed_at, merge metadata.
	if ev.ObservedAt.After(existing.ObservedAt) {
		merged := *ev
		merged.Metadata = mergeMetadata(existing.Metadata, ev.Metadata)
		m.entries[key] = merged
	} else {
		merged := existing
		merged.Metadata = mergeMetadata(existing.Metadata, ev.Metadata)
		m.entries[key] = merged
	}
}

// Merge returns the deduplicated evidence slice sorted by (field, source) for
// deterministic output.
func (m *EvidenceMerger) Merge() []Evidence {
	return m.MergeEvidence(nil)
}

// MergeEvidence is an alternative entry point that accepts a slice of
// Evidence, deduplicates it by (field, source), and returns the sorted result.
// It is equivalent to creating a merger, adding all evidence, and calling
// Merge.
func (m *EvidenceMerger) MergeEvidence(evidence []Evidence) []Evidence {
	if m.entries == nil {
		m.entries = make(map[evidenceKey]Evidence)
	}
	for i := range evidence {
		m.Add(&evidence[i])
	}
	result := make([]Evidence, 0, len(m.entries))
	for _, ev := range m.entries {
		result = append(result, ev)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Field != result[j].Field {
			return result[i].Field < result[j].Field
		}
		return result[i].Source < result[j].Source
	})
	return result
}

// mergeMetadata merges two metadata maps, with b taking precedence on key
// conflicts.
func mergeMetadata(a, b map[string]string) map[string]string {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	result := make(map[string]string, len(a)+len(b))
	for k, v := range a {
		result[k] = v
	}
	for k, v := range b {
		result[k] = v
	}
	return result
}

// dedupEdges deduplicates edges by (from, to, type), merging first_seen (min)
// and last_seen (max) per docs §8.3.
func dedupEdges(edges []Edge) []Edge {
	type edgeKey struct {
		from, to, typ string
	}
	seen := make(map[edgeKey]Edge, len(edges))
	for _, e := range edges {
		key := edgeKey{from: e.From, to: e.To, typ: e.Type}
		existing, ok := seen[key]
		if !ok {
			seen[key] = e
			continue
		}
		if e.FirstSeen.Before(existing.FirstSeen) {
			merged := existing
			merged.FirstSeen = e.FirstSeen
			seen[key] = merged
		}
		if e.LastSeen.After(existing.LastSeen) {
			merged := seen[key]
			merged.LastSeen = e.LastSeen
			seen[key] = merged
		}
	}
	result := make([]Edge, 0, len(seen))
	for _, e := range seen {
		result = append(result, e)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].From != result[j].From {
			return result[i].From < result[j].From
		}
		if result[i].To != result[j].To {
			return result[i].To < result[j].To
		}
		return result[i].Type < result[j].Type
	})
	return result
}

// dedupStrings returns a sorted slice with duplicates removed.
func dedupStrings(input []string) []string {
	seen := make(map[string]bool, len(input))
	result := make([]string, 0, len(input))
	for _, s := range input {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	sort.Strings(result)
	return result
}

// computeTimeRange returns the earliest FirstSeen and latest LastSeen across
// all evidence units. If no evidence has timestamps, zero values are returned.
func computeTimeRange(evidence []Evidence) (first, last time.Time) {
	initialized := false
	for _, ev := range evidence {
		if ev.ObservedAt.IsZero() {
			continue
		}
		if !initialized {
			first = ev.ObservedAt
			last = ev.ObservedAt
			initialized = true
			continue
		}
		if ev.ObservedAt.Before(first) {
			first = ev.ObservedAt
		}
		if ev.ObservedAt.After(last) {
			last = ev.ObservedAt
		}
	}
	return first, last
}

// IsValidVerdict reports whether v is a recognized Verdict.
func IsValidVerdict(v Verdict) bool {
	switch v {
	case VerdictBenign, VerdictSuspicious, VerdictMalicious, VerdictUnknown:
		return true
	default:
		return false
	}
}

// IsValidProviderClass reports whether c is a recognized ProviderClass.
func IsValidProviderClass(c ProviderClass) bool {
	switch c {
	case ProviderClassAuthoritative, ProviderClassCommercialCTI,
		ProviderClassCommunity, ProviderClassAggregator,
		ProviderClassUserGenerated, ProviderClassInternalTelemetry:
		return true
	default:
		return false
	}
}

// IsValidIOCType reports whether t is a recognized IOCType.
func IsValidIOCType(t IOCType) bool {
	switch t {
	case TypeIPv4, TypeIPv6, TypeDomain, TypeURL,
		TypeEmail, TypeHashMD5, TypeHashSHA1, TypeHashSHA256:
		return true
	default:
		return false
	}
}
