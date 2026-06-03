package main

// Coverage tests for wireguard_integration.go (Phase F-155).
//
// Covers:
//   NewWireGuardIntegration -- constructor
//   formatClientConfig       -- pure .conf-string builder
//
// formatClientConfig is the pure half of GenerateClientConfig: it
// takes a fully-resolved WireGuardClientConfig + user metadata and
// emits the `.conf` file body. Pin the produced shape densely
// because clients consume the result verbatim; a renamed key or
// dropped section silently breaks every newly-issued client.

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// ============================================================================
// NewWireGuardIntegration
// ============================================================================

func TestNewWireGuardIntegration_WiresDependencies(t *testing.T) {
	t.Parallel()
	pr := &repository.VPNPeersRepository{}
	nar := &NetworkAccessRepository{}
	fs := &FirewallService{}

	wgi := NewWireGuardIntegration(pr, nar, fs)
	if wgi == nil {
		t.Fatal("integration must not be nil")
	}
	if wgi.peersRepo != pr {
		t.Error("peersRepo dependency lost")
	}
	if wgi.networkAccessRepo != nar {
		t.Error("networkAccessRepo dependency lost")
	}
	if wgi.firewallService != fs {
		t.Error("firewallService dependency lost")
	}
}

// ============================================================================
// formatClientConfig
// ============================================================================

// CONTRACT PIN: every WireGuard .conf MUST start with the
// [Interface] section and contain a [Peer] section. The official
// wg-quick tool rejects configs missing either; a future refactor
// that omitted one would silently break every client.
func TestFormatClientConfig_HasInterfaceAndPeerSections(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	got := w.formatClientConfig("u-1", "user@example.com", WireGuardClientConfig{
		PrivateKeyPlaceholder: "<KEY>",
		Address:               "10.0.0.42",
		DNS:                   "10.0.0.1",
		ServerPublicKey:       "SERVERPUB",
		ServerEndpoint:        "vpn.example.com:51820",
		AllowedIPs:            []string{"10.0.0.0/24"},
		PersistentKeepalive:   25,
	})

	if !strings.HasPrefix(got, "[Interface]\n") {
		t.Error("config MUST start with [Interface]")
	}
	if !strings.Contains(got, "\n[Peer]\n") {
		t.Error("config MUST contain a [Peer] section")
	}
}

// CONTRACT PIN: user email surfaces as a `# User:` header comment
// for operator visibility. The format itself doesn't depend on the
// comment, but admins use it to disambiguate downloaded .conf files
// after the fact.
func TestFormatClientConfig_HeaderCommentsIncludeUserMetadata(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	got := w.formatClientConfig("user-42", "alice@example.com",
		WireGuardClientConfig{Address: "10.0.0.42"})

	if !strings.Contains(got, "# User: alice@example.com") {
		t.Error("email header missing")
	}
	if !strings.Contains(got, "# User ID: user-42") {
		t.Error("user ID header missing")
	}
	if !strings.Contains(got, "# Allocated IP: 10.0.0.42") {
		t.Error("allocated IP header missing")
	}
}

// CONTRACT PIN: Address field MUST emit `<addr>/32` regardless of
// what the caller supplied. WireGuard's interface address takes a
// CIDR; without the /32 mask, wg-quick rejects the config.
func TestFormatClientConfig_AddressGetsSlash32Mask(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	got := w.formatClientConfig("u", "u@e", WireGuardClientConfig{Address: "10.0.0.42"})

	if !strings.Contains(got, "Address = 10.0.0.42/32") {
		t.Errorf("Address line missing /32 mask: %s", got)
	}
}

// CONTRACT PIN: when AllowedIPs is empty, the renderer defaults to
// 0.0.0.0/0 (full tunnel). Otherwise the issued .conf would have
// no peer routes and the tunnel would be effectively dead.
func TestFormatClientConfig_EmptyAllowedIPsFallsBackToFullTunnel(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	got := w.formatClientConfig("u", "u@e", WireGuardClientConfig{
		AllowedIPs: nil,
	})
	if !strings.Contains(got, "AllowedIPs = 0.0.0.0/0") {
		t.Errorf("empty AllowedIPs must default to full-tunnel, got %s", got)
	}
}

func TestFormatClientConfig_AllowedIPsCommaSeparated(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	got := w.formatClientConfig("u", "u@e", WireGuardClientConfig{
		AllowedIPs: []string{"10.0.0.0/24", "192.168.1.0/24"},
	})
	if !strings.Contains(got, "AllowedIPs = 10.0.0.0/24, 192.168.1.0/24") {
		t.Errorf("AllowedIPs not joined correctly, got %s", got)
	}
}

// CONTRACT PIN: PersistentKeepalive=0 MUST NOT emit the line at all
// (its absence is the WireGuard "disable" signal). Emitting
// "PersistentKeepalive = 0" would be a syntax error in some
// client tools.
func TestFormatClientConfig_ZeroKeepaliveOmitted(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	got := w.formatClientConfig("u", "u@e", WireGuardClientConfig{
		PersistentKeepalive: 0,
	})
	if strings.Contains(got, "PersistentKeepalive") {
		t.Errorf("zero keepalive must NOT emit the line, got %s", got)
	}
}

func TestFormatClientConfig_NonZeroKeepaliveEmitted(t *testing.T) {
	t.Parallel()
	w := &WireGuardIntegration{}
	got := w.formatClientConfig("u", "u@e", WireGuardClientConfig{
		PersistentKeepalive: 25,
	})
	if !strings.Contains(got, "PersistentKeepalive = 25") {
		t.Errorf("non-zero keepalive must emit the line, got %s", got)
	}
}
