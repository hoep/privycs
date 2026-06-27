package main

// Coverage tests for interfaces_config_integration.go.
//
// These exercise the pure WireGuard config-string builders. None of the
// functions under test touch the database, the OS, or the network on the
// paths covered here:
//   - buildPeerConfig is a pure string builder.
//   - buildWireGuardConfig converts the request to a domain entity and runs
//     the in-memory InterfaceConfigGenerator (or the legacy string fallback).
//   - buildWireGuardConfigWithRoleMode delegates to buildWireGuardConfig when
//     Role+Mode are empty (legacy/backward-compat branch).
//   - getExternalInterfaceForAgent reads /proc/net/route locally (no exec,
//     no remote network) and falls back to "eth0".
//
// All identifiers are prefixed icfg / TestIcfg to avoid collisions with the
// existing test helpers in this package.

import (
	"context"
	"strings"
	"testing"
)

func icfgGateway() *Gateway {
	return &Gateway{}
}

func icfgKeepalive(v int) *int { return &v }

// --- buildPeerConfig ---------------------------------------------------------

func TestIcfgBuildPeerConfig_Full(t *testing.T) {
	g := icfgGateway()
	out := g.buildPeerConfig(PeerCreateRequest{
		PublicKey:           "PUBKEYAAA=",
		PeerName:            "laptop",
		PresharedKey:        "PSKBBB=",
		Endpoint:            "1.2.3.4:51820",
		AllowedIPs:          []string{"10.0.0.2/32", "10.0.0.3/32"},
		PersistentKeepalive: icfgKeepalive(25),
	})

	if !strings.Contains(out, "[Peer]") {
		t.Fatalf("expected [Peer] header, got:\n%s", out)
	}
	if !strings.Contains(out, "# Name: laptop") {
		t.Errorf("expected name comment, got:\n%s", out)
	}
	if !strings.Contains(out, "PublicKey = PUBKEYAAA=") {
		t.Errorf("expected public key line, got:\n%s", out)
	}
	if !strings.Contains(out, "PresharedKey = PSKBBB=") {
		t.Errorf("expected preshared key line, got:\n%s", out)
	}
	if !strings.Contains(out, "Endpoint = 1.2.3.4:51820") {
		t.Errorf("expected endpoint line, got:\n%s", out)
	}
	if !strings.Contains(out, "AllowedIPs = 10.0.0.2/32, 10.0.0.3/32") {
		t.Errorf("expected joined allowed IPs, got:\n%s", out)
	}
	if !strings.Contains(out, "PersistentKeepalive = 25") {
		t.Errorf("expected keepalive line, got:\n%s", out)
	}
}

func TestIcfgBuildPeerConfig_Minimal(t *testing.T) {
	g := icfgGateway()
	out := g.buildPeerConfig(PeerCreateRequest{
		PublicKey: "ONLYKEY=",
	})

	if !strings.Contains(out, "PublicKey = ONLYKEY=") {
		t.Fatalf("expected public key line, got:\n%s", out)
	}
	// Optional fields must be omitted when empty / nil.
	if strings.Contains(out, "# Name:") {
		t.Errorf("did not expect name comment for empty PeerName:\n%s", out)
	}
	if strings.Contains(out, "PresharedKey") {
		t.Errorf("did not expect preshared key line:\n%s", out)
	}
	if strings.Contains(out, "Endpoint") {
		t.Errorf("did not expect endpoint line:\n%s", out)
	}
	if strings.Contains(out, "AllowedIPs") {
		t.Errorf("did not expect allowed IPs line:\n%s", out)
	}
	if strings.Contains(out, "PersistentKeepalive") {
		t.Errorf("did not expect keepalive line:\n%s", out)
	}
}

func TestIcfgBuildPeerConfig_ZeroKeepaliveOmitted(t *testing.T) {
	g := icfgGateway()
	zero := 0
	out := g.buildPeerConfig(PeerCreateRequest{
		PublicKey:           "KEY=",
		PersistentKeepalive: &zero,
	})
	if strings.Contains(out, "PersistentKeepalive") {
		t.Errorf("keepalive of 0 must be omitted, got:\n%s", out)
	}
}

// --- buildWireGuardConfig ----------------------------------------------------

func TestIcfgBuildWireGuardConfig_Valid(t *testing.T) {
	g := icfgGateway()
	out := g.buildWireGuardConfig(InterfaceCreateRequest{
		InterfaceName: "wg0",
		InterfaceRole: "server",
		InterfaceMode: "server",
		ListenPort:    51820,
		Address:       []string{"10.0.0.1/24"},
	})

	if !strings.Contains(out, "[Interface]") {
		t.Fatalf("expected [Interface] section, got:\n%s", out)
	}
	if !strings.Contains(out, "10.0.0.1/24") {
		t.Errorf("expected address in config, got:\n%s", out)
	}
}

func TestIcfgBuildWireGuardConfig_EmptyNameFallsBackToLegacy(t *testing.T) {
	g := icfgGateway()
	// Empty interface name makes convertToVPNInterface fail, exercising the
	// legacy string-builder fallback path inside buildWireGuardConfig.
	out := g.buildWireGuardConfig(InterfaceCreateRequest{
		InterfaceName: "",
		ListenPort:    51821,
		Address:       []string{"10.9.9.1/24"},
		DNS:           []string{"1.1.1.1"},
		MTU:           1380,
	})

	if !strings.Contains(out, "[Interface]") {
		t.Fatalf("expected legacy [Interface] section, got:\n%s", out)
	}
	if !strings.Contains(out, "ListenPort = 51821") {
		t.Errorf("expected legacy listen port, got:\n%s", out)
	}
	if !strings.Contains(out, "Address = 10.9.9.1/24") {
		t.Errorf("expected legacy address, got:\n%s", out)
	}
	if !strings.Contains(out, "DNS = 1.1.1.1") {
		t.Errorf("expected legacy DNS, got:\n%s", out)
	}
	if !strings.Contains(out, "MTU = 1380") {
		t.Errorf("expected legacy MTU, got:\n%s", out)
	}
}

// --- buildWireGuardConfigWithRoleMode ----------------------------------------

func TestIcfgBuildWithRoleMode_LegacyBranch(t *testing.T) {
	g := icfgGateway()
	// No Role/Mode -> delegates to buildWireGuardConfig (no DB access).
	out, err := g.buildWireGuardConfigWithRoleMode(context.Background(), InterfaceCreateRequest{
		InterfaceName: "wg1",
		ListenPort:    51822,
		Address:       []string{"10.5.5.1/24"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "[Interface]") {
		t.Fatalf("expected interface section, got:\n%s", out)
	}
}

func TestIcfgBuildWithRoleMode_GeneratorBranchNoPeers(t *testing.T) {
	g := icfgGateway()
	// Role+Mode set with no peers drives generateConfigWithGenerator without
	// touching g.dbManager (the DB access is gated behind len(req.Peers) > 0).
	out, err := g.buildWireGuardConfigWithRoleMode(context.Background(), InterfaceCreateRequest{
		InterfaceName: "wg2",
		InterfaceRole: "server",
		InterfaceMode: "server",
		ListenPort:    51823,
		Address:       []string{"10.7.7.1/24"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "[Interface]") {
		t.Fatalf("expected interface section, got:\n%s", out)
	}
	if !strings.Contains(out, "10.7.7.1/24") {
		t.Errorf("expected address in generated config, got:\n%s", out)
	}
}

func TestIcfgBuildWithRoleMode_GeneratorBranchWithNATConfig(t *testing.T) {
	g := icfgGateway()
	// Explicit NATConfig exercises the non-auto branch of generateConfigWithGenerator.
	out, err := g.buildWireGuardConfigWithRoleMode(context.Background(), InterfaceCreateRequest{
		InterfaceName: "wg3",
		InterfaceRole: "server",
		InterfaceMode: "server",
		ListenPort:    51824,
		Address:       []string{"10.8.8.1/24", "fd00::1/64"},
		NATConfig: &NATConfigRequest{
			ExternalInterface: "eth0",
			EnableIPv4NAT:     true,
			EnableIPv6NAT:     true,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "[Interface]") {
		t.Fatalf("expected interface section, got:\n%s", out)
	}
}

// --- getExternalInterfaceForAgent -------------------------------------------

func TestIcfgGetExternalInterfaceForAgent_NonEmpty(t *testing.T) {
	g := icfgGateway()
	// Reads /proc/net/route locally; on failure returns the "eth0" default.
	// Either way the result must be a non-empty interface name.
	got := g.getExternalInterfaceForAgent("agent-xyz")
	if got == "" {
		t.Fatalf("expected a non-empty external interface name")
	}
}
