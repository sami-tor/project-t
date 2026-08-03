package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

const (
	subdomainCenterProviderID      = "subdomaincenter"
	subdomainCenterProviderVersion = "1.0.0"
	subdomainCenterAPIURL          = "https://api.subdomain.center/"
)

type SubdomainCenterProvider struct {
	caps Capabilities
}

var _ Provider = (*SubdomainCenterProvider)(nil)

func NewSubdomainCenterProvider() *SubdomainCenterProvider {
	return &SubdomainCenterProvider{
		caps: Capabilities{
			ID:             subdomainCenterProviderID,
			Version:        subdomainCenterProviderVersion,
			SupportedTypes: []IOCType{IOCTypeDomain},
			Operations:     []Operation{OperationWhois, OperationReputation},
			RateLimitRPS:   1,
			RateLimitBurst: 2,
		},
	}
}

func (p *SubdomainCenterProvider) Capabilities() Capabilities { return p.caps }

func (p *SubdomainCenterProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	resp := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: subdomainCenterProviderID,
	}

	if req.IOCType != IOCTypeDomain {
		return resp, nil
	}

	apiURL := subdomainCenterAPIURL + "?domain=" + url.QueryEscape(req.IOCValue)

	var subdomains []string
	if err := httpGet(ctx, apiURL, nil, &subdomains); err != nil {
		return nil, fmt.Errorf("subdomaincenter: query %q: %w", req.IOCValue, err)
	}

	raw, _ := json.Marshal(subdomains)
	resp.Raw = raw

	if len(subdomains) == 0 {
		return resp, nil
	}

	total := len(subdomains)
	if total > 100 {
		subdomains = subdomains[:100]
	}

	now := nowTime()
	resp.Evidence = []Evidence{
		{Field: "subdomain_count", Value: total, Source: subdomainCenterProviderID, Confidence: 0.8, ObservedAt: now},
		{Field: "subdomains", Value: subdomains, Source: subdomainCenterProviderID, Confidence: 0.8, ObservedAt: now},
		{Field: "is_subdomain_discovery", Value: true, Source: subdomainCenterProviderID, Confidence: 0.9, ObservedAt: now},
	}

	return resp, nil
}

func (p *SubdomainCenterProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "subdomaincenter provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *SubdomainCenterProvider) Shutdown(_ context.Context) error { return nil }
