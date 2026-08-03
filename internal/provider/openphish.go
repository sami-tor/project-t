package provider

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// openphishClient has a longer timeout for the large feed download.
var openphishClient = &http.Client{
	Timeout: 30 * time.Second,
}

const (
	openphishProviderID      = "openphish"
	openphishProviderVersion = "1.0.0"
	openphishURL             = "https://openphish.com/feed.txt"
	openphishCacheTTL        = 5 * time.Minute
)

type OpenPhishProvider struct {
	caps       Capabilities
	mu         sync.Mutex
	feed       map[string]struct{}
	normalized map[string]struct{}
	domains    map[string]struct{}
	lastFetch  time.Time
}

var _ Provider = (*OpenPhishProvider)(nil)

func NewOpenPhishProvider() *OpenPhishProvider {
	return &OpenPhishProvider{
		caps: Capabilities{
			ID:             openphishProviderID,
			Version:        openphishProviderVersion,
			SupportedTypes: []IOCType{IOCTypeURL, IOCTypeDomain},
			Operations:     []Operation{OperationReputation, OperationMalware},
			RateLimitRPS:   1,
			RateLimitBurst: 1,
		},
	}
}

func (p *OpenPhishProvider) Capabilities() Capabilities { return p.caps }

func (p *OpenPhishProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	resp := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: openphishProviderID,
	}

	if err := p.refresh(ctx); err != nil {
		return nil, err
	}

	p.mu.Lock()
	feed := p.feed
	normalized := p.normalized
	domains := p.domains
	p.mu.Unlock()

	switch req.IOCType {
	case IOCTypeURL:
		if _, ok := feed[req.IOCValue]; ok {
			resp.Evidence = []Evidence{{
				Field:      "is_phishing",
				Value:      true,
				Source:     openphishProviderID,
				Confidence: 0.9,
				ObservedAt: nowTime(),
				RawRef:     openphishURL,
			}}
			return resp, nil
		}
		norm := normalizeOpenPhishURL(req.IOCValue)
		if _, ok := normalized[norm]; ok {
			resp.Evidence = []Evidence{{
				Field:      "is_phishing",
				Value:      true,
				Source:     openphishProviderID,
				Confidence: 0.9,
				ObservedAt: nowTime(),
				RawRef:     openphishURL,
			}}
			return resp, nil
		}
	case IOCTypeDomain:
		d := strings.ToLower(strings.TrimSpace(req.IOCValue))
		if _, ok := domains[d]; ok {
			resp.Evidence = []Evidence{{
				Field:      "is_phishing",
				Value:      true,
				Source:     openphishProviderID,
				Confidence: 0.9,
				ObservedAt: nowTime(),
				RawRef:     openphishURL,
			}}
			return resp, nil
		}
	}

	return resp, nil
}

func (p *OpenPhishProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "openphish provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *OpenPhishProvider) Shutdown(_ context.Context) error { return nil }

func (p *OpenPhishProvider) refresh(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	p.mu.Lock()
	if !p.lastFetch.IsZero() && nowTime().Sub(p.lastFetch) < openphishCacheTTL {
		p.mu.Unlock()
		return nil
	}
	p.lastFetch = nowTime()
	p.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, openphishURL, nil)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return nil
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/plain")

	r, err := openphishClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return nil
	}
	defer r.Body.Close()

	if r.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1024))
		_ = body
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return nil
	}

	feed := make(map[string]struct{})
	normalized := make(map[string]struct{})
	domains := make(map[string]struct{})

	scanner := bufio.NewScanner(r.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		feed[line] = struct{}{}

		u, err := url.Parse(line)
		if err != nil || u.Host == "" {
			continue
		}
		u.Scheme = strings.ToLower(u.Scheme)
		u.Host = strings.ToLower(u.Host)
		u.Path = strings.ToLower(u.Path)
		u.RawQuery = ""
		u.Fragment = ""
		normalized[u.String()] = struct{}{}
		domains[strings.ToLower(u.Hostname())] = struct{}{}
	}

	p.mu.Lock()
	p.feed = feed
	p.normalized = normalized
	p.domains = domains
	p.mu.Unlock()
	return nil
}

func normalizeOpenPhishURL(s string) string {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return strings.ToLower(s)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Path = strings.ToLower(u.Path)
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}
