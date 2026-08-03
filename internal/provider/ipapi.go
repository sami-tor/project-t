package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

const (
	ipapiProviderID      = "ipapi"
	ipapiProviderVersion = "1.0.0"
	ipapiAPIBase         = "http://ip-api.com/json/"
)

type IPAPIProvider struct {
	caps Capabilities
}

var _ Provider = (*IPAPIProvider)(nil)

func NewIPAPIProvider() *IPAPIProvider {
	return &IPAPIProvider{
		caps: Capabilities{
			ID:             ipapiProviderID,
			Version:        ipapiProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6},
			Operations:     []Operation{OperationGeo, OperationReputation},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (p *IPAPIProvider) Capabilities() Capabilities { return p.caps }

func (p *IPAPIProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.IOCType != IOCTypeIPv4 && req.IOCType != IOCTypeIPv6 {
		return nil, fmt.Errorf("ipapi: unsupported IOC type %q", req.IOCType)
	}

	endpoint := ipapiAPIBase + url.PathEscape(req.IOCValue)
	var raw ipapiResponse
	if err := httpGet(ctx, endpoint, nil, &raw); err != nil {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: ipapiProviderID,
			Evidence:   nil,
		}, nil
	}

	rawBytes, _ := json.Marshal(raw)
	if raw.Status != "success" {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: ipapiProviderID,
			Evidence:   nil,
			Raw:        rawBytes,
		}, nil
	}

	return &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: ipapiProviderID,
		Evidence:   p.extractEvidence(&raw),
		Raw:        rawBytes,
	}, nil
}

func (p *IPAPIProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "ipapi provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *IPAPIProvider) Shutdown(_ context.Context) error { return nil }

func (p *IPAPIProvider) extractEvidence(raw *ipapiResponse) []Evidence {
	now := nowTime()
	var evidence []Evidence

	if raw.Country != "" {
		evidence = append(evidence, Evidence{Field: "country", Value: raw.Country, Source: ipapiProviderID, Confidence: 0.95, ObservedAt: now})
	}
	if raw.CountryCode != "" {
		evidence = append(evidence, Evidence{Field: "country_code", Value: raw.CountryCode, Source: ipapiProviderID, Confidence: 0.95, ObservedAt: now})
	}
	if raw.RegionName != "" {
		evidence = append(evidence, Evidence{Field: "region", Value: raw.RegionName, Source: ipapiProviderID, Confidence: 0.85, ObservedAt: now})
	} else if raw.Region != "" {
		evidence = append(evidence, Evidence{Field: "region", Value: raw.Region, Source: ipapiProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.City != "" {
		evidence = append(evidence, Evidence{Field: "city", Value: raw.City, Source: ipapiProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.Zip != "" {
		evidence = append(evidence, Evidence{Field: "zip", Value: raw.Zip, Source: ipapiProviderID, Confidence: 0.8, ObservedAt: now})
	}
	if raw.Lat != 0 {
		evidence = append(evidence, Evidence{Field: "latitude", Value: raw.Lat, Source: ipapiProviderID, Confidence: 0.9, ObservedAt: now})
	}
	if raw.Lon != 0 {
		evidence = append(evidence, Evidence{Field: "longitude", Value: raw.Lon, Source: ipapiProviderID, Confidence: 0.9, ObservedAt: now})
	}
	if raw.Timezone != "" {
		evidence = append(evidence, Evidence{Field: "timezone", Value: raw.Timezone, Source: ipapiProviderID, Confidence: 0.8, ObservedAt: now})
	}
	if raw.ISP != "" {
		evidence = append(evidence, Evidence{Field: "isp", Value: raw.ISP, Source: ipapiProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.Org != "" {
		evidence = append(evidence, Evidence{Field: "org", Value: raw.Org, Source: ipapiProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.AS != "" {
		evidence = append(evidence, Evidence{Field: "as", Value: raw.AS, Source: ipapiProviderID, Confidence: 0.8, ObservedAt: now})
		parts := strings.SplitN(raw.AS, " ", 2)
		if len(parts) == 2 {
			evidence = append(evidence, Evidence{Field: "as_name", Value: parts[1], Source: ipapiProviderID, Confidence: 0.8, ObservedAt: now})
		}
	}

	hosting := ipapiIsHosting(raw.ISP) || ipapiIsHosting(raw.Org) || ipapiIsHosting(raw.AS)
	evidence = append(evidence, Evidence{Field: "is_hosting", Value: hosting, Source: ipapiProviderID, Confidence: 0.7, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "is_proxy", Value: false, Source: ipapiProviderID, Confidence: 0.5, ObservedAt: now})

	return evidence
}

type ipapiResponse struct {
	Status      string  `json:"status"`
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	Region      string  `json:"region"`
	RegionName  string  `json:"regionName"`
	City        string  `json:"city"`
	Zip         string  `json:"zip"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	Timezone    string  `json:"timezone"`
	ISP         string  `json:"isp"`
	Org         string  `json:"org"`
	AS          string  `json:"as"`
	Query       string  `json:"query"`
}

func ipapiIsHosting(s string) bool {
	lower := strings.ToLower(s)
	keywords := []string{"hosting", "cloud", "aws", "azure", "gcp", "digitalocean", "ovh", "linode", "vultr"}
	for _, k := range keywords {
		if strings.Contains(lower, k) {
			return true
		}
	}
	return false
}
