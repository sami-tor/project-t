package scoring

// ComputeConfidenceScore computes the confidence score from four factors, each
// in the range 0–1, per docs §9.3:
//
//	confidence = clampUpper(100 * (coverage * agreement * recency * sourceQuality), 100)
//
// Coverage is the fraction of expected evidence dimensions present. Agreement
// is 1 minus the normalized variance across provider verdicts. Recency is the
// mean recency factor of the evidence. SourceQuality is the mean
// source_confidence of contributing providers. Inputs outside [0,1] are
// clamped before use. Low confidence never lowers the threat score; it lowers
// trust in the score and gates auto-actions.
func ComputeConfidenceScore(coverage, agreement, recency, sourceQuality float64) float64 {
	c := clampUpper(coverage, 1)
	a := clampUpper(agreement, 1)
	r := clampUpper(recency, 1)
	sq := clampUpper(sourceQuality, 1)
	return clampUpper(c*a*r*sq*100, 100)
}
