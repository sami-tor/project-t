package provider

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	ipinfoProviderID      = "ipinfo"
	ipinfoProviderVersion = "1.0.0"
	ipinfoAPIBase         = "https://ipinfo.io/"
	ipinfoTokenEnv        = "IPINFO_TOKEN"
)

type IPinfoProvider struct {
	caps Capabilities
}

var _ Provider = (*IPinfoProvider)(nil)

func NewIPinfoProvider() *IPinfoProvider {
	return &IPinfoProvider{
		caps: Capabilities{
			ID:             ipinfoProviderID,
			Version:        ipinfoProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6},
			Operations:     []Operation{OperationGeo},
			RateLimitRPS:   10,
			RateLimitBurst: 20,
		},
	}
}

func (p *IPinfoProvider) Capabilities() Capabilities { return p.caps }

func (p *IPinfoProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !hasAPIKey(ipinfoTokenEnv) {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: ipinfoProviderID,
			Evidence:   nil,
		}, nil
	}

	if req.IOCType != IOCTypeIPv4 && req.IOCType != IOCTypeIPv6 {
		return nil, fmt.Errorf("ipinfo: unsupported IOC type %q", req.IOCType)
	}

	endpoint := fmt.Sprintf("%s%s/json?token=%s", ipinfoAPIBase, req.IOCValue, getEnvOrEmpty(ipinfoTokenEnv))

	var raw ipinfoResponse
	if err := httpGet(ctx, endpoint, nil, &raw); err != nil {
		return nil, err
	}

	rawBytes, err := json.Marshal(raw)
	if err != nil {
		rawBytes = nil
	}

	return &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: ipinfoProviderID,
		Evidence:   p.extractEvidence(&raw),
		Raw:        rawBytes,
	}, nil
}

func (p *IPinfoProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !hasAPIKey(ipinfoTokenEnv) {
		return &HealthStatus{
			Status:    HealthStatusDegraded,
			Message:   "IPINFO_TOKEN not set",
			CheckedAt: nowTime(),
		}, nil
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "ipinfo provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *IPinfoProvider) Shutdown(_ context.Context) error { return nil }

func (p *IPinfoProvider) extractEvidence(raw *ipinfoResponse) []Evidence {
	now := nowTime()
	var evidence []Evidence

	if raw.Country != "" {
		evidence = append(evidence, Evidence{
			Field:      "country",
			Value:      raw.Country,
			Source:     ipinfoProviderID,
			Confidence: 0.95,
			ObservedAt: now,
		})
	}
	if raw.City != "" {
		evidence = append(evidence, Evidence{
			Field:      "city",
			Value:      raw.City,
			Source:     ipinfoProviderID,
			Confidence: 0.9,
			ObservedAt: now,
		})
	}
	if raw.Org != "" {
		evidence = append(evidence, Evidence{
			Field:      "org",
			Value:      raw.Org,
			Source:     ipinfoProviderID,
			Confidence: 0.9,
			ObservedAt: now,
		})
	}
	if raw.Hostname != "" {
		evidence = append(evidence, Evidence{
			Field:      "hostname",
			Value:      raw.Hostname,
			Source:     ipinfoProviderID,
			Confidence: 0.85,
			ObservedAt: now,
		})
	}
	if raw.Loc != "" {
		evidence = append(evidence, Evidence{
			Field:      "location",
			Value:      raw.Loc,
			Source:     ipinfoProviderID,
			Confidence: 0.9,
			ObservedAt: now,
		})
	}
	if raw.Region != "" {
		evidence = append(evidence, Evidence{
			Field:      "region",
			Value:      raw.Region,
			Source:     ipinfoProviderID,
			Confidence: 0.85,
			ObservedAt: now,
		})
	}
	if raw.Postal != "" {
		evidence = append(evidence, Evidence{
			Field:      "postal",
			Value:      raw.Postal,
			Source:     ipinfoProviderID,
			Confidence: 0.8,
			ObservedAt: now,
		})
	}

	return evidence
}

type ipinfoResponse struct {
	IP       string `json:"ip"`
	City     string `json:"city"`
	Region   string `json:"region"`
	Country  string `json:"country"`
	Org      string `json:"org"`
	Hostname string `json:"hostname"`
	Loc      string `json:"loc"`
	Postal   string `json:"postal"`
}
