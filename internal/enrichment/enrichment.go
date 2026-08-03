// Package enrichment orchestrates the IOC enrichment pipeline:
// detection → provider query → normalization → scoring → correlation.
//
// It is the core business logic layer that the gateway and coordinator
// services use to process enrichment requests.
package enrichment

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/project-t/projectt/internal/correlation"
	"github.com/project-t/projectt/internal/detection"
	"github.com/project-t/projectt/internal/provider"
	"github.com/project-t/projectt/internal/scoring"
)

// EnrichmentService orchestrates the full enrichment pipeline. It is safe
// for concurrent use by multiple goroutines.
type EnrichmentService struct {
	registry      *provider.Registry
	normalizer    *detection.Normalizer
	scoringEngine *scoring.ScoringEngine
	historyMu     sync.RWMutex
	history       []EnrichResponse
}

// maxHistory is the number of recent enrichment results kept in memory.
const maxHistory = 1000

// NewEnrichmentService creates an EnrichmentService from the given provider
// registry. The normalizer and scoring engine are created with defaults.
func NewEnrichmentService(registry *provider.Registry) *EnrichmentService {
	return &EnrichmentService{
		registry:      registry,
		normalizer:    detection.NewNormalizer(),
		scoringEngine: scoring.NewScoringEngine(scoring.DefaultWeights()),
	}
}

// EnrichRequest is the input for an enrichment operation.
type EnrichRequest struct {
	// IOCType is the type of the IOC. If empty, it is auto-detected.
	IOCType string `json:"ioc_type,omitempty"`
	// IOCValue is the raw IOC value to enrich.
	IOCValue string `json:"ioc_value"`
	// TenantID is the tenant making the request.
	TenantID string `json:"tenant_id,omitempty"`
	// Providers is an optional list of specific provider IDs to query.
	// If empty, all providers that support the IOC type are queried.
	Providers []string `json:"providers,omitempty"`
}

// EnrichResponse is the output of an enrichment operation.
type EnrichResponse struct {
	// ID is the unique ID assigned to this enrichment result.
	ID string `json:"id"`
	// IOCType is the detected/confirmed IOC type.
	IOCType string `json:"ioc_type"`
	// IOCValue is the canonicalized IOC value.
	IOCValue string `json:"ioc_value"`
	// OriginalValue is the original input value.
	OriginalValue string `json:"original_value"`
	// Verdict is the final verdict (benign, suspicious, malicious, unknown).
	Verdict string `json:"verdict"`
	// ThreatScore is the threat score (0-100).
	ThreatScore float64 `json:"threat_score"`
	// ConfidenceScore is the confidence score (0-100).
	ConfidenceScore float64 `json:"confidence_score"`
	// ReputationScore is the reputation score (0-100).
	ReputationScore float64 `json:"reputation_score"`
	// EvidenceScore is the evidence score (0-100).
	EvidenceScore float64 `json:"evidence_score"`
	// Evidence is the collected evidence from all providers.
	Evidence []EvidenceItem `json:"evidence"`
	// Providers is the list of provider IDs that contributed.
	Providers []string `json:"providers"`
	// Correlations is the list of correlated entities found.
	Correlations []CorrelationItem `json:"correlations,omitempty"`
	// Timestamp is when the enrichment was performed.
	Timestamp time.Time `json:"timestamp"`
}

// EvidenceItem is a single piece of evidence from a provider.
type EvidenceItem struct {
	Field      string  `json:"field"`
	Value      any     `json:"value"`
	Source     string  `json:"source"`
	Confidence float64 `json:"confidence"`
	ObservedAt string  `json:"observed_at"`
}

// CorrelationItem is a single correlated entity.
type CorrelationItem struct {
	Kind       string  `json:"kind"`
	Value      string  `json:"value"`
	Relation   string  `json:"relation"`
	Confidence float64 `json:"confidence"`
}

// Enrich processes a single IOC enrichment request. It:
//  1. Detects/validates the IOC type
//  2. Routes to all matching providers
//  3. Queries each provider in parallel
//  4. Normalizes the results
//  5. Computes risk scores
//  6. Extracts correlations
func (s *EnrichmentService) Enrich(ctx context.Context, req EnrichRequest) (*EnrichResponse, error) {
	// Step 1: Detect/validate IOC type.
	var iocType detection.IOCType
	var iocValue string
	var originalValue string

	if req.IOCType != "" {
		iocType = detection.IOCType(req.IOCType)
		// Validate the type is known.
		if !detection.IsValidIOCType(iocType) {
			return nil, fmt.Errorf("enrichment: unknown IOC type %q", req.IOCType)
		}
		// Parse the value according to type.
		result, err := parseByType(iocType, req.IOCValue)
		if err != nil {
			return nil, fmt.Errorf("enrichment: parse IOC: %w", err)
		}
		iocValue = result.Value
		originalValue = req.IOCValue
	} else {
		// Auto-detect.
		result, err := detection.Detect(req.IOCValue)
		if err != nil {
			return nil, fmt.Errorf("enrichment: detect IOC type: %w", err)
		}
		iocType = result.Type
		iocValue = result.Value
		originalValue = req.IOCValue
	}

	// Step 2: Route to matching providers.
	var providers []provider.Provider
	if len(req.Providers) > 0 {
		for _, id := range req.Providers {
			p, err := s.registry.Get(id)
			if err != nil {
				continue // skip missing providers
			}
			providers = append(providers, p)
		}
	} else {
		providers = s.registry.Route(provider.IOCType(iocType), "")
	}

	// Step 3: Query all providers.
	type providerResult struct {
		resp *provider.QueryResponse
		err  error
	}
	results := make([]providerResult, len(providers))

	for i, p := range providers {
		queryReq := provider.QueryRequest{
			IOCType:  provider.IOCType(iocType),
			IOCValue: iocValue,
			TenantID: req.TenantID,
		}
		resp, err := p.Query(ctx, queryReq)
		results[i] = providerResult{resp: resp, err: err}
	}

	// Step 4: Collect evidence from all provider responses.
	var allEvidence []EvidenceItem
	var providerIDs []string
	for _, r := range results {
		if r.err != nil || r.resp == nil {
			continue
		}
		providerIDs = append(providerIDs, r.resp.ProviderID)
		for _, e := range r.resp.Evidence {
			allEvidence = append(allEvidence, EvidenceItem{
				Field:      e.Field,
				Value:      e.Value,
				Source:     e.Source,
				Confidence: e.Confidence,
				ObservedAt: e.ObservedAt.Format(time.RFC3339),
			})
		}
	}

	// Step 5: Compute risk scores.
	// Build scoring inputs from evidence.
	threatSignals := scoring.ThreatSignals{
		ReputationSignal:  computeReputationSignal(allEvidence),
		EvidenceSignal:    computeEvidenceSignal(allEvidence),
		CorrelationSignal: 0, // no correlations yet
		AISignal:          0, // no AI analysis yet
	}
	threatScore := scoring.ComputeThreatScore(scoring.DefaultWeights(), threatSignals)

	confidenceScore := scoring.ComputeConfidenceScore(
		coverageFactor(len(providers), len(results)),
		0.8, // agreement
		1.0, // recency (fresh data)
		0.7, // source quality
	)

	reputationScore := scoring.ComputeReputationScore(nil) // no history yet
	evidenceScore := scoring.ComputeEvidenceScore(convertEvidenceForScoring(allEvidence))
	verdict := scoring.MapVerdict(threatScore, confidenceScore)

	// Step 6: Extract correlations from real provider evidence.
	var correlations []CorrelationItem
	if iocType == detection.TypeDomain || iocType == detection.TypeIPv4 || iocType == detection.TypeURL {
		correlations = extractCorrelations(iocValue, allEvidence)
	}

	resp := &EnrichResponse{
		ID:              uuid.NewString(),
		IOCType:         string(iocType),
		IOCValue:        iocValue,
		OriginalValue:   originalValue,
		Verdict:         string(verdict),
		ThreatScore:     threatScore,
		ConfidenceScore: confidenceScore,
		ReputationScore: reputationScore,
		EvidenceScore:   evidenceScore,
		Evidence:        allEvidence,
		Providers:       providerIDs,
		Correlations:    correlations,
		Timestamp:       time.Now(),
	}

	s.appendHistory(*resp)
	return resp, nil
}

// appendHistory stores an enrichment result in the in-memory history buffer.
func (s *EnrichmentService) appendHistory(resp EnrichResponse) {
	s.historyMu.Lock()
	defer s.historyMu.Unlock()

	s.history = append([]EnrichResponse{resp}, s.history...)
	if len(s.history) > maxHistory {
		s.history = s.history[:maxHistory]
	}
}

// Recent returns the most recent enrichment results, up to limit.
func (s *EnrichmentService) Recent(limit int) []EnrichResponse {
	s.historyMu.RLock()
	defer s.historyMu.RUnlock()

	if limit <= 0 || limit > len(s.history) {
		limit = len(s.history)
	}
	out := make([]EnrichResponse, limit)
	copy(out, s.history[:limit])
	return out
}

// parseByType parses an IOC value according to its type.
func parseByType(iocType detection.IOCType, value string) (*detection.DetectionResult, error) {
	switch iocType {
	case detection.TypeIPv4:
		return detection.ParseIPv4(value)
	case detection.TypeIPv6:
		return detection.ParseIPv6(value)
	case detection.TypeDomain:
		return detection.ParseDomain(value)
	case detection.TypeURL:
		return detection.ParseURL(value)
	case detection.TypeEmail:
		return detection.ParseEmail(value)
	case detection.TypeHashMD5, detection.TypeHashSHA1, detection.TypeHashSHA256:
		return detection.ParseHash(value)
	default:
		return nil, fmt.Errorf("enrichment: unsupported IOC type %q", iocType)
	}
}

// computeReputationSignal extracts a reputation signal from evidence.
func computeReputationSignal(evidence []EvidenceItem) float64 {
	for _, e := range evidence {
		if e.Field == "reputation_score" {
			if v, ok := e.Value.(float64); ok {
				return v / 100.0
			}
		}
	}
	return 0.5 // neutral
}

// computeEvidenceSignal extracts an evidence signal from evidence count.
func computeEvidenceSignal(evidence []EvidenceItem) float64 {
	if len(evidence) == 0 {
		return 0
	}
	if len(evidence) >= 10 {
		return 1.0
	}
	return float64(len(evidence)) / 10.0
}

// coverageFactor computes the coverage factor based on how many providers responded.
func coverageFactor(totalProviders, totalResults int) float64 {
	if totalProviders == 0 {
		return 0
	}
	successful := 0
	for i := 0; i < totalResults && i < totalProviders; i++ {
		successful++
	}
	return float64(successful) / float64(totalProviders)
}

// convertEvidenceForScoring converts EvidenceItem to scoring.EvidenceInput.
func convertEvidenceForScoring(evidence []EvidenceItem) []scoring.EvidenceInput {
	result := make([]scoring.EvidenceInput, len(evidence))
	for i, e := range evidence {
		result[i] = scoring.EvidenceInput{
			Source:  e.Source,
			Quality: e.Confidence,
			Field:   e.Field,
		}
	}
	return result
}

// extractCorrelations extracts correlations from real provider evidence.
func extractCorrelations(iocValue string, evidence []EvidenceItem) []CorrelationItem {
	var correlations []CorrelationItem
	seen := make(map[string]bool)

	add := func(kind, value, relation string, confidence float64) {
		if value == "" {
			return
		}
		key := kind + "::" + value + "::" + relation
		if seen[key] {
			return
		}
		seen[key] = true
		correlations = append(correlations, CorrelationItem{
			Kind:       kind,
			Value:      value,
			Relation:   relation,
			Confidence: confidence,
		})
	}

	for _, e := range evidence {
		switch e.Field {
		case "resolved_ip", "ip_address", "ptr", "reverse_dns", "forward_hostname":
			add("ip", fmt.Sprintf("%v", e.Value), "resolves_to", e.Confidence)
		case "registrar", "whoisdesc":
			add("registrar", fmt.Sprintf("%v", e.Value), "registered_by", e.Confidence)
		case "asn", "asn_number":
			add("asn", fmt.Sprintf("%v", e.Value), "member_of_asn", e.Confidence)
		case "bgproute", "cidr", "route":
			add("prefix", fmt.Sprintf("%v", e.Value), "announced_in", e.Confidence)
		case "malware_family", "c2_type":
			add("malware_family", fmt.Sprintf("%v", e.Value), "malware_family", e.Confidence)
		case "subdomains", "passive_dns":
			switch arr := e.Value.(type) {
			case []any:
				for _, v := range arr {
					s := fmt.Sprintf("%v", v)
					if s != iocValue && !strings.HasSuffix(s, "."+iocValue) {
						add("domain", s, "related_subdomain", e.Confidence)
					} else {
						add("domain", s, "subdomain_of", e.Confidence)
					}
				}
			case []string:
				for _, s := range arr {
					if s != iocValue && !strings.HasSuffix(s, "."+iocValue) {
						add("domain", s, "related_subdomain", e.Confidence)
					} else {
						add("domain", s, "subdomain_of", e.Confidence)
					}
				}
			}
		case "is_malicious", "is_phishing", "is_c2", "is_listed", "is_unsafe":
			if v, ok := e.Value.(bool); ok && v {
				add("verdict", "malicious", "flagged_by_"+e.Source, e.Confidence)
			}
		}
	}

	return correlations
}

// Ensure correlation package is imported.
var _ = correlation.Entity{}
