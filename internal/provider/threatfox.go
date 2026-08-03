package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

const (
	threatFoxProviderID      = "threatfox"
	threatFoxProviderVersion = "1.0.0"
	threatFoxAPIURL          = "https://threatfox-api.abuse.ch/api/v1/"
)

type ThreatFoxProvider struct {
	caps Capabilities
}

var _ Provider = (*ThreatFoxProvider)(nil)

func NewThreatFoxProvider() *ThreatFoxProvider {
	return &ThreatFoxProvider{
		caps: Capabilities{
			ID:             threatFoxProviderID,
			Version:        threatFoxProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeDomain, IOCTypeURL, IOCTypeHashSHA256},
			Operations:     []Operation{OperationReputation, OperationMalware},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (p *ThreatFoxProvider) Capabilities() Capabilities { return p.caps }

type threatFoxResponse struct {
	QueryStatus string         `json:"query_status"`
	Data        []threatFoxIOC `json:"data"`
}

type threatFoxIOC struct {
	ID               string `json:"id"`
	IOCValue         string `json:"ioc_value"`
	IOCType          string `json:"ioc_type"`
	ThreatType       string `json:"threat_type"`
	MalwarePrintable string `json:"malware_printable"`
	ConfidenceLevel  int    `json:"confidence_level"`
	FirstSeenUTC     string `json:"first_seen_utc"`
	LastSeenUTC      string `json:"last_seen_utc"`
	Reporter         string `json:"reporter"`
}

func (p *ThreatFoxProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	supported := false
	for _, t := range p.caps.SupportedTypes {
		if t == req.IOCType {
			supported = true
			break
		}
	}
	if !supported {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: threatFoxProviderID,
		}, nil
	}

	body := fmt.Sprintf(`{"query":"search_ioc","search_term":%q}`, req.IOCValue)
	var resp threatFoxResponse
	if err := httpPostJSON(ctx, threatFoxAPIURL, []byte(body), nil, &resp); err != nil {
		return nil, fmt.Errorf("threatfox: search ioc: %w", err)
	}

	raw, _ := json.Marshal(resp)
	result := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: threatFoxProviderID,
		Raw:        raw,
	}

	if resp.QueryStatus != "OK" || len(resp.Data) == 0 {
		return result, nil
	}

	now := nowTime()
	ioc := resp.Data[0]
	confidence := 0.5
	if ioc.ConfidenceLevel >= 0 && ioc.ConfidenceLevel <= 100 {
		confidence, _ = strconv.ParseFloat(strconv.Itoa(ioc.ConfidenceLevel), 64)
		confidence = confidence / 100.0
	}
	result.Evidence = []Evidence{
		{Field: "is_malicious", Value: true, Source: threatFoxProviderID, Confidence: 0.9, ObservedAt: now, RawRef: threatFoxAPIURL},
		{Field: "ioc_id", Value: ioc.ID, Source: threatFoxProviderID, Confidence: 1.0, ObservedAt: now},
		{Field: "ioc_value", Value: ioc.IOCValue, Source: threatFoxProviderID, Confidence: 1.0, ObservedAt: now},
		{Field: "ioc_type", Value: ioc.IOCType, Source: threatFoxProviderID, Confidence: 1.0, ObservedAt: now},
		{Field: "threat_type", Value: ioc.ThreatType, Source: threatFoxProviderID, Confidence: 0.85, ObservedAt: now},
		{Field: "malware_family", Value: ioc.MalwarePrintable, Source: threatFoxProviderID, Confidence: 0.9, ObservedAt: now},
		{Field: "confidence", Value: confidence, Source: threatFoxProviderID, Confidence: confidence, ObservedAt: now},
		{Field: "first_seen", Value: ioc.FirstSeenUTC, Source: threatFoxProviderID, Confidence: 0.9, ObservedAt: now},
		{Field: "last_seen", Value: ioc.LastSeenUTC, Source: threatFoxProviderID, Confidence: 0.9, ObservedAt: now},
		{Field: "reporter", Value: ioc.Reporter, Source: threatFoxProviderID, Confidence: 0.7, ObservedAt: now},
	}

	return result, nil
}

func (p *ThreatFoxProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "threatfox free api available",
		CheckedAt: nowTime(),
	}, nil
}

func (p *ThreatFoxProvider) Shutdown(_ context.Context) error { return nil }
