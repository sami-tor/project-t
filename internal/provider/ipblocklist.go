package provider

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	ipblocklistProviderID      = "ipblocklist"
	ipblocklistProviderVersion = "1.0.0"
	ipblocklistCacheTTL        = 5 * time.Minute
)

type ipblocklistSource struct {
	name string
	url  string
}

var ipblocklistSources = []ipblocklistSource{
	{name: "greensnow", url: "https://blocklist.greensnow.co/greensnow.txt"},
	{name: "blocklist_de", url: "https://lists.blocklist.de/lists/all.txt"},
	{name: "binarydefense", url: "https://www.binarydefense.com/banlist.txt"},
}

type IPBlocklistProvider struct {
	caps      Capabilities
	mu        sync.Mutex
	ipToLists map[string]map[string]struct{}
	lastFetch time.Time
}

var _ Provider = (*IPBlocklistProvider)(nil)

func NewIPBlocklistProvider() *IPBlocklistProvider {
	return &IPBlocklistProvider{
		caps: Capabilities{
			ID:             ipblocklistProviderID,
			Version:        ipblocklistProviderVersion,
			SupportedTypes: []IOCType{IOCTypeIPv4},
			Operations:     []Operation{OperationReputation, OperationMalware},
			RateLimitRPS:   1,
			RateLimitBurst: 1,
		},
	}
}

func (p *IPBlocklistProvider) Capabilities() Capabilities { return p.caps }

func (p *IPBlocklistProvider) Query(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	resp := &QueryResponse{
		IOCType:    req.IOCType,
		IOCValue:   req.IOCValue,
		ProviderID: ipblocklistProviderID,
	}

	if req.IOCType != IOCTypeIPv4 {
		return resp, nil
	}

	if err := p.refresh(ctx); err != nil {
		return nil, err
	}

	p.mu.Lock()
	ipToLists := p.ipToLists
	p.mu.Unlock()

	if ipToLists == nil {
		return resp, nil
	}

	lists, ok := ipToLists[req.IOCValue]
	if !ok {
		return resp, nil
	}

	now := nowTime()
	for listName := range lists {
		resp.Evidence = append(resp.Evidence, Evidence{
			Field:      "is_listed",
			Value:      true,
			Source:     ipblocklistProviderID,
			Confidence: 0.75,
			ObservedAt: now,
			RawRef:     listName,
		})
		resp.Evidence = append(resp.Evidence, Evidence{
			Field:      "list_name",
			Value:      listName,
			Source:     ipblocklistProviderID,
			Confidence: 0.75,
			ObservedAt: now,
		})
	}

	return resp, nil
}

func (p *IPBlocklistProvider) Health(ctx context.Context) (*HealthStatus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &HealthStatus{
		Status:    HealthStatusHealthy,
		Message:   "ipblocklist provider ready",
		CheckedAt: nowTime(),
	}, nil
}

func (p *IPBlocklistProvider) Shutdown(_ context.Context) error { return nil }

func (p *IPBlocklistProvider) refresh(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	p.mu.Lock()
	if !p.lastFetch.IsZero() && nowTime().Sub(p.lastFetch) < ipblocklistCacheTTL {
		p.mu.Unlock()
		return nil
	}
	p.lastFetch = nowTime()
	p.mu.Unlock()

	combined, ok := p.downloadLists(ctx)
	if !ok {
		return nil
	}

	p.mu.Lock()
	p.ipToLists = combined
	p.mu.Unlock()
	return nil
}

type ipblocklistResult struct {
	name string
	ips  map[string]struct{}
}

func (p *IPBlocklistProvider) downloadLists(ctx context.Context) (map[string]map[string]struct{}, bool) {
	results := make(chan ipblocklistResult, len(ipblocklistSources))
	var wg sync.WaitGroup
	for _, s := range ipblocklistSources {
		wg.Add(1)
		go func(s ipblocklistSource) {
			defer wg.Done()
			ips, err := p.downloadList(ctx, s.url)
			if err != nil || len(ips) == 0 {
				results <- ipblocklistResult{name: s.name}
				return
			}
			results <- ipblocklistResult{name: s.name, ips: ips}
		}(s)
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	combined := make(map[string]map[string]struct{})
	for r := range results {
		for ip := range r.ips {
			if combined[ip] == nil {
				combined[ip] = make(map[string]struct{})
			}
			combined[ip][r.name] = struct{}{}
		}
	}
	return combined, len(combined) > 0
}

func (p *IPBlocklistProvider) downloadList(ctx context.Context, listURL string) (map[string]struct{}, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, listURL, nil)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/plain")

	resp, err := HTTPClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("ipblocklist: GET %s: HTTP %d: %s", listURL, resp.StatusCode, string(body))
	}

	ips := make(map[string]struct{})
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ips[line] = struct{}{}
	}
	return ips, nil
}
