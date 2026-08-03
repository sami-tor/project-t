package scoring

// ThreatSignals holds the normalized evidence signals (each in the range 0–1)
// that are combined into the deterministic threat score per docs §9.2.
type ThreatSignals struct {
	// ReputationSignal is the normalized reputation signal (0–1), derived from
	// provider reputation scores and historical reputation.
	ReputationSignal float64
	// EvidenceSignal is the normalized evidence signal (0–1), derived from
	// provider verdicts, detection ratios, and tags.
	EvidenceSignal float64
	// CorrelationSignal is the normalized correlation signal (0–1), derived
	// from relationships to known-malicious infrastructure and
	// actor/campaign linkages.
	CorrelationSignal float64
	// AISignal is the normalized AI-derived signal (0–1), derived from
	// ATT&CK technique coverage and embedding similarity. It carries low
	// base confidence until validated.
	AISignal float64
}

// ComputeThreatScore computes the deterministic threat score as a weighted sum
// of the normalized evidence signals, scaled to 0–100 and clamped to that
// range. The weights are normalized so they sum to 1.0 within the active
// signal set (docs §9.2). A zero-weight input uses DefaultWeights.
//
// threat = clampUpper(100 * Σ (w_i · v_i), 100)
func ComputeThreatScore(weights ScoreWeights, signals ThreatSignals) float64 {
	w := normalizeWeights(weights)
	raw := w.Reputation*signals.ReputationSignal +
		w.Evidence*signals.EvidenceSignal +
		w.Correlation*signals.CorrelationSignal +
		w.AIConfidence*signals.AISignal
	return clampUpper(raw*100, 100)
}

// normalizeWeights returns weights scaled so their sum is 1.0. If all weights
// are zero, DefaultWeights are returned so the result is well-defined.
func normalizeWeights(w ScoreWeights) ScoreWeights {
	sum := w.Reputation + w.Evidence + w.Correlation + w.AIConfidence
	if sum == 0 {
		return DefaultWeights()
	}
	if sum == 1 {
		return w
	}
	return ScoreWeights{
		Reputation:   w.Reputation / sum,
		Evidence:     w.Evidence / sum,
		Correlation:  w.Correlation / sum,
		AIConfidence: w.AIConfidence / sum,
	}
}

// clampUpper constrains v to the inclusive range [0, hi]. The lower bound is
// fixed at 0 because every score and normalization factor in this package is
// non-negative.
func clampUpper(v, hi float64) float64 {
	if v < 0 {
		return 0
	}
	if v > hi {
		return hi
	}
	return v
}
