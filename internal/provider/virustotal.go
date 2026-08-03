package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

const (
	vtProviderID      = "virustotal"
	vtProviderVersion = "1.0.0"
	vtAPIBase         = "https://www.virustotal.com/api/v3/"
	vtAPIKeyEnv       = "VIRUSTOTAL_API_KEY"
)

type VirusTotalProvider struct {
	caps Capabilities
}

var _ Provider = (*VirusTotalProvider)(nil)

func NewVirusTotalProvider() *VirusTotalProvider {
	return &VirusTotalProvider{
		caps: Capabilities{
			ID:             vtProviderID,
			Version:        vtProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6, IOCTypeDomain, IOCTypeURL, IOCTypeHashMD5, IOCTypeHashSHA1, IOCTypeHashSHA256},
			Operations:     []Operation{OperationReputation, OperationMalware},
			RateLimitRPS:   4,
			RateLimitBurst: 4,
		},
	}
}

func (p *VirusTotalProvider) Capabilities() Capabilities { return p.caps }

func (p *VirusTotalProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !hasAPIKey(vtAPIKeyEnv) {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: vtProviderID,
			Evidence:   nil,
		}, nil
	}

	endpoint, err := p.buildEndpoint(req.IOCType, req.IOCValue)
	if err != nil {
		return nil, err
	}

	headers := map[string]string{"x-apikey": getEnvOrEmpty(vtAPIKeyEnv)}

	var raw vtResponse
	if err := httpGet(ctx, endpoint, headers, &raw); err != nil {
		return nil, err
	}

	rawBytes, err := json.Marshal(raw)
	if err != nil {
		rawBytes = nil
	}

	return &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: vtProviderID,
		Evidence:   p.extractEvidence(&raw),
		Raw:        rawBytes,
	}, nil
}

func (p *VirusTotalProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !hasAPIKey(vtAPIKeyEnv) {
		return &HealthStatus{
			Status:    HealthStatusDegraded,
			Message:   "VIRUSTOTAL_API_KEY not set",
			CheckedAt: nowTime(),
		}, nil
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "virustotal provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *VirusTotalProvider) Shutdown(_ context.Context) error { return nil }

func (p *VirusTotalProvider) buildEndpoint(iocType IOCType, iocValue string) (string, error) {
	base := vtAPIBase
	switch iocType {
	case IOCTypeIPv4, IOCTypeIPv6:
		return base + "ip_addresses/" + iocValue, nil
	case IOCTypeDomain:
		return base + "domains/" + iocValue, nil
	case IOCTypeURL:
		urlID := base64.URLEncoding.EncodeToString([]byte(iocValue))
		return base + "urls/" + urlID, nil
	case IOCTypeHashMD5, IOCTypeHashSHA1, IOCTypeHashSHA256:
		return base + "files/" + iocValue, nil
	default:
		return "", fmt.Errorf("virustotal: unsupported IOC type %q", iocType)
	}
}

func (p *VirusTotalProvider) extractEvidence(raw *vtResponse) []Evidence {
	now := nowTime()
	if raw.Data == nil || raw.Data.Attributes == nil {
		return nil
	}

	attrs := raw.Data.Attributes
	var evidence []Evidence

	stats := attrs.LastAnalysisStats
	total := stats.Malicious + stats.Suspicious + stats.Harmless + stats.Undetected
	if total > 0 {
		detectionRatio := float64(stats.Malicious) / float64(total)
		evidence = append(evidence, Evidence{
			Field:      "detection_ratio",
			Value:      detectionRatio,
			Source:     vtProviderID,
			Confidence: 0.95,
			ObservedAt: now,
		})
		evidence = append(evidence, Evidence{
			Field:      "malicious_count",
			Value:      stats.Malicious,
			Source:     vtProviderID,
			Confidence: 0.95,
			ObservedAt: now,
		})
		evidence = append(evidence, Evidence{
			Field:      "total_engines",
			Value:      total,
			Source:     vtProviderID,
			Confidence: 0.95,
			ObservedAt: now,
		})
		isMalicious := stats.Malicious > 0
		evidence = append(evidence, Evidence{
			Field:      "is_malicious",
			Value:      isMalicious,
			Source:     vtProviderID,
			Confidence: 0.9,
			ObservedAt: now,
		})
	}

	if attrs.Reputation != 0 {
		evidence = append(evidence, Evidence{
			Field:      "reputation",
			Value:      attrs.Reputation,
			Source:     vtProviderID,
			Confidence: 0.88,
			ObservedAt: now,
		})
	}

	if len(attrs.Tags) > 0 {
		evidence = append(evidence, Evidence{
			Field:      "tags",
			Value:      attrs.Tags,
			Source:     vtProviderID,
			Confidence: 0.82,
			ObservedAt: now,
		})
	}

	if len(attrs.Categories) > 0 {
		evidence = append(evidence, Evidence{
			Field:      "categories",
			Value:      attrs.Categories,
			Source:     vtProviderID,
			Confidence: 0.8,
			ObservedAt: now,
		})
	}

	return evidence
}

type vtResponse struct {
	Data *vtData `json:"data"`
}

type vtData struct {
	Attributes *vtAttributes `json:"attributes"`
}

type vtAttributes struct {
	LastAnalysisStats vtStats  `json:"last_analysis_stats"`
	Reputation        int      `json:"reputation"`
	Tags              []string `json:"tags"`
	Categories        []string `json:"categories"`
}

type vtStats struct {
	Malicious  int `json:"malicious"`
	Suspicious int `json:"suspicious"`
	Harmless   int `json:"harmless"`
	Undetected int `json:"undetected"`
}
