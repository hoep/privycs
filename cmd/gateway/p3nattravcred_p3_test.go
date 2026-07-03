package main

import (
	"context"
	"testing"
)

// p3nattravcredmkGateway builds a *Gateway backed by a sqlmock DB (no
// expectations registered) so DB-backed methods hit their error path instead
// of dereferencing a nil pool.
func p3nattravcredmkGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestP3NatTravCred_GenerateCredential_ConfigLoadError(t *testing.T) {
	gw := p3nattravcredmkGateway(t)
	svc := NewNATTraversalCredentialService(gw)

	req := &NATTraversalCredentialRequest{
		AgentID:  "agent-1",
		Protocol: "wireguard",
	}

	cred, err := svc.GenerateCredential(context.Background(), req, "user-1")
	if err == nil {
		t.Error("expected an error when the NAT traversal config cannot be loaded from the DB")
	}
	if cred != nil {
		t.Errorf("expected nil credential on error, got %+v", cred)
	}
}

func TestP3NatTravCred_GetSharedSecret_ConfigLoadError(t *testing.T) {
	gw := p3nattravcredmkGateway(t)
	svc := NewNATTraversalCredentialService(gw)

	secret, err := svc.GetSharedSecret(context.Background())
	if err == nil {
		t.Error("expected an error when the NAT traversal config cannot be loaded from the DB")
	}
	if secret != "" {
		t.Errorf("expected empty secret on error, got %q", secret)
	}
}

func TestP3NatTravCred_GenerateAndStoreSharedSecret_StoreError(t *testing.T) {
	gw := p3nattravcredmkGateway(t)
	svc := NewNATTraversalCredentialService(gw)

	// generateAndStoreSharedSecret generates the random secret itself (always
	// succeeds) then attempts to persist it via SetTURNSharedSecret, which
	// must fail against the unconfigured sqlmock DB.
	secret, err := svc.generateAndStoreSharedSecret(context.Background())
	if err == nil {
		t.Error("expected an error when storing the shared secret fails")
	}
	if secret != "" {
		t.Errorf("expected empty secret on store error, got %q", secret)
	}
}
