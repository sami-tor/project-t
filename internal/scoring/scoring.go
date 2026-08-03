package scoring

// Verdict represents the final deterministic verdict for an IOC, derived from
// the threat and confidence scores per the mapping table in docs §9.6.
type Verdict string

const (
	// VerdictBenign indicates the IOC is assessed as not malicious.
	VerdictBenign Verdict = "benign"
	// VerdictSuspicious indicates the IOC is ambiguous and warrants review.
	VerdictSuspicious Verdict = "suspicious"
	// VerdictMalicious indicates the IOC is assessed as malicious/harmful.
	VerdictMalicious Verdict = "malicious"
	// VerdictUnknown indicates there is insufficient evidence to decide.
	VerdictUnknown Verdict = "unknown"
)

// ScoreSet contains all four scores for an IOC plus the derived verdict. Each
// score is in the range 0–100. See docs §9.1 for the meaning of each
// dimension.
type ScoreSet struct {
	// ThreatScore is the likelihood the IOC is malicious/harmful (0–100).
	ThreatScore float64
	// ConfidenceScore is how confident the platform is in the threat score
	// (0–100).
	ConfidenceScore float64
	// ReputationScore is the historical reputation of the IOC (0–100).
	ReputationScore float64
	// EvidenceScore reflects the quantity, quality, and diversity of the
	// underlying evidence (0–100).
	EvidenceScore float64
	// Verdict is the deterministic verdict derived from ThreatScore and
	// ConfidenceScore.
	Verdict Verdict
}

// ScoreWeights are the configurable policy weights used to combine evidence
// signals into the threat score. Per-signal weights are normalized so their
// sum is 1.0 within the active signal set (docs §9.2.2).
type ScoreWeights struct {
	// Reputation is the weight applied to the reputation signal.
	Reputation float64
	// Evidence is the weight applied to the evidence signal.
	Evidence float64
	// Correlation is the weight applied to the correlation signal.
	Correlation float64
	// AIConfidence is the weight applied to the AI-derived signal.
	AIConfidence float64
}

// DefaultWeights returns the default policy weights for the threat score. The
// returned weights sum to 1.0 and may be tuned per tenant via policy.
func DefaultWeights() ScoreWeights {
	return ScoreWeights{
		Reputation:   0.30,
		Evidence:     0.25,
		Correlation:  0.25,
		AIConfidence: 0.20,
	}
}

// ScoringEngine computes the deterministic ScoreSet for an IOC from its
// evidence. It is safe for concurrent use: the engine holds only read-only
// configuration after construction.
type ScoringEngine struct {
	weights ScoreWeights
}

// NewScoringEngine creates a ScoringEngine with the given policy weights. If
// weights is the zero value, DefaultWeights are used instead.
func NewScoringEngine(weights ScoreWeights) *ScoringEngine {
	if weights.Reputation == 0 && weights.Evidence == 0 &&
		weights.Correlation == 0 && weights.AIConfidence == 0 {
		weights = DefaultWeights()
	}
	return &ScoringEngine{weights: weights}
}

// EngineInput is the full set of inputs required to compute a ScoreSet. It
// bundles the inputs for all four sub-scores so the engine can compute them in
// a single call.
type EngineInput struct {
	// Signals are the normalized evidence signals used for the threat score.
	Signals ThreatSignals
	// Coverage is the fraction of expected evidence dimensions present (0–1).
	Coverage float64
	// Agreement is 1 minus the normalized variance across provider verdicts
	// (0–1).
	Agreement float64
	// Recency is the mean recency factor of the evidence (0–1).
	Recency float64
	// SourceQuality is the mean source_confidence of contributing providers
	// (0–1).
	SourceQuality float64
	// ReputationHistory is the Timescale evidence history used for the
	// reputation score.
	ReputationHistory []ReputationEntry
	// Evidence is the list of evidence units used for the evidence score.
	Evidence []EvidenceInput
}

// Compute produces the full ScoreSet for the given input. It computes each
// sub-score independently and derives the verdict from the threat and
// confidence scores. It never panics; on internal failure the verdict is
// unknown (docs §9.11). The input is passed by pointer because EngineInput is
// a large struct.
func (e *ScoringEngine) Compute(in *EngineInput) ScoreSet {
	threat := ComputeThreatScore(e.weights, in.Signals)
	confidence := ComputeConfidenceScore(in.Coverage, in.Agreement, in.Recency, in.SourceQuality)
	reputation := ComputeReputationScore(in.ReputationHistory)
	evidence := ComputeEvidenceScore(in.Evidence)
	return ScoreSet{
		ThreatScore:     threat,
		ConfidenceScore: confidence,
		ReputationScore: reputation,
		EvidenceScore:   evidence,
		Verdict:         MapVerdict(threat, confidence),
	}
}
