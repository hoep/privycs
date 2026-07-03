package main

import (
	"context"
	"testing"
	"time"
)

// D1ConnEnroV2 tests cover the DB-backed helper functions in
// connect_enrollment_v2_api.go via Strategy 1 (DB-error path): a
// sqlmock-backed Gateway with no expectations registered means every
// query fails, so we assert the documented error-handling behaviour.

func d1ConnEnroV2NewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD1ConnEnroV2DetectAvailableProtocols(t *testing.T) {
	g := d1ConnEnroV2NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	protocols := g.detectAvailableProtocols(ctx, "agent-1")
	if len(protocols) != 1 || protocols[0] != "wireguard" {
		t.Errorf("expected only [wireguard] when both count queries fail, got %v", protocols)
	}
}

func TestD1ConnEnroV2ProvisionConnectOpenVPN(t *testing.T) {
	g := d1ConnEnroV2NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	token := &ConnectEnrollmentToken{InterfaceID: 1}
	cfg, err := g.provisionConnectOpenVPN(ctx, "agent-1", "test-client", token, "vpn.example.com")
	if err == nil {
		t.Error("expected error when no OpenVPN interface is found (mock DB)")
	}
	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
}

func TestD1ConnEnroV2ProvisionConnectIPSec(t *testing.T) {
	g := d1ConnEnroV2NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	token := &ConnectEnrollmentToken{InterfaceID: 1}
	cfg, err := g.provisionConnectIPSec(ctx, "agent-1", "test-client", token, "vpn.example.com", "ios")
	if err == nil {
		t.Error("expected error when no IPSec interface is found (mock DB)")
	}
	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
}

func TestD1ConnEnroV2GetConnectWireGuardConfig(t *testing.T) {
	g := d1ConnEnroV2NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cfg, err := g.getConnectWireGuardConfig(ctx, 1, "agent-1", 1, "vpn.example.com")
	if err == nil {
		t.Error("expected error when peer not found (mock DB)")
	}
	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
}

func TestD1ConnEnroV2GetConnectOpenVPNConfig(t *testing.T) {
	g := d1ConnEnroV2NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cfg, err := g.getConnectOpenVPNConfig(ctx, 1, "agent-1")
	if err == nil {
		t.Error("expected error when no OpenVPN client is found (mock DB)")
	}
	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
}

func TestD1ConnEnroV2GetConnectIPSecConfig(t *testing.T) {
	g := d1ConnEnroV2NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cfg, err := g.getConnectIPSecConfig(ctx, 1, "agent-1")
	if err == nil {
		t.Error("expected error when no IPSec connection is found (mock DB)")
	}
	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
}
