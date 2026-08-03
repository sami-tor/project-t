package provider

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	urlhausProviderID      = "urlhaus"
	urlhausProviderVersion = "1.0.0"
	urlhausAPIURL          = "https://urlhaus.abuse.ch/api/v1/"
)

type URLhausProvider struct {
	caps Capabilities
}

var _ Provider = (*URLhausProvider)(nil)

func NewURLhausProvider() *URLhausProvider {
	return &URLhausProvider{
		caps: Capabilities{
			ID:             urlhausProviderID,
			Version:        urlhausProviderVersion,
			SupportedTypes: []IOCType{IOCTypeURL},
			Operations:     []Operation{OperationReputation, OperationMalware},
			RateLimitRPS:   10,
			RateLimitBurst: 20,
		},
	}
}

func (p *URLhausProvider) Capabilities() Capabilities { return p.caps }

type urlhausResponse struct {
	QueryStatus string   `json:"query_status"`
	URL         string   `json:"url"`
	Threat      string   `json:"threat"`
	Tags        []string `json:"tags"`
	URLStatus   string   `json:"url_status"`
	FirstSeen   string   `json:"firstseen"`
	URLhausLink string   `json:"urlhaus_link"`
}

func (p *URLhausProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if req.IOCType != IOCTypeURL {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: urlhausProviderID,
		}, nil
	}

	var resp urlhausResponse
	formFields := map[string]string{
		"query": "getinfo",
		"url":   req.IOCValue,
	}
	if err := httpPostForm(ctx, urlhausAPIURL, formFields, &resp); err != nil {
		return nil, fmt.Errorf("urlhaus: query url: %w", err)
	}

	raw, _ := json.Marshal(resp)
	result := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: urlhausProviderID,
		Raw:        raw,
	}

	if resp.QueryStatus != "OK" {
		return result, nil
	}

	now := nowTime()
	result.Evidence = []Evidence{
		{Field: "is_malicious", Value: true, Source: urlhausProviderID, Confidence: 0.95, ObservedAt: now, RawRef: urlhausAPIURL},
		{Field: "threat", Value: resp.Threat, Source: urlhausProviderID, Confidence: 0.9, ObservedAt: now},
		{Field: "url_status", Value: resp.URLStatus, Source: urlhausProviderID, Confidence: 0.85, ObservedAt: now},
		{Field: "tags", Value: resp.Tags, Source: urlhausProviderID, Confidence: 0.8, ObservedAt: now},
		{Field: "first_seen", Value: resp.FirstSeen, Source: urlhausProviderID, Confidence: 0.9, ObservedAt: now},
		{Field: "urlhaus_link", Value: resp.URLhausLink, Source: urlhausProviderID, Confidence: 1.0, ObservedAt: now},
	}

	return result, nil
}

func (p *URLhausProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "urlhaus free api available",
		CheckedAt: nowTime(),
	}, nil
}

func (p *URLhausProvider) Shutdown(_ context.Context) error { return nil }
