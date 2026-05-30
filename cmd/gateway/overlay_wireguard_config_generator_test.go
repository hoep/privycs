package main

// Coverage tests for overlay_wireguard_config_generator.go
// (Phase F-163).
//
// Covers the pure generateConfigContent builder. The other
// methods on WireGuardConfigGenerator either hit the DB
// (GenerateConfigForPeer / ValidateConfig / GenerateAllConfigs)
// or write to disk (writeConfigFile / DeleteConfigForPeer /
// ListConfigFiles); covered by integration tests.

import (
	"strings"
	"testing"
)

// minimalPeerConfig returns a PeerConfig with the smallest non-trivial
// set of fields that the generator emits unconditionally.
func minimalPeerConfig() *PeerConfig {
	return &PeerConfig{
		PeerID:         42,
		PeerVPNAddress: "10.0.0.2/24",
		PrivateKey:     "PRIVKEY",
		PeerPublicKey:  "PUBKEY",
		PeerAllowedIPs: "0.0.0.0/0,::/0",
		Namespace:      "ns-overlay-peer42",
		CountryCode:    "DE",
	}
}

// CONTRACT PIN: the namespace warning comment is the only safety
// net telling operators NOT to load this config on the host. Drop
// the comment and a careless `wg-quick up` on the host would route
// the gateway's main traffic through the overlay peer.
func TestGenerateConfigContent_NamespaceWarningPresent(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	got := g.generateConfigContent(minimalPeerConfig())
	if !strings.Contains(got, "Only use inside namespace") {
		t.Errorf("namespace warning missing, got:\n%s", got)
	}
}

// CONTRACT PIN: `Table = off` MUST be present in every generated
// config. Without it, wg-quick tries to manage routes which
// requires iptables-restore on the host; the namespace wouldn't
// have iptables-restore installed.
func TestGenerateConfigContent_TableOff(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	got := g.generateConfigContent(minimalPeerConfig())
	if !strings.Contains(got, "Table = off") {
		t.Errorf("'Table = off' missing, got:\n%s", got)
	}
}

// CONTRACT PIN: the interface name is `ovpeer<peerID>`. This naming
// is read by ip-rule code elsewhere to look up the peer's namespace
// routing table; a rename here would silently break per-peer
// routing setup.
func TestGenerateConfigContent_InterfaceNameByPeerID(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	got := g.generateConfigContent(minimalPeerConfig())
	if !strings.Contains(got, "dev ovpeer42") {
		t.Errorf("interface name 'ovpeer42' missing, got:\n%s", got)
	}
}

// CONTRACT PIN: empty DNS field MUST NOT emit the `DNS =` line.
// Otherwise wg-quick interprets an empty DNS as a hard-error.
func TestGenerateConfigContent_EmptyDNSOmitted(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	pc := minimalPeerConfig()
	pc.DNS = ""
	got := g.generateConfigContent(pc)
	if strings.Contains(got, "DNS =") {
		t.Errorf("empty DNS should NOT emit the line, got:\n%s", got)
	}
}

func TestGenerateConfigContent_DNSEmittedWhenSet(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	pc := minimalPeerConfig()
	pc.DNS = "1.1.1.1, 8.8.8.8"
	got := g.generateConfigContent(pc)
	if !strings.Contains(got, "DNS = 1.1.1.1, 8.8.8.8") {
		t.Errorf("DNS line not emitted, got:\n%s", got)
	}
}

// CONTRACT PIN: zero or negative MTU MUST NOT emit the `MTU =` line.
// A 0 MTU would cause kernel-level rejection of the interface.
func TestGenerateConfigContent_ZeroMTUOmitted(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	pc := minimalPeerConfig()
	pc.MTU = 0
	got := g.generateConfigContent(pc)
	if strings.Contains(got, "MTU =") {
		t.Errorf("zero MTU should NOT emit the line, got:\n%s", got)
	}
}

func TestGenerateConfigContent_NonZeroMTUEmitted(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	pc := minimalPeerConfig()
	pc.MTU = 1420
	got := g.generateConfigContent(pc)
	if !strings.Contains(got, "MTU = 1420") {
		t.Errorf("MTU line not emitted, got:\n%s", got)
	}
}

// CONTRACT PIN: the [Interface] and [Peer] sections must appear in
// order. wg-quick parses sequentially; reversing would change
// which section the fields apply to.
func TestGenerateConfigContent_InterfaceBeforePeer(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	got := g.generateConfigContent(minimalPeerConfig())
	idxI := strings.Index(got, "[Interface]")
	idxP := strings.Index(got, "[Peer]")
	if idxI < 0 || idxP < 0 || idxI > idxP {
		t.Errorf("[Interface] must precede [Peer], got positions: I=%d P=%d", idxI, idxP)
	}
}

// CONTRACT PIN: zero PeerKeepalive must omit the line. Setting
// PersistentKeepalive = 0 explicitly is invalid in wg-quick.
func TestGenerateConfigContent_ZeroKeepaliveOmitted(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	pc := minimalPeerConfig()
	pc.PeerKeepalive = 0
	got := g.generateConfigContent(pc)
	if strings.Contains(got, "PersistentKeepalive") {
		t.Errorf("zero keepalive should NOT emit the line, got:\n%s", got)
	}
}

func TestGenerateConfigContent_NonZeroKeepaliveEmitted(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	pc := minimalPeerConfig()
	pc.PeerKeepalive = 25
	got := g.generateConfigContent(pc)
	if !strings.Contains(got, "PersistentKeepalive = 25") {
		t.Errorf("keepalive line missing, got:\n%s", got)
	}
}

// CONTRACT PIN: empty PeerEndpoint must omit the Endpoint line
// (wg-quick rejects empty values). The Endpoint comment still
// appears (helpful for operators reading the file), but the
// configuration line itself MUST be skipped.
func TestGenerateConfigContent_EmptyEndpointOmitted(t *testing.T) {
	t.Parallel()
	g := &WireGuardConfigGenerator{}
	pc := minimalPeerConfig()
	pc.PeerEndpoint = ""
	got := g.generateConfigContent(pc)
	if strings.Contains(got, "\nEndpoint = ") {
		t.Errorf("empty endpoint should NOT emit Endpoint= line, got:\n%s", got)
	}
}
