package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const (
	worldipProviderID      = "worldip"
	worldipProviderVersion = "1.0.0"
	worldipAPIBase         = "https://worldip.io/"
)

type WorldIPProvider struct {
	caps Capabilities
}

var _ Provider = (*WorldIPProvider)(nil)

func NewWorldIPProvider() *WorldIPProvider {
	return &WorldIPProvider{
		caps: Capabilities{
			ID:             worldipProviderID,
			Version:        worldipProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6},
			Operations:     []Operation{OperationGeo, OperationReputation},
			RateLimitRPS:   2,
			RateLimitBurst: 5,
		},
	}
}

func (p *WorldIPProvider) Capabilities() Capabilities { return p.caps }

func (p *WorldIPProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.IOCType != IOCTypeIPv4 && req.IOCType != IOCTypeIPv6 {
		return nil, fmt.Errorf("worldip: unsupported IOC type %q", req.IOCType)
	}

	endpoint := worldipAPIBase + url.PathEscape(req.IOCValue)
	hreq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	hreq.Header.Set("User-Agent", UserAgent)
	hreq.Header.Set("Accept", "application/json")

	resp, err := HTTPClient.Do(hreq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 || resp.StatusCode >= 400 {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: worldipProviderID,
			Evidence:   nil,
		}, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	var raw worldipResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	return &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: worldipProviderID,
		Evidence:   p.extractEvidence(&raw),
		Raw:        body,
	}, nil
}

func (p *WorldIPProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "worldip provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *WorldIPProvider) Shutdown(_ context.Context) error { return nil }

func (p *WorldIPProvider) extractEvidence(raw *worldipResponse) []Evidence {
	now := nowTime()
	var evidence []Evidence

	evidence = append(evidence, Evidence{Field: "ip", Value: raw.IP, Source: worldipProviderID, Confidence: 1.0, ObservedAt: now})

	if raw.Ptr != nil && *raw.Ptr != "" {
		evidence = append(evidence, Evidence{Field: "ptr", Value: *raw.Ptr, Source: worldipProviderID, Confidence: 0.9, ObservedAt: now})
	}
	if raw.ForwardDNS != nil {
		if raw.ForwardDNS.Hostname != "" {
			evidence = append(evidence, Evidence{Field: "forward_hostname", Value: raw.ForwardDNS.Hostname, Source: worldipProviderID, Confidence: 0.85, ObservedAt: now})
		}
		evidence = append(evidence, Evidence{Field: "forward_confirmed", Value: raw.ForwardDNS.Confirmed, Source: worldipProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.ASN != nil {
		if raw.ASN.Number != 0 {
			evidence = append(evidence, Evidence{Field: "asn_number", Value: raw.ASN.Number, Source: worldipProviderID, Confidence: 0.9, ObservedAt: now})
		}
		if raw.ASN.Name != "" {
			evidence = append(evidence, Evidence{Field: "asn_name", Value: raw.ASN.Name, Source: worldipProviderID, Confidence: 0.85, ObservedAt: now})
		}
	}
	if raw.Org != nil && raw.Org.Name != "" {
		evidence = append(evidence, Evidence{Field: "org_name", Value: raw.Org.Name, Source: worldipProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.Country != nil {
		if raw.Country.Code != "" {
			evidence = append(evidence, Evidence{Field: "country_code", Value: raw.Country.Code, Source: worldipProviderID, Confidence: 0.95, ObservedAt: now})
		}
		if raw.Country.Name != "" {
			evidence = append(evidence, Evidence{Field: "country_name", Value: raw.Country.Name, Source: worldipProviderID, Confidence: 0.95, ObservedAt: now})
		}
	}
	if raw.Region != nil && *raw.Region != "" {
		evidence = append(evidence, Evidence{Field: "region", Value: *raw.Region, Source: worldipProviderID, Confidence: 0.8, ObservedAt: now})
	}
	if raw.City != nil && *raw.City != "" {
		evidence = append(evidence, Evidence{Field: "city", Value: *raw.City, Source: worldipProviderID, Confidence: 0.8, ObservedAt: now})
	}
	if raw.Cidr != "" {
		evidence = append(evidence, Evidence{Field: "cidr", Value: raw.Cidr, Source: worldipProviderID, Confidence: 0.9, ObservedAt: now})
	}
	if raw.Meta != nil && raw.Meta.Rate != nil {
		evidence = append(evidence, Evidence{Field: "rate_remaining", Value: raw.Meta.Rate.Remaining, Source: worldipProviderID, Confidence: 1.0, ObservedAt: now})
	}

	return evidence
}

type worldipForwardDNS struct {
	Hostname  string `json:"hostname"`
	Confirmed bool   `json:"confirmed"`
}

type worldipASN struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
}

type worldipOrg struct {
	Name string `json:"name"`
}

type worldipCountry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type worldipRate struct {
	Limit     int `json:"limit"`
	Remaining int `json:"remaining"`
}

type worldipMeta struct {
	Rate *worldipRate `json:"rate"`
}

type worldipResponse struct {
	IP         string             `json:"ip"`
	Ptr        *string            `json:"ptr"`
	ForwardDNS *worldipForwardDNS `json:"forward_dns"`
	ASN        *worldipASN        `json:"asn"`
	Org        *worldipOrg        `json:"org"`
	Country    *worldipCountry    `json:"country"`
	Region     *string            `json:"region"`
	City       *string            `json:"city"`
	Cidr       string             `json:"cidr"`
	Meta       *worldipMeta       `json:"_meta"`
}
