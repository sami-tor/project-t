package provider

import (
	"context"
	"fmt"
)

const (
	certspotterProviderID      = "certspotter"
	certspotterProviderVersion = "1.0.0"
	certspotterAPIBase         = "https://api.certspotter.com/v1/issuances?"
)

type CertSpotterProvider struct {
	caps Capabilities
}

var _ Provider = (*CertSpotterProvider)(nil)

func NewCertSpotterProvider() *CertSpotterProvider {
	return &CertSpotterProvider{
		caps: Capabilities{
			ID:             certspotterProviderID,
			Version:        certspotterProviderVersion,
			SupportedTypes: []IOCType{IOCTypeDomain},
			Operations:     []Operation{OperationWhois, OperationSSL, OperationReputation},
			RateLimitRPS:   2,
			RateLimitBurst: 5,
		},
	}
}

func (p *CertSpotterProvider) Capabilities() Capabilities { return p.caps }

func (p *CertSpotterProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.IOCType != IOCTypeDomain {
		return nil, fmt.Errorf("certspotter: unsupported IOC type %q", req.IOCType)
	}

	endpoint := certspotterAPIBase + "domain=" + req.IOCValue + "&include_subdomains=true&match_wildcards=true&expand=dns_names"
	var raw certspotterResponse
	if err := httpGet(ctx, endpoint, nil, &raw); err != nil {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: certspotterProviderID,
			Evidence:   nil,
		}, nil
	}

	if len(raw.Value) == 0 {
		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: certspotterProviderID,
			Evidence:   nil,
		}, nil
	}

	return &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: certspotterProviderID,
		Evidence:   p.extractEvidence(&raw),
	}, nil
}

func (p *CertSpotterProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "certspotter provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *CertSpotterProvider) Shutdown(_ context.Context) error { return nil }

func (p *CertSpotterProvider) extractEvidence(raw *certspotterResponse) []Evidence {
	now := nowTime()
	var evidence []Evidence

	seen := make(map[string]struct{})
	var subdomains []string
	revokedCount := 0
	certCount := len(raw.Value)

	var certIDs []string
	for i, cert := range raw.Value {
		if i < 5 {
			certIDs = append(certIDs, cert.ID)
			evidence = append(evidence, Evidence{
				Field: "certificate",
				Value: map[string]any{
					"id":         cert.ID,
					"dns_names":  cert.DNSNames,
					"not_before": cert.NotBefore,
					"not_after":  cert.NotAfter,
					"revoked":    cert.Revoked,
				},
				Source:     certspotterProviderID,
				Confidence: 0.85,
				ObservedAt: now,
			})
		}

		if cert.Revoked {
			revokedCount++
		}

		for _, d := range cert.DNSNames {
			if len(subdomains) >= 100 {
				break
			}
			if _, ok := seen[d]; !ok {
				seen[d] = struct{}{}
				subdomains = append(subdomains, d)
			}
		}
	}

	if len(subdomains) > 100 {
		subdomains = subdomains[:100]
	}

	evidence = append(evidence, Evidence{Field: "cert_count", Value: certCount, Source: certspotterProviderID, Confidence: 0.9, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "subdomains", Value: subdomains, Source: certspotterProviderID, Confidence: 0.85, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "cert_ids", Value: certIDs, Source: certspotterProviderID, Confidence: 0.9, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "revoked_count", Value: revokedCount, Source: certspotterProviderID, Confidence: 0.85, ObservedAt: now})
	evidence = append(evidence, Evidence{Field: "is_subdomain_discovery", Value: true, Source: certspotterProviderID, Confidence: 0.9, ObservedAt: now})

	return evidence
}

type certspotterCert struct {
	ID        string   `json:"id"`
	DNSNames  []string `json:"dns_names"`
	NotBefore string   `json:"not_before"`
	NotAfter  string   `json:"not_after"`
	Revoked   bool     `json:"revoked"`
}

type certspotterResponse struct {
	Value []certspotterCert `json:"value"`
}
