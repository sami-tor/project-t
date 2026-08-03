package auth

import (
	"strings"
	"testing"
)

func TestGeneratePKCEVerifier(t *testing.T) {
	t.Parallel()

	verifier, err := GeneratePKCEVerifier(0)
	if err != nil {
		t.Fatalf("GeneratePKCEVerifier() error = %v", err)
	}
	if len(verifier) == 0 {
		t.Fatal("GeneratePKCEVerifier() returned empty verifier")
	}

	// Two verifiers should be different (random).
	v2, _ := GeneratePKCEVerifier(0)
	if verifier == v2 {
		t.Fatal("two verifiers are the same, expected random")
	}
}

func TestGeneratePKCEVerifierInvalidLength(t *testing.T) {
	t.Parallel()

	tests := []int{0, -1, 42, 129}
	for _, length := range tests {
		if length == 0 {
			continue // 0 uses default
		}
		_, err := GeneratePKCEVerifier(length)
		if err == nil {
			t.Errorf("GeneratePKCEVerifier(%d) error = nil, want error", length)
		}
	}
}

func TestPKCEChallenge(t *testing.T) {
	t.Parallel()

	verifier, _ := GeneratePKCEVerifier(64)
	challenge := verifier.Challenge()

	if len(challenge) == 0 {
		t.Fatal("Challenge() returned empty challenge")
	}
	if string(challenge) == string(verifier) {
		t.Fatal("challenge should differ from verifier")
	}

	// Same verifier should produce same challenge (deterministic).
	challenge2 := verifier.Challenge()
	if challenge != challenge2 {
		t.Fatal("challenge is not deterministic")
	}
}

func TestGenerateState(t *testing.T) {
	t.Parallel()

	state1, err := GenerateState()
	if err != nil {
		t.Fatalf("GenerateState() error = %v", err)
	}
	if state1 == "" {
		t.Fatal("GenerateState() returned empty state")
	}

	state2, _ := GenerateState()
	if state1 == state2 {
		t.Fatal("two states are the same, expected random")
	}
}

func TestVerifyState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		sent     string
		received string
		want     bool
	}{
		{name: "match", sent: "abc", received: "abc", want: true},
		{name: "mismatch", sent: "abc", received: "xyz", want: false},
		{name: "empty sent", sent: "", received: "abc", want: false},
		{name: "empty received", sent: "abc", received: "", want: false},
		{name: "both empty", sent: "", received: "", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := VerifyState(tc.sent, tc.received)
			if got != tc.want {
				t.Errorf("VerifyState(%q, %q) = %v, want %v", tc.sent, tc.received, got, tc.want)
			}
		})
	}
}

func TestOAuth2ConfigAuthorizationURL(t *testing.T) {
	t.Parallel()

	cfg := &OAuth2Config{
		ClientID:    "test-client",
		RedirectURL: "http://localhost:8080/callback",
		Scopes:      []string{"openid", "profile"},
		AuthURL:     "https://idp.example.com/authorize",
	}

	verifier, _ := GeneratePKCEVerifier(64)
	url, err := cfg.AuthorizationURL(verifier, "test-state")
	if err != nil {
		t.Fatalf("AuthorizationURL() error = %v", err)
	}

	if url == "" {
		t.Fatal("AuthorizationURL() returned empty URL")
	}
	// URL should contain the client_id, redirect_uri, state, and code_challenge.
	for _, param := range []string{"client_id=test-client", "state=test-state", "code_challenge_method=S256"} {
		if !strings.Contains(url, param) {
			t.Errorf("AuthorizationURL() missing %q in %q", param, url)
		}
	}
}

func TestOAuth2ConfigAuthorizationURLErrors(t *testing.T) {
	t.Parallel()

	verifier, _ := GeneratePKCEVerifier(64)

	t.Run("missing AuthURL", func(t *testing.T) {
		t.Parallel()
		cfg := &OAuth2Config{ClientID: "test"}
		_, err := cfg.AuthorizationURL(verifier, "state")
		if err == nil {
			t.Fatal("AuthorizationURL() error = nil, want error for missing AuthURL")
		}
	})

	t.Run("missing ClientID", func(t *testing.T) {
		t.Parallel()
		cfg := &OAuth2Config{AuthURL: "https://idp.example.com/authorize"}
		_, err := cfg.AuthorizationURL(verifier, "state")
		if err == nil {
			t.Fatal("AuthorizationURL() error = nil, want error for missing ClientID")
		}
	})
}
