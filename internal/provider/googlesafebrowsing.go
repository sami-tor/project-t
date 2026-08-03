package provider

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	gsbProviderID      = "gsb"
	gsbProviderVersion = "1.0.0"
	gsbAPIKeyEnv       = "GOOGLE_SAFE_BROWSING_API_KEY"
	gsbAPIURL          = "https://safebrowsing.googleapis.com/v4/threatMatches:find"
)

type GoogleSafeBrowsingProvider struct {
	caps Capabilities
}

var _ Provider = (*GoogleSafeBrowsingProvider)(nil)

func NewGoogleSafeBrowsingProvider() *GoogleSafeBrowsingProvider {
	return &GoogleSafeBrowsingProvider{
		caps: Capabilities{
			ID:             gsbProviderID,
			Version:        gsbProviderVersion,
			SupportedTypes: []IOCType{IOCTypeURL},
			Operations:     []Operation{OperationReputation},
			RateLimitRPS:   10,
			RateLimitBurst: 20,
		},
	}
}

func (g *GoogleSafeBrowsingProvider) Capabilities() Capabilities { return g.caps }

type gsbThreatEntry struct {
	URL string `json:"url"`
}

type gsbThreatInfo struct {
	ThreatTypes      []string         `json:"threatTypes"`
	PlatformTypes    []string         `json:"platformTypes"`
	ThreatEntryTypes []string         `json:"threatEntryTypes"`
	ThreatEntries    []gsbThreatEntry `json:"threatEntries"`
}

type gsbRequestBody struct {
	ThreatInfo gsbThreatInfo `json:"threatInfo"`
}

type gsbThreatMatch struct {
	ThreatType      string `json:"threatType"`
	PlatformType    string `json:"platformType"`
	ThreatEntryType string `json:"threatEntryType"`
}

type gsbResponse struct {
	Matches []gsbThreatMatch `json:"matches"`
}

func (g *GoogleSafeBrowsingProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	resp := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: gsbProviderID,
	}

	if !hasAPIKey(gsbAPIKeyEnv) {
		return resp, nil
	}

	if req.IOCType != IOCTypeURL {
		return resp, nil
	}

	body := gsbRequestBody{
		ThreatInfo: gsbThreatInfo{
			ThreatTypes:      []string{"MALWARE", "SOCIAL_ENGINEERING", "UNWANTED_SOFTWARE", "POTENTIALLY_HARMFUL_APPLICATION"},
			PlatformTypes:    []string{"ANY_PLATFORM"},
			ThreatEntryTypes: []string{"URL"},
			ThreatEntries:    []gsbThreatEntry{{URL: req.IOCValue}},
		},
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("gsb: marshal request body: %w", err)
	}

	url := gsbAPIURL + "?key=" + getEnvOrEmpty(gsbAPIKeyEnv)

	var result gsbResponse
	if err := httpPostJSON(ctx, url, bodyBytes, nil, &result); err != nil {
		return nil, fmt.Errorf("gsb: query url %q: %w", req.IOCValue, err)
	}

	raw, _ := json.Marshal(result)
	resp.Raw = raw

	if len(result.Matches) == 0 {
		return resp, nil
	}

	now := nowTime()
	threatTypes := make([]string, 0, len(result.Matches))
	for _, m := range result.Matches {
		threatTypes = append(threatTypes, m.ThreatType)
	}

	resp.Evidence = []Evidence{
		{Field: "is_unsafe", Value: true, Source: gsbProviderID, Confidence: 0.97, ObservedAt: now, RawRef: "matches"},
		{Field: "threat_types", Value: threatTypes, Source: gsbProviderID, Confidence: 0.97, ObservedAt: now, RawRef: "matches[].threatType"},
	}

	return resp, nil
}

func (g *GoogleSafeBrowsingProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if !hasAPIKey(gsbAPIKeyEnv) {
		return &HealthStatus{
			Status:    HealthStatusDegraded,
			Message:   "GOOGLE_SAFE_BROWSING_API_KEY not set",
			CheckedAt: nowTime(),
		}, nil
	}

	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "google safe browsing provider is ready",
		CheckedAt: nowTime(),
	}, nil
}

func (g *GoogleSafeBrowsingProvider) Shutdown(_ context.Context) error { return nil }
