package services

import (
	"strings"
	"testing"
)

// Contract-pin tests relocated from cmd/gateway's wireguard_integration_test.go
// (formatClientConfig -> BuildWireGuardClientConfig). Clients consume the .conf
// verbatim; a renamed key or dropped section silently breaks every newly-issued
// client. The timestamp is now an explicit arg.

const wgTestStamp = "2026-01-01T00:00:00Z"

// CONTRACT PIN: every WireGuard .conf MUST start with [Interface] and contain a
// [Peer] section -- wg-quick rejects configs missing either.
func TestBuildWireGuardClientConfig_HasInterfaceAndPeerSections(t *testing.T) {
	got := BuildWireGuardClientConfig("u-1", "user@example.com", wgTestStamp, WireGuardClientConfig{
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

// CONTRACT PIN: user email + id + allocated IP surface as # header comments.
func TestBuildWireGuardClientConfig_HeaderCommentsIncludeUserMetadata(t *testing.T) {
	got := BuildWireGuardClientConfig("user-42", "alice@example.com", wgTestStamp,
		WireGuardClientConfig{Address: "10.0.0.42"})
	for _, want := range []string{"# User: alice@example.com", "# User ID: user-42", "# Allocated IP: 10.0.0.42", "# Generated: " + wgTestStamp} {
		if !strings.Contains(got, want) {
			t.Errorf("missing header %q", want)
		}
	}
}

// CONTRACT PIN: Address MUST emit `<addr>/32` regardless of caller input.
func TestBuildWireGuardClientConfig_AddressGetsSlash32Mask(t *testing.T) {
	got := BuildWireGuardClientConfig("u", "u@e", wgTestStamp, WireGuardClientConfig{Address: "10.0.0.42"})
	if !strings.Contains(got, "Address = 10.0.0.42/32") {
		t.Errorf("Address line missing /32 mask: %s", got)
	}
}

// CONTRACT PIN: empty AllowedIPs default to 0.0.0.0/0 (full tunnel).
func TestBuildWireGuardClientConfig_EmptyAllowedIPsFallsBackToFullTunnel(t *testing.T) {
	got := BuildWireGuardClientConfig("u", "u@e", wgTestStamp, WireGuardClientConfig{AllowedIPs: nil})
	if !strings.Contains(got, "AllowedIPs = 0.0.0.0/0") {
		t.Errorf("empty AllowedIPs must default to full-tunnel, got %s", got)
	}
}

func TestBuildWireGuardClientConfig_AllowedIPsCommaSeparated(t *testing.T) {
	got := BuildWireGuardClientConfig("u", "u@e", wgTestStamp, WireGuardClientConfig{
		AllowedIPs: []string{"10.0.0.0/24", "192.168.1.0/24"},
	})
	if !strings.Contains(got, "AllowedIPs = 10.0.0.0/24, 192.168.1.0/24") {
		t.Errorf("AllowedIPs not joined correctly, got %s", got)
	}
}

// CONTRACT PIN: PersistentKeepalive=0 MUST NOT emit the line (absence = disable).
func TestBuildWireGuardClientConfig_ZeroKeepaliveOmitted(t *testing.T) {
	got := BuildWireGuardClientConfig("u", "u@e", wgTestStamp, WireGuardClientConfig{PersistentKeepalive: 0})
	if strings.Contains(got, "PersistentKeepalive") {
		t.Errorf("zero keepalive must NOT emit the line, got %s", got)
	}
}

func TestBuildWireGuardClientConfig_NonZeroKeepaliveEmitted(t *testing.T) {
	got := BuildWireGuardClientConfig("u", "u@e", wgTestStamp, WireGuardClientConfig{PersistentKeepalive: 25})
	if !strings.Contains(got, "PersistentKeepalive = 25") {
		t.Errorf("non-zero keepalive must emit the line, got %s", got)
	}
}
