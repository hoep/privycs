package main

import (
	"testing"
	"time"
)

// NewOAuthProviderService derives BaseURL as "https://" + getHostname() unless
// a config file supplies frontend.api_base_url. Not parallel: we pin
// PRIVYCS_HOSTNAME for a deterministic host and point PRIVYCS_CONFIG at an
// absent file so no config overrides the host-derived fallback (otherwise the
// result depends on whichever privycs.json the host happens to have -- green on
// a dev box with /etc/privycs/privycs.json, red in CI). The connection pool is
// never dereferenced by the constructor, so a nil pool is safe here.
func TestOAuthCoverage_NewOAuthProviderService_Defaults(t *testing.T) {
	t.Setenv("PRIVYCS_HOSTNAME", "oauth-test-host")
	t.Setenv("PRIVYCS_CONFIG", "/nonexistent/privycs-oauth-test/privycs.json")

	svc, err := NewOAuthProviderService(nil)
	if err != nil {
		t.Fatalf("NewOAuthProviderService returned error: %v", err)
	}
	if svc == nil {
		t.Fatal("expected non-nil service")
	}
	if svc.config == nil {
		t.Fatal("expected non-nil config")
	}
	if svc.config.BaseURL != "https://oauth-test-host" {
		t.Errorf("BaseURL = %q, want host-derived fallback https://oauth-test-host", svc.config.BaseURL)
	}
	if svc.config.StateExpiry != 10*time.Minute {
		t.Errorf("StateExpiry = %v, want 10m", svc.config.StateExpiry)
	}
	if svc.config.CallbackTimeout != 30*time.Second {
		t.Errorf("CallbackTimeout = %v, want 30s", svc.config.CallbackTimeout)
	}
	if svc.config.MaxProviders != 10 {
		t.Errorf("MaxProviders = %d, want 10", svc.config.MaxProviders)
	}
}

// The connectionPool field is stored verbatim from the constructor argument.
func TestOAuthCoverage_NewOAuthProviderService_StoresPool(t *testing.T) {
	t.Parallel()
	pool := &ConnectionPoolManager{}
	svc, err := NewOAuthProviderService(pool)
	if err != nil {
		t.Fatalf("NewOAuthProviderService returned error: %v", err)
	}
	if svc.connectionPool != pool {
		t.Error("connectionPool not stored on the service")
	}
}
