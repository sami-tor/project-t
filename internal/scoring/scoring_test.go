package scoring

import (
	"math"
	"testing"
	"time"
)

// approxEqual reports whether a and b are equal within a small tolerance,
// suitable for comparing floating-point scores.
func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestComputeThreatScore(t *testing.T) {
	tests := []struct {
		name    string
		weights ScoreWeights
		signals ThreatSignals
		want    float64
	}{
		{
			name:    "all zero signals yields zero",
			weights: DefaultWeights(),
			signals: ThreatSignals{},
			want:    0,
		},
		{
			name:    "all max signals yields 100",
			weights: DefaultWeights(),
			signals: ThreatSignals{
				ReputationSignal:  1,
				EvidenceSignal:    1,
				CorrelationSignal: 1,
				AISignal:          1,
			},
			want: 100,
		},
		{
			name:    "weighted sum with default weights",
			weights: DefaultWeights(),
			signals: ThreatSignals{
				ReputationSignal:  0.5,
				EvidenceSignal:    0.5,
				CorrelationSignal: 0.5,
				AISignal:          0.5,
			},
			want: 50,
		},
		{
			name: "custom weights normalized",
			weights: ScoreWeights{
				Reputation:   2,
				Evidence:     2,
				Correlation:  2,
				AIConfidence: 2,
			},
			signals: ThreatSignals{
				ReputationSignal:  1,
				EvidenceSignal:    1,
				CorrelationSignal: 1,
				AISignal:          1,
			},
			want: 100,
		},
		{
			name: "single signal dominance",
			weights: ScoreWeights{
				Reputation:   1,
				Evidence:     0,
				Correlation:  0,
				AIConfidence: 0,
			},
			signals: ThreatSignals{
				ReputationSignal:  0.8,
				EvidenceSignal:    1,
				CorrelationSignal: 1,
				AISignal:          1,
			},
			want: 80,
		},
		{
			name:    "clamped above 100",
			weights: DefaultWeights(),
			signals: ThreatSignals{
				ReputationSignal:  2,
				EvidenceSignal:    2,
				CorrelationSignal: 2,
				AISignal:          2,
			},
			want: 100,
		},
		{
			name:    "zero weights falls back to defaults",
			weights: ScoreWeights{},
			signals: ThreatSignals{
				ReputationSignal:  1,
				EvidenceSignal:    1,
				CorrelationSignal: 1,
				AISignal:          1,
			},
			want: 100,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeThreatScore(tc.weights, tc.signals)
			if !approxEqual(got, tc.want) {
				t.Fatalf("ComputeThreatScore() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestComputeConfidenceScore(t *testing.T) {
	tests := []struct {
		name       string
		coverage   float64
		agreement  float64
		recency    float64
		sourceQual float64
		want       float64
	}{
		{
			name:       "all max factors yields 100",
			coverage:   1,
			agreement:  1,
			recency:    1,
			sourceQual: 1,
			want:       100,
		},
		{
			name:       "all zero factors yields 0",
			coverage:   0,
			agreement:  0,
			recency:    0,
			sourceQual: 0,
			want:       0,
		},
		{
			name:       "half factors yields 6.25",
			coverage:   0.5,
			agreement:  0.5,
			recency:    0.5,
			sourceQual: 0.5,
			want:       6.25,
		},
		{
			name:       "one zero factor zeroes the product",
			coverage:   1,
			agreement:  0,
			recency:    1,
			sourceQual: 1,
			want:       0,
		},
		{
			name:       "inputs clamped to [0,1]",
			coverage:   2,
			agreement:  2,
			recency:    2,
			sourceQual: 2,
			want:       100,
		},
		{
			name:       "negative inputs clamped to 0",
			coverage:   -1,
			agreement:  1,
			recency:    1,
			sourceQual: 1,
			want:       0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeConfidenceScore(tc.coverage, tc.agreement, tc.recency, tc.sourceQual)
			if !approxEqual(got, tc.want) {
				t.Fatalf("ComputeConfidenceScore() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestComputeReputationScore(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		history []ReputationEntry
		check   func(t *testing.T, got float64)
	}{
		{
			name:    "empty history returns neutral 50",
			history: nil,
			check: func(t *testing.T, got float64) {
				if !approxEqual(got, 50) {
					t.Fatalf("empty history: got %v, want 50", got)
				}
			},
		},
		{
			name: "single observation near neutral",
			history: []ReputationEntry{
				{Score: 80, Timestamp: base, Source: "feed"},
			},
			check: func(t *testing.T, got float64) {
				if got < 40 || got > 90 {
					t.Fatalf("single observation: got %v, want in [40,90]", got)
				}
			},
		},
		{
			name: "rising trend increases score",
			history: []ReputationEntry{
				{Score: 20, Timestamp: base, Source: "feed"},
				{Score: 60, Timestamp: base.AddDate(0, 0, 30), Source: "feed"},
				{Score: 90, Timestamp: base.AddDate(0, 0, 60), Source: "feed"},
			},
			check: func(t *testing.T, got float64) {
				if got < 55 {
					t.Fatalf("rising trend: got %v, want >= 55", got)
				}
			},
		},
		{
			name: "falling trend decreases score",
			history: []ReputationEntry{
				{Score: 90, Timestamp: base, Source: "feed"},
				{Score: 60, Timestamp: base.AddDate(0, 0, 30), Source: "feed"},
				{Score: 20, Timestamp: base.AddDate(0, 0, 60), Source: "feed"},
			},
			check: func(t *testing.T, got float64) {
				if got > 40 {
					t.Fatalf("falling trend: got %v, want <= 40", got)
				}
			},
		},
		{
			name: "stable history yields high stability",
			history: []ReputationEntry{
				{Score: 70, Timestamp: base, Source: "feed"},
				{Score: 70, Timestamp: base.AddDate(0, 0, 30), Source: "feed"},
				{Score: 70, Timestamp: base.AddDate(0, 0, 60), Source: "feed"},
			},
			check: func(t *testing.T, got float64) {
				if got < 55 || got > 75 {
					t.Fatalf("stable history: got %v, want in [55,75]", got)
				}
			},
		},
		{
			name: "result clamped to 0-100",
			history: []ReputationEntry{
				{Score: 100, Timestamp: base, Source: "feed"},
				{Score: 100, Timestamp: base.AddDate(1, 0, 0), Source: "feed"},
			},
			check: func(t *testing.T, got float64) {
				if got < 0 || got > 100 {
					t.Fatalf("clamp: got %v, want in [0,100]", got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeReputationScore(tc.history)
			tc.check(t, got)
		})
	}
}

func TestComputeEvidenceScore(t *testing.T) {
	tests := []struct {
		name     string
		evidence []EvidenceInput
		want     float64
		check    func(t *testing.T, got float64)
	}{
		{
			name:     "empty evidence yields 0",
			evidence: nil,
			want:     0,
			check:    nil,
		},
		{
			name: "single source single unit low diversity",
			evidence: []EvidenceInput{
				{Source: "av", Quality: 1, Field: "verdict"},
			},
			check: func(t *testing.T, got float64) {
				// quantity ~ ln(2)/ln(65), quality 1, diversity 0.25
				if got < 0 || got > 20 {
					t.Fatalf("single unit: got %v, want in [0,20]", got)
				}
			},
		},
		{
			name: "four diverse sources high score",
			evidence: []EvidenceInput{
				{Source: "av", Quality: 1, Field: "verdict"},
				{Source: "threat_feed", Quality: 1, Field: "verdict"},
				{Source: "sandbox", Quality: 1, Field: "verdict"},
				{Source: "correlation", Quality: 1, Field: "verdict"},
			},
			check: func(t *testing.T, got float64) {
				// diversity=1, quality=1, quantity=ln(5)/ln(65)~0.386
				if got < 30 || got > 45 {
					t.Fatalf("four diverse sources: got %v, want in [30,45]", got)
				}
			},
		},
		{
			name: "zero quality zeroes score",
			evidence: []EvidenceInput{
				{Source: "av", Quality: 0, Field: "verdict"},
				{Source: "threat_feed", Quality: 0, Field: "verdict"},
			},
			want:  0,
			check: nil,
		},
		{
			name: "clamped to 100",
			evidence: []EvidenceInput{
				{Source: "a", Quality: 1, Field: "f"},
				{Source: "b", Quality: 1, Field: "f"},
				{Source: "c", Quality: 1, Field: "f"},
				{Source: "d", Quality: 1, Field: "f"},
			},
			check: func(t *testing.T, got float64) {
				if got < 0 || got > 100 {
					t.Fatalf("clamp: got %v, want in [0,100]", got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeEvidenceScore(tc.evidence)
			if tc.check != nil {
				tc.check(t, got)
			} else if !approxEqual(got, tc.want) {
				t.Fatalf("ComputeEvidenceScore() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMapVerdict(t *testing.T) {
	tests := []struct {
		name       string
		threat     float64
		confidence float64
		want       Verdict
	}{
		{"malicious high", 90, 80, VerdictMalicious},
		{"malicious boundary", 70, 50, VerdictMalicious},
		{"suspicious mid", 50, 50, VerdictSuspicious},
		{"suspicious boundary", 40, 40, VerdictSuspicious},
		{"benign low threat high confidence", 10, 60, VerdictBenign},
		{"benign boundary", 19, 50, VerdictBenign},
		{"unknown low confidence", 90, 30, VerdictUnknown},
		{"unknown mid threat low confidence", 50, 30, VerdictUnknown},
		{"unknown low threat low confidence", 10, 30, VerdictUnknown},
		{"unknown gap 20-40 threat", 25, 60, VerdictUnknown},
		{"unknown gap 20-40 threat low confidence", 30, 30, VerdictUnknown},
		{"malicious just above threshold", 70.01, 50.01, VerdictMalicious},
		{"benign just below threshold", 19.99, 50.01, VerdictBenign},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MapVerdict(tc.threat, tc.confidence)
			if got != tc.want {
				t.Fatalf("MapVerdict(%v, %v) = %q, want %q",
					tc.threat, tc.confidence, got, tc.want)
			}
		})
	}
}

func TestScoringEngineCompute(t *testing.T) {
	engine := NewScoringEngine(DefaultWeights())

	t.Run("malicious IOC", func(t *testing.T) {
		in := EngineInput{
			Signals: ThreatSignals{
				ReputationSignal:  0.9,
				EvidenceSignal:    0.9,
				CorrelationSignal: 0.9,
				AISignal:          0.9,
			},
			Coverage:      1,
			Agreement:     1,
			Recency:       1,
			SourceQuality: 1,
			ReputationHistory: []ReputationEntry{
				{Score: 90, Timestamp: time.Now(), Source: "feed"},
			},
			Evidence: []EvidenceInput{
				{Source: "av", Quality: 1, Field: "verdict"},
				{Source: "threat_feed", Quality: 1, Field: "verdict"},
				{Source: "sandbox", Quality: 1, Field: "verdict"},
				{Source: "correlation", Quality: 1, Field: "verdict"},
			},
		}
		ss := engine.Compute(&in)
		if ss.Verdict != VerdictMalicious {
			t.Fatalf("verdict = %q, want %q", ss.Verdict, VerdictMalicious)
		}
		if !approxEqual(ss.ThreatScore, 90) {
			t.Fatalf("threat = %v, want 90", ss.ThreatScore)
		}
		if !approxEqual(ss.ConfidenceScore, 100) {
			t.Fatalf("confidence = %v, want 100", ss.ConfidenceScore)
		}
	})

	t.Run("benign IOC", func(t *testing.T) {
		in := EngineInput{
			Signals: ThreatSignals{
				ReputationSignal:  0.05,
				EvidenceSignal:    0.05,
				CorrelationSignal: 0.05,
				AISignal:          0.05,
			},
			Coverage:      1,
			Agreement:     1,
			Recency:       1,
			SourceQuality: 1,
			Evidence: []EvidenceInput{
				{Source: "av", Quality: 1, Field: "verdict"},
				{Source: "threat_feed", Quality: 1, Field: "verdict"},
				{Source: "sandbox", Quality: 1, Field: "verdict"},
				{Source: "correlation", Quality: 1, Field: "verdict"},
			},
		}
		ss := engine.Compute(&in)
		if ss.Verdict != VerdictBenign {
			t.Fatalf("verdict = %q, want %q (threat=%v, conf=%v)",
				ss.Verdict, VerdictBenign, ss.ThreatScore, ss.ConfidenceScore)
		}
	})

	t.Run("unknown IOC with no evidence", func(t *testing.T) {
		in := EngineInput{}
		ss := engine.Compute(&in)
		if ss.Verdict != VerdictUnknown {
			t.Fatalf("verdict = %q, want %q", ss.Verdict, VerdictUnknown)
		}
		if !approxEqual(ss.ThreatScore, 0) {
			t.Fatalf("threat = %v, want 0", ss.ThreatScore)
		}
		if !approxEqual(ss.ConfidenceScore, 0) {
			t.Fatalf("confidence = %v, want 0", ss.ConfidenceScore)
		}
		if !approxEqual(ss.ReputationScore, 50) {
			t.Fatalf("reputation = %v, want 50", ss.ReputationScore)
		}
		if !approxEqual(ss.EvidenceScore, 0) {
			t.Fatalf("evidence = %v, want 0", ss.EvidenceScore)
		}
	})

	t.Run("suspicious IOC", func(t *testing.T) {
		in := EngineInput{
			Signals: ThreatSignals{
				ReputationSignal:  0.5,
				EvidenceSignal:    0.5,
				CorrelationSignal: 0.5,
				AISignal:          0.5,
			},
			Coverage:      0.8,
			Agreement:     0.8,
			Recency:       0.8,
			SourceQuality: 0.8,
			Evidence: []EvidenceInput{
				{Source: "av", Quality: 0.8, Field: "verdict"},
				{Source: "threat_feed", Quality: 0.8, Field: "verdict"},
			},
		}
		ss := engine.Compute(&in)
		if ss.Verdict != VerdictSuspicious {
			t.Fatalf("verdict = %q, want %q (threat=%v, conf=%v)",
				ss.Verdict, VerdictSuspicious, ss.ThreatScore, ss.ConfidenceScore)
		}
		if !approxEqual(ss.ThreatScore, 50) {
			t.Fatalf("threat = %v, want 50", ss.ThreatScore)
		}
	})
}

func TestNewScoringEngineDefaultWeights(t *testing.T) {
	e := NewScoringEngine(ScoreWeights{})
	in := EngineInput{
		Signals: ThreatSignals{
			ReputationSignal:  1,
			EvidenceSignal:    1,
			CorrelationSignal: 1,
			AISignal:          1,
		},
	}
	ss := e.Compute(&in)
	if !approxEqual(ss.ThreatScore, 100) {
		t.Fatalf("zero-value weights should fall back to defaults; threat = %v, want 100",
			ss.ThreatScore)
	}
}

func TestDefaultWeightsSumToOne(t *testing.T) {
	w := DefaultWeights()
	sum := w.Reputation + w.Evidence + w.Correlation + w.AIConfidence
	if !approxEqual(sum, 1.0) {
		t.Fatalf("DefaultWeights sum = %v, want 1.0", sum)
	}
}

func TestVerdictConstants(t *testing.T) {
	if VerdictBenign != "benign" {
		t.Fatalf("VerdictBenign = %q, want %q", VerdictBenign, "benign")
	}
	if VerdictSuspicious != "suspicious" {
		t.Fatalf("VerdictSuspicious = %q, want %q", VerdictSuspicious, "suspicious")
	}
	if VerdictMalicious != "malicious" {
		t.Fatalf("VerdictMalicious = %q, want %q", VerdictMalicious, "malicious")
	}
	if VerdictUnknown != "unknown" {
		t.Fatalf("VerdictUnknown = %q, want %q", VerdictUnknown, "unknown")
	}
}
