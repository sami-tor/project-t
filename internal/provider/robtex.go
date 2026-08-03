package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

const (
	robtexProviderID      = "robtex"
	robtexProviderVersion = "1.0.0"
	robtexAPIBase         = "https://freeapi.robtex.com/ipquery/"
)

type RobtexProvider struct {
	caps Capabilities
}

var _ Provider = (*RobtexProvider)(nil)

func NewRobtexProvider() *RobtexProvider {
	return &RobtexProvider{
		caps: Capabilities{
			ID:             robtexProviderID,
			Version:        robtexProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6},
			Operations:     []Operation{OperationWhois, OperationReputation, OperationGeo},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (p *RobtexProvider) Capabilities() Capabilities { return p.caps }

func (p *RobtexProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.IOCType != IOCTypeIPv4 && req.IOCType != IOCTypeIPv6 {
		return nil, fmt.Errorf("robtex: unsupported IOC type %q", req.IOCType)
	}

	endpoint := robtexAPIBase + url.PathEscape(req.IOCValue)
	var raw robtexResponse
	if err := httpGet(ctx, endpoint, nil, &raw); err != nil {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: robtexProviderID,
			Evidence:   nil,
		}, nil
	}

	rawBytes, _ := json.Marshal(raw)
	return &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: robtexProviderID,
		Evidence:   p.extractEvidence(&raw),
		Raw:        rawBytes,
	}, nil
}

func (p *RobtexProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "robtex provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *RobtexProvider) Shutdown(_ context.Context) error { return nil }

func (p *RobtexProvider) extractEvidence(raw *robtexResponse) []Evidence {
	now := nowTime()
	var evidence []Evidence

	if raw.Country != "" {
		evidence = append(evidence, Evidence{Field: "country", Value: raw.Country, Source: robtexProviderID, Confidence: 0.95, ObservedAt: now})
	}
	if raw.AS != 0 {
		evidence = append(evidence, Evidence{Field: "asn", Value: raw.AS, Source: robtexProviderID, Confidence: 0.9, ObservedAt: now})
	}
	if raw.ASName != "" {
		evidence = append(evidence, Evidence{Field: "as_name", Value: raw.ASName, Source: robtexProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.ASDesc != "" {
		evidence = append(evidence, Evidence{Field: "asdesc", Value: raw.ASDesc, Source: robtexProviderID, Confidence: 0.8, ObservedAt: now})
	}
	if raw.BGPRoute != "" {
		evidence = append(evidence, Evidence{Field: "bgproute", Value: raw.BGPRoute, Source: robtexProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.RouteDesc != "" {
		evidence = append(evidence, Evidence{Field: "routedesc", Value: raw.RouteDesc, Source: robtexProviderID, Confidence: 0.8, ObservedAt: now})
	}
	if raw.WhoisDesc != "" {
		evidence = append(evidence, Evidence{Field: "whoisdesc", Value: raw.WhoisDesc, Source: robtexProviderID, Confidence: 0.8, ObservedAt: now})
	}

	count := len(raw.Pas)
	evidence = append(evidence, Evidence{Field: "has_passive_dns", Value: count > 0, Source: robtexProviderID, Confidence: 0.7, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "passive_dns_count", Value: count, Source: robtexProviderID, Confidence: 0.7, ObservedAt: now})

	if count > 0 {
		hostnames := make([]string, 0, count)
		for i, rec := range raw.Pas {
			if i >= 100 {
				break
			}
			hostnames = append(hostnames, rec.O)
		}
		evidence = append(evidence, Evidence{Field: "passive_dns", Value: hostnames, Source: robtexProviderID, Confidence: 0.7, ObservedAt: now})
		evidence = append(evidence, Evidence{Field: "reverse_dns", Value: raw.Pas[0].O, Source: robtexProviderID, Confidence: 0.75, ObservedAt: now})
		evidence = append(evidence, Evidence{Field: "reverse_dns_first_seen", Value: time.Unix(raw.Pas[0].T, 0).UTC().Format(time.RFC3339), Source: robtexProviderID, Confidence: 0.75, ObservedAt: now})
	}

	return evidence
}

type robtexResponse struct {
	Status    string         `json:"status"`
	City      string         `json:"city"`
	Country   string         `json:"country"`
	AS        int            `json:"as"`
	BGPRoute  string         `json:"bgproute"`
	ASName    string         `json:"asname"`
	ASDesc    string         `json:"asdesc"`
	WhoisDesc string         `json:"whoisdesc"`
	RouteDesc string         `json:"routedesc"`
	Pas       []robtexPasRec `json:"pas"`
}

type robtexPasRec struct {
	O string `json:"o"`
	T int64  `json:"t"`
}
