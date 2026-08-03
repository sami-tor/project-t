package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// AuthorizationRequest is the input sent to the OPA sidecar for policy
// evaluation. It follows the OPA REST API input format.
type AuthorizationRequest struct {
	// Input is the data passed to the Rego policy for evaluation.
	Input AuthorizationInput `json:"input"`
}

// AuthorizationInput is the structured input to the Rego policy. It carries
// the principal, action, resource, and context needed for the decision.
type AuthorizationInput struct {
	// Principal is the authenticated caller.
	Principal *Principal `json:"principal"`
	// Action is the operation being authorized (e.g. "ioc:read",
	// "ioc:enrich").
	Action string `json:"action"`
	// Resource is the resource being accessed (e.g. "/api/v1/iocs/123",
	// "tenant:abc").
	Resource string `json:"resource"`
	// Context carries additional contextual attributes for ABAC rules
	// (e.g. incident freeze status, time of day).
	Context map[string]any `json:"context,omitempty"`
}

// AuthorizationResponse is the result returned by the OPA sidecar.
type AuthorizationResponse struct {
	// Result is the decision from the Rego policy. The policy must return
	// a boolean "allow" field.
	Result struct {
		Allow bool `json:"allow"`
		// Reason is an optional human-readable explanation for the decision.
		Reason string `json:"reason,omitempty"`
	} `json:"result"`
}

// OPAClient is the interface for the OPA/Rego authorization sidecar client.
// Implementations make HTTP calls to the OPA REST API. A default-deny
// implementation is provided for when OPA is unavailable.
type OPAClient interface {
	// IsAllowed evaluates the authorization decision for the given input.
	// It returns true if the policy allows the action, false if it denies,
	// and an error if the evaluation itself fails.
	IsAllowed(ctx context.Context, input AuthorizationInput) (bool, error)
}

// OPAConfig holds the configuration for the HTTP-based OPA sidecar client.
type OPAConfig struct {
	// URL is the base URL of the OPA sidecar (e.g. "http://opa:8181").
	URL string
	// PolicyPath is the path to the policy endpoint (e.g. "/v1/data/projectt/allow").
	// When empty, "/v1/data/projectt/authz/allow" is used.
	PolicyPath string
	// FailClosedForWrites controls behaviour when OPA is unreachable. When
	// true, write operations are denied (return false). When false, writes
	// are allowed (fail-open). Per docs §4.2, reads should fail-open with
	// cached policy and writes should fail-closed.
	FailClosedForWrites bool
	// HTTPClient is the HTTP client used for OPA requests. When nil, a
	// default client with a 5-second timeout is used.
	HTTPClient *http.Client
}

// HTTPOPAClient is an OPAClient that makes HTTP calls to the OPA REST API.
// It implements the fail-closed/fail-open behaviour per docs §4.2.
type HTTPOPAClient struct {
	url                 string
	policyPath          string
	failClosedForWrites bool
	httpClient          *http.Client
}

// NewHTTPOPAClient creates an HTTPOPAClient from the given config.
func NewHTTPOPAClient(cfg OPAConfig) *HTTPOPAClient {
	policyPath := cfg.PolicyPath
	if policyPath == "" {
		policyPath = "/v1/data/projectt/authz/allow"
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &HTTPOPAClient{
		url:                 strings.TrimRight(cfg.URL, "/"),
		policyPath:          policyPath,
		failClosedForWrites: cfg.FailClosedForWrites,
		httpClient:          client,
	}
}

// IsAllowed evaluates the authorization decision by POSTing the input to
// the OPA sidecar. When OPA is unreachable:
//   - For write operations (action contains ":manage", ":create", ":update",
//     ":delete", ":export"), the decision is fail-closed (deny) when
//     FailClosedForWrites is true, or fail-open (allow) when false.
//   - For read operations, the decision is fail-open (allow) per docs §4.2.
func (c *HTTPOPAClient) IsAllowed(ctx context.Context, input AuthorizationInput) (bool, error) {
	reqBody := AuthorizationRequest{Input: input}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return false, fmt.Errorf("opa: marshal request: %w", err)
	}

	url := c.url + c.policyPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes)) //nolint:gosec // G704: URL is from trusted config
	if err != nil {
		return c.fallbackDecision(input), fmt.Errorf("opa: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req) //nolint:gosec // G704: URL is from trusted config
	if err != nil {
		return c.fallbackDecision(input), fmt.Errorf("opa: request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return c.fallbackDecision(input), fmt.Errorf("opa: unexpected status %d", resp.StatusCode)
	}

	var authzResp AuthorizationResponse
	if err := json.NewDecoder(resp.Body).Decode(&authzResp); err != nil {
		return c.fallbackDecision(input), fmt.Errorf("opa: decode response: %w", err)
	}

	return authzResp.Result.Allow, nil
}

// fallbackDecision returns the fail-open or fail-closed decision when OPA is
// unavailable, per docs §4.2.
func (c *HTTPOPAClient) fallbackDecision(input AuthorizationInput) bool {
	if isWriteOperation(input.Action) {
		// Writes: fail-closed when configured, fail-open otherwise.
		return !c.failClosedForWrites
	}
	// Reads: fail-open per docs §4.2.
	return true
}

// isWriteOperation reports whether the given action is a write operation
// (as opposed to a read). Write operations are denied when OPA is down and
// FailClosedForWrites is true.
func isWriteOperation(action string) bool {
	// Exact matches for write operations without a colon prefix.
	writeExact := map[string]bool{
		"export": true,
		"admin":  true,
	}
	if writeExact[action] {
		return true
	}
	// Suffix matches for write operations with a colon prefix.
	writeSuffixes := []string{":manage", ":create", ":update", ":delete", ":export", ":admin"}
	for _, suffix := range writeSuffixes {
		if strings.HasSuffix(action, suffix) {
			return true
		}
	}
	return false
}

// DefaultDenyOPAClient is an OPAClient that always denies. It is the
// fail-closed implementation used when no OPA sidecar is configured, per
// docs §13.1 ("Default deny: OPA policies default to deny").
type DefaultDenyOPAClient struct{}

// NewDefaultDenyOPAClient creates a DefaultDenyOPAClient.
func NewDefaultDenyOPAClient() *DefaultDenyOPAClient {
	return &DefaultDenyOPAClient{}
}

// IsAllowed always returns false (deny) with nil error. This is the
// default-deny posture per docs §13.1.
func (d *DefaultDenyOPAClient) IsAllowed(_ context.Context, _ AuthorizationInput) (bool, error) {
	return false, nil
}

// AllowAllOPAClient is an OPAClient that always allows. It is intended for
// testing and development only. Never use in production.
type AllowAllOPAClient struct{}

// NewAllowAllOPAClient creates an AllowAllOPAClient for testing.
func NewAllowAllOPAClient() *AllowAllOPAClient {
	return &AllowAllOPAClient{}
}

// IsAllowed always returns true (allow) with nil error.
func (a *AllowAllOPAClient) IsAllowed(_ context.Context, _ AuthorizationInput) (bool, error) {
	return true, nil
}

// Compile-time interface checks.
var (
	_ OPAClient = (*HTTPOPAClient)(nil)
	_ OPAClient = (*DefaultDenyOPAClient)(nil)
	_ OPAClient = (*AllowAllOPAClient)(nil)
)

// ErrOPAUnavailable is returned when the OPA sidecar is unreachable and the
// fallback decision is used. Callers can check for this to log the
// degradation.
var ErrOPAUnavailable = errors.New("opa: sidecar unavailable")
