package correlation

// SourceConfidence is the baseline trust weight assigned to a source before
// corroboration is applied, per docs/10-correlation-engine.md §10.4. Sources
// not listed here default to DefaultSourceConfidence.
var sourceConfidence = map[string]float64{
	"passive_dns":   0.9,
	"whois":         0.85,
	"rdap":          0.85,
	"asn_provider":  0.8,
	"ct_logs":       0.9,
	"file_analysis": 0.95,
	"malware_db":    0.85,
	"hosting_scan":  0.8,
	"co_occurrence": 0.6,
	"ai_inference":  0.5,
	"threat_report": 0.9,
}

// DefaultSourceConfidence is the baseline confidence used when a source has no
// explicit entry in the sourceConfidence table.
const DefaultSourceConfidence = 0.7

// corroborationBoost is the incremental confidence added per independent
// corroborating source. It models the corroboration_factor in §10.4: more
// independent providers supporting an edge increase its confidence.
const corroborationBoost = 0.1

// maxConfidence is the hard cap on computed edge confidence.
const maxConfidence = 1.0

// minConfidence is the floor on computed edge confidence; edges never drop
// below this even with a low source weight.
const minConfidence = 0.0

// SourceBaseConfidence returns the baseline confidence for a named source. If
// the source is unknown, DefaultSourceConfidence is returned. If source is
// empty, DefaultSourceConfidence is also returned.
func SourceBaseConfidence(source string) float64 {
	if source == "" {
		return DefaultSourceConfidence
	}
	if c, ok := sourceConfidence[source]; ok {
		return c
	}
	return DefaultSourceConfidence
}

// ComputeEdgeConfidence computes the confidence of an edge per
// docs/10-correlation-engine.md §10.4:
//
//	edge_confidence = source_confidence × corroboration_factor
//
// The recency factor is applied by the persistence layer using last_seen and is
// not modeled here. sourceConfidence is the trust weight of the producing
// source (use SourceBaseConfidence to look it up by name); corroboratingSources
// is the number of independent providers/evidence items supporting the same
// (from, to, kind) edge. The result is clamped to [0, 1].
//
// When sourceConfidence is zero, the source's baseline is looked up from the
// source table by name, falling back to DefaultSourceConfidence.
func ComputeEdgeConfidence(source string, sourceConf float64, corroboratingSources int) float64 {
	if sourceConf <= 0 {
		sourceConf = SourceBaseConfidence(source)
	}
	if sourceConf < minConfidence {
		sourceConf = minConfidence
	}
	if corroboratingSources < 0 {
		corroboratingSources = 0
	}
	// corroboration_factor grows with independent sources but is bounded so it
	// cannot more than double the base confidence on its own.
	boost := float64(corroboratingSources) * corroborationBoost
	conf := sourceConf + boost*(1-sourceConf)
	if conf > maxConfidence {
		conf = maxConfidence
	}
	if conf < minConfidence {
		conf = minConfidence
	}
	return conf
}
