package main

// Coverage tests for the pure TODO-stubs in wireguard_integration.go
// (Phase F-209).
//
// These helpers are placeholder DB lookups (per the comments) that
// currently return constant values. Pin those values so when the
// real DB-backed implementations land, the regression catches
// them and forces a test update.

import (
	"testing"
)

func TestWireGuardIntegration_GetServerPublicKey_StubReturnsEmpty(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	if got := w.getServerPublicKey(1); got != "" {
		t.Errorf("TODO stub must return empty string, got %q", got)
	}
}

func TestWireGuardIntegration_GetServerEndpoint_StubReturnsEmpty(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	if got := w.getServerEndpoint(1); got != "" {
		t.Errorf("TODO stub must return empty string, got %q", got)
	}
}

func TestWireGuardIntegration_GetDNSServer_StubReturnsEmpty(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	if got := w.getDNSServer(1); got != "" {
		t.Errorf("TODO stub must return empty string, got %q", got)
	}
}

// CONTRACT PIN: getInterfaceName returns "wg<N>" -- the convention
// the agent's wg-quick commands expect. Drift would silently
// break `wg-quick up`.
func TestWireGuardIntegration_GetInterfaceName_WgPrefix(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	cases := map[int]string{
		0:    "wg0",
		1:    "wg1",
		42:   "wg42",
		1000: "wg1000",
	}
	for id, want := range cases {
		if got := w.getInterfaceName(id); got != want {
			t.Errorf("id=%d: got %q want %q", id, got, want)
		}
	}
}
