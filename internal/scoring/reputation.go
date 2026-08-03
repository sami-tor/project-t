package scoring

import (
	"math"
	"time"
)

// ReputationEntry is a single historical observation of an IOC's reputation,
// drawn from the Timescale evidence history. It is used to compute the
// reputation score per docs §9.4.
type ReputationEntry struct {
	// Score is the threat score recorded at this observation (0–100).
	Score float64
	// Timestamp is when the observation was recorded.
	Timestamp time.Time
	// Source is the provider or component that produced the observation.
	Source string
}

// reputationHalfLifeDays is the period over which a historical observation's
// contribution decays to half. It controls the recency weighting of the
// reputation score.
const reputationHalfLifeDays = 90.0

// ComputeReputationScore computes the reputation score from the Timescale
// evidence history per docs §9.4. It blends four sub-factors:
//
//   - Trend: slope of the threat score over time (rising → higher reputation).
//   - Stability: inverse variance of scores (stable → higher reputation).
//   - Longevity: how long the IOC has been observed (longer → higher, capped).
//   - Recency: exponential decay weighting toward the most recent malicious
//     observation.
//
// A newly observed IOC with no history returns a neutral score of 50 with
// implicit low confidence. The result is clamped to 0–100.
func ComputeReputationScore(history []ReputationEntry) float64 {
	if len(history) == 0 {
		return 50
	}

	sorted := sortHistoryByTimestamp(history)
	weights := recencyWeights(sorted)
	weightedMean := weightedMeanScore(sorted, weights)
	trend := trendFactor(sorted)
	stability := stabilityFactor(sorted, weightedMean)
	longevity := longevityFactor(sorted)
	recency := recencyFactor(sorted, weights)

	// Blend: recency-weighted mean dominates; trend, stability, and longevity
	// adjust it within bounded deltas.
	score := weightedMean*0.5 + trend*0.2 + stability*0.15 + longevity*0.15
	// Recency nudges the score toward (or away from) the most recent
	// observation depending on whether it was more or less malicious than the
	// historical mean.
	latest := sorted[len(sorted)-1].Score
	score += (latest - weightedMean) * recency * 0.1

	return clampUpper(score, 100)
}

// sortHistoryByTimestamp returns a copy of history sorted ascending by
// Timestamp. The input slice is not modified.
func sortHistoryByTimestamp(history []ReputationEntry) []ReputationEntry {
	out := make([]ReputationEntry, len(history))
	copy(out, history)
	// Simple insertion sort: history windows are typically small (bounded by
	// the retention horizon), so an O(n²) sort avoids the sort package import
	// overhead and keeps the package self-contained.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j-1].Timestamp.After(out[j].Timestamp); j-- {
			out[j-1], out[j] = out[j], out[j-1]
		}
	}
	return out
}

// recencyWeights returns exponential decay weights for each entry based on its
// age relative to the most recent entry. Newer entries receive higher weight.
func recencyWeights(history []ReputationEntry) []float64 {
	n := len(history)
	latest := history[n-1].Timestamp
	weights := make([]float64, n)
	var sum float64
	for i, e := range history {
		ageDays := latest.Sub(e.Timestamp).Hours() / 24
		w := math.Exp(-math.Ln2 * ageDays / reputationHalfLifeDays)
		weights[i] = w
		sum += w
	}
	if sum == 0 {
		return weights
	}
	for i := range weights {
		weights[i] /= sum
	}
	return weights
}

// weightedMeanScore returns the recency-weighted mean of the entry scores.
func weightedMeanScore(history []ReputationEntry, weights []float64) float64 {
	var mean float64
	for i, e := range history {
		mean += weights[i] * e.Score
	}
	return mean
}

// trendFactor estimates the trend of the threat score over time. A rising
// trend returns a value above 50 (toward 100); a falling trend returns a value
// below 50 (toward 0). With a single observation the trend is neutral (50).
func trendFactor(history []ReputationEntry) float64 {
	n := len(history)
	if n < 2 {
		return 50
	}
	first := history[0].Score
	last := history[n-1].Score
	// Map a delta of ±100 onto ±50 around the neutral 50 midpoint.
	delta := last - first
	return clampUpper(50+delta*0.5, 100)
}

// stabilityFactor returns a value in [0, 100] that is high when scores are
// stable (low variance) and low when they fluctuate. Stability is computed as
// the inverse of the standard deviation, scaled so that a stddev of 0 yields
// 100 and a stddev of 50 yields 0.
func stabilityFactor(history []ReputationEntry, mean float64) float64 {
	n := float64(len(history))
	if n < 2 {
		return 50
	}
	var sumSq float64
	for _, e := range history {
		d := e.Score - mean
		sumSq += d * d
	}
	stddev := math.Sqrt(sumSq / n)
	// stddev of 0 → 100, stddev of 50 → 0.
	return clampUpper(100-2*stddev, 100)
}

// longevityFactor returns a value in [0, 100] reflecting how long the IOC has
// been observed. The span from first to last observation is mapped so that 0
// days yields 0 and 365 days (or more) yields 100.
func longevityFactor(history []ReputationEntry) float64 {
	span := history[len(history)-1].Timestamp.Sub(history[0].Timestamp)
	days := span.Hours() / 24
	return clampUpper(days/365*100, 100)
}

// recencyFactor returns a value in [0, 1] reflecting how recent the most
// recent observation is relative to the decay window. It is the weight of the
// most recent entry before normalization, i.e. always 1 for the latest entry;
// this helper is kept for clarity of the blend formula.
func recencyFactor(_ []ReputationEntry, weights []float64) float64 {
	if len(weights) == 0 {
		return 0
	}
	return weights[len(weights)-1]
}
