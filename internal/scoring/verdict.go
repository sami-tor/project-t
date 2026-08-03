package scoring

// MapVerdict derives the deterministic verdict from the threat and confidence
// scores per the mapping table in docs §9.6. The rules, in evaluation order,
// are:
//
//   - threat >= 70 && confidence >= 50 → malicious
//   - threat >= 40 && confidence >= 40 → suspicious
//   - threat <  20 && confidence >= 50 → benign
//   - otherwise                        → unknown
//
// Low confidence never lowers the threat score; it only affects the verdict
// and gates auto-actions (docs §9.3, §9.6).
func MapVerdict(threatScore, confidenceScore float64) Verdict {
	switch {
	case threatScore >= 70 && confidenceScore >= 50:
		return VerdictMalicious
	case threatScore >= 40 && confidenceScore >= 40:
		return VerdictSuspicious
	case threatScore < 20 && confidenceScore >= 50:
		return VerdictBenign
	default:
		return VerdictUnknown
	}
}
