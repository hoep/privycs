package main

import (
	"testing"
	"time"
)

// NewOAuthProviderService reads config/privycs.json relative to the working
// directory. Under `go test` the working directory is cmd/gateway, where no
// such file exists, so the constructor deterministically falls back to the
// hard-coded default BaseURL. The connection pool is never dereferenced by the
// constructor, so a nil pool is safe here.
func TestOAuthCoverage_NewOAuthProviderService_Defaults(t *testing.T) {
	t.Parallel()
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
	if svc.config.BaseURL != "https://app.privycs.com" {
		t.Errorf("BaseURL = %q, want fallback default", svc.config.BaseURL)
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
