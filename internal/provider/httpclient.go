package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// HTTPClient is a shared HTTP client used by all real provider implementations.
// It has sensible defaults: 10s timeout, JSON content-type, and a Project-T
// user-agent string identifying the platform.
var HTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

// UserAgent is the User-Agent header sent with all provider HTTP requests.
const UserAgent = "Project-T-CTI/1.0 (threat-intelligence-platform)"

// httpGet performs an HTTP GET request and decodes the JSON response into v.
// It sets the User-Agent header and any additional headers provided. The
// context is honoured for cancellation/timeout.
func httpGet(ctx context.Context, url string, headers map[string]string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("provider: create GET request: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json")
	for k, val := range headers {
		req.Header.Set(k, val)
	}

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("provider: GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("provider: GET %s: HTTP %d: %s", url, resp.StatusCode, string(body))
	}

	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("provider: decode response from %s: %w", url, err)
	}
	return nil
}

// httpPostForm performs an HTTP POST request with form-encoded body and decodes
// the JSON response into v. Used by Abuse.ch APIs that accept form POSTs.
func httpPostForm(ctx context.Context, url string, formFields map[string]string, v any) error {
	form := urlValues(formFields)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(form))
	if err != nil {
		return fmt.Errorf("provider: create POST request: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("provider: POST %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("provider: POST %s: HTTP %d: %s", url, resp.StatusCode, string(body))
	}

	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("provider: decode response from %s: %w", url, err)
	}
	return nil
}

// httpPostJSON performs an HTTP POST request with a JSON body and decodes the
// JSON response into v. Used by APIs that accept JSON POST bodies.
func httpPostJSON(ctx context.Context, url string, body []byte, headers map[string]string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("provider: create POST request: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, val := range headers {
		req.Header.Set(k, val)
	}

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("provider: POST %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("provider: POST %s: HTTP %d: %s", url, resp.StatusCode, string(respBody))
	}

	if v != nil {
		if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
			return fmt.Errorf("provider: decode response from %s: %w", url, err)
		}
	}
	return nil
}

// urlValues encodes a map of form fields into a URL-encoded string.
func urlValues(fields map[string]string) string {
	var parts []string
	for k, v := range fields {
		parts = append(parts, k+"="+urlEscape(v))
	}
	return strings.Join(parts, "&")
}

// urlEscape does minimal URL-encoding of a value (enough for form fields).
func urlEscape(s string) string {
	s = strings.ReplaceAll(s, " ", "+")
	s = strings.ReplaceAll(s, "&", "%26")
	s = strings.ReplaceAll(s, "=", "%3D")
	return s
}

// getEnvOrEmpty returns the value of an environment variable or empty string.
// This is used by providers to read API keys from the environment.
func getEnvOrEmpty(key string) string {
	return envLookup(key)
}

// envLookup is a variable so tests can stub it.
var envLookup = os.Getenv

// hasAPIKey reports whether an API key environment variable is set.
func hasAPIKey(key string) bool {
	return getEnvOrEmpty(key) != ""
}

// nowTime returns the current time. It is a variable so tests can stub it.
var nowTime = func() time.Time { return time.Now().UTC() }
