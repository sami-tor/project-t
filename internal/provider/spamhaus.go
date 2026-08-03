package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
)

const (
	spamhausProviderID      = "spamhaus"
	spamhausProviderVersion = "1.0.0"
	spamhausZenSuffix       = ".zen.spamhaus.org"
	spamhausDBLSuffix       = ".dbl.spamhaus.org"
)

type SpamhausProvider struct {
	caps Capabilities
}

var _ Provider = (*SpamhausProvider)(nil)

func NewSpamhausProvider() *SpamhausProvider {
	return &SpamhausProvider{
		caps: Capabilities{
			ID:             spamhausProviderID,
			Version:        spamhausProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4, IOCTypeDomain},
			Operations:     []Operation{OperationReputation},
			RateLimitRPS:   20,
			RateLimitBurst: 40,
		},
	}
}

func (p *SpamhausProvider) Capabilities() Capabilities { return p.caps }

func (p *SpamhausProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var queryHost string
	switch req.IOCType {
	case IOCTypeIPv4:
		reversed, err := reverseIPv4(req.IOCValue)
		if err != nil {
			return nil, err
		}
		queryHost = reversed + spamhausZenSuffix
	case IOCTypeDomain:
		queryHost = req.IOCValue + spamhausDBLSuffix
	default:
		return nil, fmt.Errorf("spamhaus: unsupported IOC type %q", req.IOCType)
	}

	resolver := net.DefaultResolver
	lookupCh := make(chan lookupResult, 1)
	go func() {
		hosts, err := resolver.LookupHost(context.Background(), queryHost)
		lookupCh <- lookupResult{hosts: hosts, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-lookupCh:
		if res.err != nil {
			if isNXDOMAIN(res.err) {
				return &QueryResponse{
					IOCType:    req.IOCType,
					IOCValue:   req.IOCValue,
					ProviderID: spamhausProviderID,
					Evidence:   nil,
				}, nil
			}
			return nil, fmt.Errorf("spamhaus: DNS lookup for %s: %w", queryHost, res.err)
		}

		listName, threatLevel := classifyListing(res.hosts)
		if listName == "" {
			return &QueryResponse{
				IOCType:    req.IOCType,
				IOCValue:   req.IOCValue,
				ProviderID: spamhausProviderID,
				Evidence:   nil,
			}, nil
		}

		now := nowTime()
		evidence := []Evidence{
			{
				Field:      "is_listed",
				Value:      true,
				Source:     spamhausProviderID,
				Confidence: 0.95,
				ObservedAt: now,
			},
			{
				Field:      "list_name",
				Value:      listName,
				Source:     spamhausProviderID,
				Confidence: 0.95,
				ObservedAt: now,
			},
			{
				Field:      "threat_level",
				Value:      threatLevel,
				Source:     spamhausProviderID,
				Confidence: 0.9,
				ObservedAt: now,
			},
			{
				Field:      "return_codes",
				Value:      res.hosts,
				Source:     spamhausProviderID,
				Confidence: 0.9,
				ObservedAt: now,
			},
		}

		rawBytes, _ := json.Marshal(map[string]any{
			"query":        queryHost,
			"return_codes": res.hosts,
			"list_name":    listName,
			"threat_level": threatLevel,
		})

		return &QueryResponse{
			IOCType:    req.IOCType,
			IOCValue:   req.IOCValue,
			ProviderID: spamhausProviderID,
			Evidence:   evidence,
			Raw:        rawBytes,
		}, nil
	}
}

func (p *SpamhausProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "spamhaus provider ready (DNS-based)",
		CheckedAt: nowTime(),
	}, nil
}

func (p *SpamhausProvider) Shutdown(_ context.Context) error { return nil }

func reverseIPv4(ip string) (string, error) {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return "", fmt.Errorf("spamhaus: invalid IPv4 address %q", ip)
	}
	for i := 0; i < len(parts)/2; i++ {
		parts[i], parts[len(parts)-1-i] = parts[len(parts)-1-i], parts[i]
	}
	return strings.Join(parts, "."), nil
}

func isNXDOMAIN(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "no such host") || strings.Contains(msg, "NXDOMAIN") || strings.Contains(msg, "not found")
}

func classifyListing(hosts []string) (string, string) {
	for _, h := range hosts {
		switch h {
		case "127.0.0.2":
			return "SBL", "high"
		case "127.0.0.3":
			return "SBL-CSS", "medium"
		case "127.0.0.4":
			return "XBL", "high"
		case "127.0.0.5":
			return "NJABL", "medium"
		case "127.0.0.6":
			return "DROP", "critical"
		case "127.0.0.9":
			return "SBL-CSS", "medium"
		case "127.0.0.10":
			return "SBL", "high"
		case "127.0.0.11":
			return "SBL", "high"
		}
	}
	return "", ""
}

type lookupResult struct {
	hosts []string
	err   error
}
