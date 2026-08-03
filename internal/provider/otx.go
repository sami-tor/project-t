package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

const (
	otxProviderID      = "otx"
	otxProviderVersion = "1.0.0"
	otxAPIBase         = "https://otx.alienvault.com/api/v1/indicators/"
	otxAPIKeyEnv       = "OTX_API_KEY"
)

type OTXProvider struct {
	caps Capabilities
}

var _ Provider = (*OTXProvider)(nil)

func NewOTXProvider() *OTXProvider {
	return &OTXProvider{
		caps: Capabilities{
			ID:             otxProviderID,
			Version:        otxProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6, IOCTypeDomain, IOCTypeURL, IOCTypeHashMD5, IOCTypeHashSHA1, IOCTypeHashSHA256},
			Operations:     []Operation{OperationReputation, OperationWhois, OperationGeo, OperationMalware},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (p *OTXProvider) Capabilities() Capabilities { return p.caps }

func (p *OTXProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !hasAPIKey(otxAPIKeyEnv) {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: otxProviderID,
			Evidence:   nil,
		}, nil
	}

	endpoint, err := p.buildEndpoint(req.IOCType, req.IOCValue)
	if err != nil {
		return nil, err
	}

	headers := map[string]string{"X-OTX-API-KEY": getEnvOrEmpty(otxAPIKeyEnv)}

	var raw otxResponse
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
		ProviderID: otxProviderID,
		Evidence:   p.extractEvidence(&raw, req.IOCType),
		Raw:        rawBytes,
	}, nil
}

func (p *OTXProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !hasAPIKey(otxAPIKeyEnv) {
		return &HealthStatus{
			Status:    HealthStatusDegraded,
			Message:   "OTX_API_KEY not set",
			CheckedAt: nowTime(),
		}, nil
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "otx provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *OTXProvider) Shutdown(_ context.Context) error { return nil }

func (p *OTXProvider) buildEndpoint(iocType IOCType, iocValue string) (string, error) {
	base := otxAPIBase
	switch iocType {
	case IOCTypeIPv4, IOCTypeIPv6:
		return base + "ip/" + iocValue + "/general", nil
	case IOCTypeDomain:
		return base + "domain/" + iocValue + "/general", nil
	case IOCTypeURL:
		return base + "url/" + url.PathEscape(iocValue) + "/general", nil
	case IOCTypeHashMD5, IOCTypeHashSHA1, IOCTypeHashSHA256:
		return base + "file/" + iocValue + "/general", nil
	default:
		return "", fmt.Errorf("otx: unsupported IOC type %q", iocType)
	}
}

func (p *OTXProvider) extractEvidence(raw *otxResponse, iocType IOCType) []Evidence {
	now := nowTime()
	var evidence []Evidence

	pulseCount := 0
	if raw.PulseInfo != nil {
		pulseCount = raw.PulseInfo.Count
	}
	evidence = append(evidence, Evidence{
		Field:      "pulse_count",
		Value:      pulseCount,
		Source:     otxProviderID,
		Confidence: 0.95,
		ObservedAt: now,
	})

	isMalicious := pulseCount > 0
	evidence = append(evidence, Evidence{
		Field:      "is_malicious",
		Value:      isMalicious,
		Source:     otxProviderID,
		Confidence: 0.9,
		ObservedAt: now,
	})

	if raw.PulseInfo != nil && len(raw.PulseInfo.Pulses) > 0 {
		tagCounts := map[string]int{}
		adversaries := map[string]bool{}
		var attackIDs []string
		for _, pulse := range raw.PulseInfo.Pulses {
			for _, tag := range pulse.Tags {
				tagCounts[tag]++
			}
			if pulse.Adversary != "" {
				adversaries[pulse.Adversary] = true
			}
			for _, aid := range pulse.AttackIDs {
				attackIDs = append(attackIDs, aid)
			}
		}

		topTags := topKeys(tagCounts, 5)
		if len(topTags) > 0 {
			evidence = append(evidence, Evidence{
				Field:      "top_tags",
				Value:      topTags,
				Source:     otxProviderID,
				Confidence: 0.85,
				ObservedAt: now,
			})
		}

		var adversaryList []string
		for adv := range adversaries {
			adversaryList = append(adversaryList, adv)
		}
		if len(adversaryList) > 0 {
			evidence = append(evidence, Evidence{
				Field:      "adversaries",
				Value:      adversaryList,
				Source:     otxProviderID,
				Confidence: 0.8,
				ObservedAt: now,
			})
		}

		if len(attackIDs) > 0 {
			evidence = append(evidence, Evidence{
				Field:      "mitre_attack_ids",
				Value:      attackIDs,
				Source:     otxProviderID,
				Confidence: 0.82,
				ObservedAt: now,
			})
		}
	}

	if (iocType == IOCTypeIPv4 || iocType == IOCTypeIPv6) && raw.Geo != nil {
		if raw.Geo.CountryCode != "" {
			evidence = append(evidence, Evidence{
				Field:      "country",
				Value:      raw.Geo.CountryCode,
				Source:     otxProviderID,
				Confidence: 0.9,
				ObservedAt: now,
			})
		}
		if raw.Geo.City != "" {
			evidence = append(evidence, Evidence{
				Field:      "city",
				Value:      raw.Geo.City,
				Source:     otxProviderID,
				Confidence: 0.85,
				ObservedAt: now,
			})
		}
	}

	if iocType == IOCTypeDomain && raw.Whois != "" {
		evidence = append(evidence, Evidence{
			Field:      "whois",
			Value:      raw.Whois,
			Source:     otxProviderID,
			Confidence: 0.9,
			ObservedAt: now,
		})
	}

	return evidence
}

func topKeys(m map[string]int, n int) []string {
	type kv struct {
		key string
		cnt int
	}
	var entries []kv
	for k, v := range m {
		entries = append(entries, kv{k, v})
	}
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[j].cnt > entries[i].cnt {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}
	limit := n
	if limit > len(entries) {
		limit = len(entries)
	}
	result := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		result = append(result, entries[i].key)
	}
	return result
}

type otxResponse struct {
	PulseInfo *otxPulseInfo `json:"pulse_info"`
	Geo       *otxGeo       `json:"geo"`
	Whois     string        `json:"whois"`
}

type otxPulseInfo struct {
	Count  int        `json:"count"`
	Pulses []otxPulse `json:"pulses"`
}

type otxPulse struct {
	Name      string   `json:"name"`
	Tags      []string `json:"tags"`
	Adversary string   `json:"adversary"`
	AttackIDs []string `json:"attack_ids"`
}

type otxGeo struct {
	CountryCode string `json:"country_code"`
	City        string `json:"city"`
}
