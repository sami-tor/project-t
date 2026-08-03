package scoring

import "math"

// EvidenceInput is a single evidence unit contributing to the evidence score.
// Each unit is produced by a provider and tagged with the evidence field it
// informs. See docs §9.5.
type EvidenceInput struct {
	// Source is the provider class that produced the evidence (e.g. "av",
	// "threat_feed", "sandbox"). Diversity of source classes increases the
	// diversity factor.
	Source string
	// Quality is the source_confidence of the contributing provider (0–1).
	Quality float64
	// Field is the evidence dimension this unit informs (e.g. "verdict",
	// "detection_ratio", "tags").
	Field string
}

// evidenceQuantityCap is the maximum number of evidence units used by the
// log-scaled quantity factor; additional units add no further quantity
// contribution.
const evidenceQuantityCap = 64.0

// ComputeEvidenceScore computes the evidence score from the list of evidence
// units per docs §9.5:
//
//	evidence = clampUpper(100 * (quantity_norm * quality_norm * diversity_norm), 100)
//
// Quantity is the number of evidence units, log-scaled and capped. Quality is
// the mean source_confidence of contributing providers. Diversity is the
// number of independent provider classes contributing, which reduces
// single-source bias. An empty evidence list yields 0.
func ComputeEvidenceScore(evidence []EvidenceInput) float64 {
	if len(evidence) == 0 {
		return 0
	}
	quantity := quantityFactor(len(evidence))
	quality := qualityFactor(evidence)
	diversity := diversityFactor(evidence)
	return clampUpper(quantity*quality*diversity*100, 100)
}

// quantityFactor returns the log-scaled, capped quantity normalization in
// [0, 1]. Zero units yield 0; evidenceQuantityCap or more units yield 1.
func quantityFactor(n int) float64 {
	if n <= 0 {
		return 0
	}
	capf := evidenceQuantityCap
	if float64(n) >= capf {
		return 1
	}
	// log-scaled: ln(1+n)/ln(1+cap), bounded to [0,1].
	return math.Log1p(float64(n)) / math.Log1p(capf)
}

// qualityFactor returns the mean source_confidence of the evidence units,
// clamped to [0, 1].
func qualityFactor(evidence []EvidenceInput) float64 {
	if len(evidence) == 0 {
		return 0
	}
	var sum float64
	for _, e := range evidence {
		sum += clampUpper(e.Quality, 1)
	}
	return sum / float64(len(evidence))
}

// diversityFactor returns the diversity normalization in [0, 1], based on the
// number of distinct provider classes contributing. A single class yields a
// low score; many classes approach 1.
func diversityFactor(evidence []EvidenceInput) float64 {
	classes := make(map[string]struct{}, len(evidence))
	for _, e := range evidence {
		if e.Source != "" {
			classes[e.Source] = struct{}{}
		}
	}
	n := len(classes)
	if n == 0 {
		return 0
	}
	// Map 1 class → 0.25, scaling up so that 4+ classes → 1.0.
	return clampUpper(float64(n)/4, 1)
}
