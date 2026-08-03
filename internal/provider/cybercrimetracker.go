package provider

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	cctrackerProviderID      = "cctracker"
	cctrackerProviderVersion = "1.0.0"
	cctrackerIPsURL          = "https://cybercrime-tracker.net/api/ips/"
	cctrackerDomainsURL      = "https://cybercrime-tracker.net/api/domains/"
)

type CyberCrimeTrackerProvider struct {
	caps Capabilities
}

var _ Provider = (*CyberCrimeTrackerProvider)(nil)

func NewCyberCrimeTrackerProvider() *CyberCrimeTrackerProvider {
	return &CyberCrimeTrackerProvider{
		caps: Capabilities{
			ID:             cctrackerProviderID,
			Version:        cctrackerProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeDomain},
			Operations:     []Operation{OperationReputation, OperationMalware},
			RateLimitRPS:   5,
			RateLimitBurst: 10,
		},
	}
}

func (c *CyberCrimeTrackerProvider) Capabilities() Capabilities { return c.caps }

type cctrackerEntry struct {
	IP        string `json:"ip"`
	Domain    string `json:"domain"`
	Type      string `json:"type"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
	Source    string `json:"source"`
}

func (c *CyberCrimeTrackerProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	resp := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: cctrackerProviderID,
	}

	var apiURL string
	switch req.IOCType {
	case IOCTypeIPv4:
		apiURL = cctrackerIPsURL + "?ip=" + req.IOCValue
	case IOCTypeDomain:
		apiURL = cctrackerDomainsURL + "?domain=" + req.IOCValue
	default:
		return resp, nil
	}

	var entries []cctrackerEntry
	if err := httpGet(ctx, apiURL, nil, &entries); err != nil {
		return nil, fmt.Errorf("cctracker: query %s %q: %w", req.IOCType, req.IOCValue, err)
	}

	raw, _ := json.Marshal(entries)
	resp.Raw = raw

	if len(entries) == 0 {
		return resp, nil
	}

	now := nowTime()
	for _, e := range entries {
		resp.Evidence = append(resp.Evidence, Evidence{
			Field:      "c2_type",
			Value:      e.Type,
			Source:     cctrackerProviderID,
			Confidence: 0.9,
			ObservedAt: now,
			RawRef:     "type",
		})
		resp.Evidence = append(resp.Evidence, Evidence{
			Field:      "first_seen",
			Value:      e.FirstSeen,
			Source:     cctrackerProviderID,
			Confidence: 0.85,
			ObservedAt: now,
			RawRef:     "first_seen",
		})
		resp.Evidence = append(resp.Evidence, Evidence{
			Field:      "last_seen",
			Value:      e.LastSeen,
			Source:     cctrackerProviderID,
			Confidence: 0.85,
			ObservedAt: now,
			RawRef:     "last_seen",
		})
		resp.Evidence = append(resp.Evidence, Evidence{
			Field:      "source",
			Value:      e.Source,
			Source:     cctrackerProviderID,
			Confidence: 0.8,
			ObservedAt: now,
			RawRef:     "source",
		})
	}
	resp.Evidence = append(resp.Evidence, Evidence{
		Field:      "is_c2",
		Value:      true,
		Source:     cctrackerProviderID,
		Confidence: 0.92,
		ObservedAt: now,
		RawRef:     "entries",
	})

	return resp, nil
}

func (c *CyberCrimeTrackerProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "cybercrime tracker provider is ready",
		CheckedAt: nowTime(),
	}, nil
}

func (c *CyberCrimeTrackerProvider) Shutdown(_ context.Context) error { return nil }
