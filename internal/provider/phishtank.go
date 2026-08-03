package provider

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	phishtankProviderID      = "phishtank"
	phishtankProviderVersion = "1.0.0"
	phishtankAPIKeyEnv       = "PHISHTANK_API_KEY"
	phishtankAPIURL          = "https://checkurl.phishtank.com/checkurl/"
)

type PhishTankProvider struct {
	caps Capabilities
}

var _ Provider = (*PhishTankProvider)(nil)

func NewPhishTankProvider() *PhishTankProvider {
	return &PhishTankProvider{
		caps: Capabilities{
			ID:             phishtankProviderID,
			Version:        phishtankProviderVersion,
			SupportedTypes: []IOCType{IOCTypeURL},
			Operations:     []Operation{OperationReputation, OperationMalware},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (p *PhishTankProvider) Capabilities() Capabilities { return p.caps }

type phishTankResponse struct {
	Results struct {
		InDatabase      bool   `json:"in_database"`
		PhishID         string `json:"phish_id"`
		PhishDetailPage string `json:"phish_detail_page"`
		Verified        bool   `json:"verified"`
		Valid           bool   `json:"valid"`
	} `json:"results"`
}

func (p *PhishTankProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	resp := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: phishtankProviderID,
	}

	if !hasAPIKey(phishtankAPIKeyEnv) {
		return resp, nil
	}

	if req.IOCType != IOCTypeURL {
		return resp, nil
	}

	formFields := map[string]string{
		"url":     req.IOCValue,
		"format":  "json",
		"app_key": getEnvOrEmpty(phishtankAPIKeyEnv),
	}

	var result phishTankResponse
	if err := httpPostForm(ctx, phishtankAPIURL, formFields, &result); err != nil {
		return nil, fmt.Errorf("phishtank: query url %q: %w", req.IOCValue, err)
	}

	raw, _ := json.Marshal(result)
	resp.Raw = raw

	if !result.Results.InDatabase {
		return resp, nil
	}

	now := nowTime()
	resp.Evidence = []Evidence{
		{Field: "is_phishing", Value: true, Source: phishtankProviderID, Confidence: 0.95, ObservedAt: now, RawRef: "results.in_database"},
		{Field: "phish_id", Value: result.Results.PhishID, Source: phishtankProviderID, Confidence: 0.95, ObservedAt: now, RawRef: "results.phish_id"},
		{Field: "verified", Value: result.Results.Verified, Source: phishtankProviderID, Confidence: 0.9, ObservedAt: now, RawRef: "results.verified"},
		{Field: "valid", Value: result.Results.Valid, Source: phishtankProviderID, Confidence: 0.9, ObservedAt: now, RawRef: "results.valid"},
		{Field: "phish_detail_page", Value: result.Results.PhishDetailPage, Source: phishtankProviderID, Confidence: 0.95, ObservedAt: now, RawRef: "results.phish_detail_page"},
	}

	return resp, nil
}

func (p *PhishTankProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if !hasAPIKey(phishtankAPIKeyEnv) {
		return &HealthStatus{
			Status:    HealthStatusDegraded,
			Message:   "PHISHTANK_API_KEY not set",
			CheckedAt: nowTime(),
		}, nil
	}

	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "phishtank provider is ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *PhishTankProvider) Shutdown(_ context.Context) error { return nil }
