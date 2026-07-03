package main

import (
	"context"
	"testing"
)

// Coverage tests for cmd/gateway/ipsec_overlay_api.go DB-backed functions.
// Strategy: sqlmock-backed *sql.DB with NO expectations registered, so the
// first query errors and we exercise the error-handling path deterministically.

func TestD1IpseOverApi_createIPSecOverlayProvider_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	// All optional credential fields left nil so encField never calls
	// g.agentKeyManager.EncryptKey (which is nil here).
	req := &CreateIPSecOverlayProviderRequest{
		AgentID:      "agent-1",
		Name:         "test-provider",
		ProviderType: "custom",
		AuthMethod:   "psk",
		Enabled:      true,
	}

	provider, err := g.createIPSecOverlayProvider(ctx, req)
	if err == nil {
		t.Error("expected error on DB failure")
	}
	if provider != nil {
		t.Error("expected nil provider on error")
	}
}

func TestD1IpseOverApi_createIPSecOverlayExit_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	req := &CreateIPSecOverlayExitRequest{
		ProviderID:     1,
		ExitName:       "exit-1",
		ServerHostname: "vpn.example.com",
		ServerPort:     500,
		Weight:         1,
	}

	exit, err := g.createIPSecOverlayExit(ctx, req, "", "", "")
	if err == nil {
		t.Error("expected error on DB failure")
	}
	if exit != nil {
		t.Error("expected nil exit on error")
	}
}

func TestD1IpseOverApi_updateIPSecOverlayExitStatus_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	ctx := context.Background()

	err := g.updateIPSecOverlayExitStatus(ctx, 1, true, "healthy")
	if err == nil {
		t.Error("expected error on DB failure")
	}
}
