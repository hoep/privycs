package main

// Tests for cmd/gateway/shield_provider_link_lifecycle.go
//
// Strategy: construct a *Gateway backed by newSQLMockDBManager(t) (no
// expectations registered), so the link lookup query errors immediately
// and each function takes its documented "log and return" error path
// before ever reaching a network call (SendCommandAndWait).

import (
	"context"
	"testing"
)

func D1ShieProvLink1_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

func TestD1ShieProvLink1_ActivateShieldProviderLinkAsync_DBError(t *testing.T) {
	t.Parallel()
	g := D1ShieProvLink1_newGateway(t)
	// getLinkByID errors with no expectation registered -> the function
	// logs, attempts (and ignores the error of) updateLinkStatus, and
	// returns before ever calling SendCommandAndWait.
	g.activateShieldProviderLinkAsync(1)
}

func TestD1ShieProvLink1_DeactivateShieldProviderLinkSync_DBError(t *testing.T) {
	t.Parallel()
	g := D1ShieProvLink1_newGateway(t)
	// getLinkByID errors -> function logs and returns before reaching
	// SendCommandAndWait.
	g.deactivateShieldProviderLinkSync(1)
}

func TestD1ShieProvLink1_TriggerShieldBypassNetworkUpdateForClient_OpenVPN_DBError(t *testing.T) {
	t.Parallel()
	g := D1ShieProvLink1_newGateway(t)
	ctx := context.Background()
	// GetClientInterfaceID errors with no expectation registered -> function
	// logs a debug line and returns.
	g.TriggerShieldBypassNetworkUpdateForClient(ctx, 1, "openvpn")
}

func TestD1ShieProvLink1_TriggerShieldBypassNetworkUpdateForClient_WireGuard_DBError(t *testing.T) {
	t.Parallel()
	g := D1ShieProvLink1_newGateway(t)
	ctx := context.Background()
	// GetPeerInterfaceID errors with no expectation registered -> function
	// logs a debug line and returns.
	g.TriggerShieldBypassNetworkUpdateForClient(ctx, 1, "wireguard")
}
