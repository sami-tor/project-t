package provider

import (
	"context"
	"fmt"
	"net/url"
)

const (
	ipaddresstoProviderID      = "ipaddressto"
	ipaddresstoProviderVersion = "1.0.0"
	ipaddresstoAPIBase         = "https://ipaddress.to/api/lookup/"
)

type IPAddressToProvider struct {
	caps Capabilities
}

var _ Provider = (*IPAddressToProvider)(nil)

func NewIPAddressToProvider() *IPAddressToProvider {
	return &IPAddressToProvider{
		caps: Capabilities{
			ID:             ipaddresstoProviderID,
			Version:        ipaddresstoProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeIPv6},
			Operations:     []Operation{OperationGeo, OperationReputation},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (p *IPAddressToProvider) Capabilities() Capabilities { return p.caps }

func (p *IPAddressToProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.IOCType != IOCTypeIPv4 && req.IOCType != IOCTypeIPv6 {
		return nil, fmt.Errorf("ipaddressto: unsupported IOC type %q", req.IOCType)
	}

	endpoint := ipaddresstoAPIBase + url.PathEscape(req.IOCValue)
	var raw ipaddresstoResponse
	if err := httpGet(ctx, endpoint, nil, &raw); err != nil {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: ipaddresstoProviderID,
			Evidence:   nil,
		}, nil
	}

	if !raw.Success {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: ipaddresstoProviderID,
			Evidence:   nil,
		}, nil
	}

	return &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: ipaddresstoProviderID,
		Evidence:   p.extractEvidence(&raw),
	}, nil
}

func (p *IPAddressToProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "ipaddressto provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *IPAddressToProvider) Shutdown(_ context.Context) error { return nil }

func (p *IPAddressToProvider) extractEvidence(raw *ipaddresstoResponse) []Evidence {
	now := nowTime()
	var evidence []Evidence

	if raw.Location != nil {
		if raw.Location.Country != "" {
			evidence = append(evidence, Evidence{Field: "country", Value: raw.Location.Country, Source: ipaddresstoProviderID, Confidence: 0.95, ObservedAt: now})
		}
		if raw.Location.CountryCode != "" {
			evidence = append(evidence, Evidence{Field: "country_code", Value: raw.Location.CountryCode, Source: ipaddresstoProviderID, Confidence: 0.95, ObservedAt: now})
		}
		if raw.Location.State != "" {
			evidence = append(evidence, Evidence{Field: "state", Value: raw.Location.State, Source: ipaddresstoProviderID, Confidence: 0.85, ObservedAt: now})
		}
		if raw.Location.City != "" {
			evidence = append(evidence, Evidence{Field: "city", Value: raw.Location.City, Source: ipaddresstoProviderID, Confidence: 0.85, ObservedAt: now})
		}
		if raw.Location.Latitude != 0 {
			evidence = append(evidence, Evidence{Field: "latitude", Value: raw.Location.Latitude, Source: ipaddresstoProviderID, Confidence: 0.9, ObservedAt: now})
		}
		if raw.Location.Longitude != 0 {
			evidence = append(evidence, Evidence{Field: "longitude", Value: raw.Location.Longitude, Source: ipaddresstoProviderID, Confidence: 0.9, ObservedAt: now})
		}
	}
	if raw.RDNS != "" {
		evidence = append(evidence, Evidence{Field: "rdns", Value: raw.RDNS, Source: ipaddresstoProviderID, Confidence: 0.85, ObservedAt: now})
	}
	if raw.ASN != nil {
		if raw.ASN.ASN != 0 {
			evidence = append(evidence, Evidence{Field: "asn", Value: raw.ASN.ASN, Source: ipaddresstoProviderID, Confidence: 0.9, ObservedAt: now})
		}
		if raw.ASN.Descr != "" {
			evidence = append(evidence, Evidence{Field: "as_name", Value: raw.ASN.Descr, Source: ipaddresstoProviderID, Confidence: 0.85, ObservedAt: now})
		}
		if raw.ASN.Org != "" {
			evidence = append(evidence, Evidence{Field: "org", Value: raw.ASN.Org, Source: ipaddresstoProviderID, Confidence: 0.85, ObservedAt: now})
		}
	}
	if raw.Company != nil && raw.Company.Name != "" {
		evidence = append(evidence, Evidence{Field: "company", Value: raw.Company.Name, Source: ipaddresstoProviderID, Confidence: 0.8, ObservedAt: now})
	}

	evidence = append(evidence, Evidence{Field: "is_vpn", Value: raw.IsVPN, Source: ipaddresstoProviderID, Confidence: 0.7, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "is_proxy", Value: raw.IsProxy, Source: ipaddresstoProviderID, Confidence: 0.7, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "is_tor", Value: raw.IsTor, Source: ipaddresstoProviderID, Confidence: 0.7, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "is_hosting", Value: raw.IsHosting, Source: ipaddresstoProviderID, Confidence: 0.7, ObservedAt: now})

	if raw.IsVPN || raw.IsProxy || raw.IsTor || raw.IsHosting {
		evidence = append(evidence, Evidence{Field: "is_malicious", Value: true, Source: ipaddresstoProviderID, Confidence: 0.6, ObservedAt: now})
	}

	return evidence
}

type ipaddresstoLocation struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	State       string  `json:"state"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	IsEUMember  bool    `json:"is_eu_member"`
}

type ipaddresstoASN struct {
	ASN     int    `json:"asn"`
	Route   string `json:"route"`
	Descr   string `json:"descr"`
	Country string `json:"country"`
	Org     string `json:"org"`
}

type ipaddresstoCompany struct {
	Name string `json:"name"`
}

type ipaddresstoResponse struct {
	Success   bool                 `json:"success"`
	IP        string               `json:"ip"`
	RDNS      string               `json:"rdns"`
	Location  *ipaddresstoLocation `json:"location"`
	ASN       *ipaddresstoASN      `json:"asn"`
	Company   *ipaddresstoCompany  `json:"company"`
	IsVPN     bool                 `json:"is_vpn"`
	IsProxy   bool                 `json:"is_proxy"`
	IsTor     bool                 `json:"is_tor"`
	IsHosting bool                 `json:"is_hosting"`
}
