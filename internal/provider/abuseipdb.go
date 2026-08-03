package provider

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	abuseIPDBProviderID      = "abuseipdb"
	abuseIPDBProviderVersion = "1.0.0"
	abuseIPDBAPIURL          = "https://api.abuseipdb.com/api/v2/check"
	abuseIPDBAPIKeyEnv       = "ABUSEIPDB_API_KEY"
)

type AbuseIPDBProvider struct {
	caps Capabilities
}

var _ Provider = (*AbuseIPDBProvider)(nil)

func NewAbuseIPDBProvider() *AbuseIPDBProvider {
	return &AbuseIPDBProvider{
		caps: Capabilities{
			ID:             abuseIPDBProviderID,
			Version:        abuseIPDBProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6},
			Operations:     []Operation{OperationReputation, OperationGeo},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (p *AbuseIPDBProvider) Capabilities() Capabilities { return p.caps }

type abuseIPDBResponse struct {
	Data abuseIPDBData `json:"data"`
}

type abuseIPDBData struct {
	AbuseConfidenceScore int    `json:"abuseConfidenceScore"`
	CountryCode          string `json:"countryCode"`
	UsageType            string `json:"usageType"`
	ISP                  string `json:"isp"`
	Domain               string `json:"domain"`
	TotalReports         int    `json:"totalReports"`
	NumDistinctUsers     int    `json:"numDistinctUsers"`
	IsTor                bool   `json:"isTor"`
}

func (p *AbuseIPDBProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if req.IOCType != IOCTypeIPv4 && req.IOCType != IOCTypeIPv6 {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: abuseIPDBProviderID,
		}, nil
	}

	result := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: abuseIPDBProviderID,
	}

	if !hasAPIKey(abuseIPDBAPIKeyEnv) {
		return result, nil
	}

	apiKey := getEnvOrEmpty(abuseIPDBAPIKeyEnv)
	url := fmt.Sprintf("%s?ipAddress=%s&maxAgeInDays=90", abuseIPDBAPIURL, req.IOCValue)
	headers := map[string]string{
		"Key": apiKey,
	}

	var resp abuseIPDBResponse
	if err := httpGet(ctx, url, headers, &resp); err != nil {
		return nil, fmt.Errorf("abuseipdb: check ip: %w", err)
	}

	raw, _ := json.Marshal(resp)
	result.Raw = raw

	now := nowTime()
	confidence := float64(resp.Data.AbuseConfidenceScore) / 100.0
	isMalicious := resp.Data.AbuseConfidenceScore >= 50

	result.Evidence = []Evidence{
		{Field: "abuse_confidence_score", Value: resp.Data.AbuseConfidenceScore, Source: abuseIPDBProviderID, Confidence: confidence, ObservedAt: now, RawRef: abuseIPDBAPIURL},
		{Field: "is_malicious", Value: isMalicious, Source: abuseIPDBProviderID, Confidence: confidence, ObservedAt: now},
		{Field: "country_code", Value: resp.Data.CountryCode, Source: abuseIPDBProviderID, Confidence: 0.95, ObservedAt: now},
		{Field: "usage_type", Value: resp.Data.UsageType, Source: abuseIPDBProviderID, Confidence: 0.9, ObservedAt: now},
		{Field: "isp", Value: resp.Data.ISP, Source: abuseIPDBProviderID, Confidence: 0.9, ObservedAt: now},
		{Field: "domain", Value: resp.Data.Domain, Source: abuseIPDBProviderID, Confidence: 0.85, ObservedAt: now},
		{Field: "total_reports", Value: resp.Data.TotalReports, Source: abuseIPDBProviderID, Confidence: 1.0, ObservedAt: now},
		{Field: "num_distinct_users", Value: resp.Data.NumDistinctUsers, Source: abuseIPDBProviderID, Confidence: 1.0, ObservedAt: now},
		{Field: "is_tor", Value: resp.Data.IsTor, Source: abuseIPDBProviderID, Confidence: 1.0, ObservedAt: now},
	}

	return result, nil
}

func (p *AbuseIPDBProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !hasAPIKey(abuseIPDBAPIKeyEnv) {
		return &HealthStatus{
			Status:    HealthStatusDegraded,
			Message:   "no API key set: ABUSEIPDB_API_KEY",
			CheckedAt: nowTime(),
		}, nil
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "abuseipdb api key configured",
		CheckedAt: nowTime(),
	}, nil
}

func (p *AbuseIPDBProvider) Shutdown(_ context.Context) error { return nil }
