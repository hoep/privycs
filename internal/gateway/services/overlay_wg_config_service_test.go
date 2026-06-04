package services

import (
	"strings"
	"testing"
)

// Golden-output test for the extracted overlay-peer WG assembly. The cmd/gateway
// adapter (generateConfigContent) keeps its own characterization suite; this
// pins the assembly at the services level.

func fullOverlayParams() OverlayPeerWGParams {
	return OverlayPeerWGParams{
		PeerID:         7,
		CountryCode:    "DE",
		Namespace:      "ns-overlay-peer7",
		PrivateKey:     "PRIVKEY==",
		PeerVPNAddress: "10.9.0.7/32",
		DNS:            "10.9.0.1",
		MTU:            1340,
		PeerPublicKey:  "PUBKEY==",
		PeerEndpoint:   "vpn.example.com:51820",
		PeerAllowedIPs: "0.0.0.0/0, ::/0",
		PeerKeepalive:  25,
	}
}

func TestBuildOverlayPeerWGConfig_Golden(t *testing.T) {
	want := "[Interface]\n" +
		"# Overlay Peer 7 (DE)\n" +
		"# Namespace: ns-overlay-peer7\n" +
		"PrivateKey = PRIVKEY==\n" +
		"Address = 10.9.0.7/32\n" +
		"DNS = 10.9.0.1\n" +
		"MTU = 1340\n" +
		"Table = off\n" +
		"# WARNING: Only use inside namespace ns-overlay-peer7!\n" +
		"PostUp = ip route replace default dev ovpeer7\n" +
		"PostUp = ip -6 route replace default dev ovpeer7 2>/dev/null || true\n" +
		"PreDown = ip route del default dev ovpeer7 2>/dev/null || true\n" +
		"PreDown = ip -6 route del default dev ovpeer7 2>/dev/null || true\n" +
		"\n" +
		"[Peer]\n" +
		"# Endpoint: vpn.example.com:51820\n" +
		"PublicKey = PUBKEY==\n" +
		"Endpoint = vpn.example.com:51820\n" +
		"AllowedIPs = 0.0.0.0/0, ::/0\n" +
		"PersistentKeepalive = 25\n"
	if got := BuildOverlayPeerWGConfig(fullOverlayParams()); got != want {
		t.Errorf("golden mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

// CONTRACT PINS: optional fields are omitted when empty/zero, and the
// interface-name + Table=off + namespace-warning invariants hold.
func TestBuildOverlayPeerWGConfig_OptionalOmissions(t *testing.T) {
	p := fullOverlayParams()
	p.DNS = ""
	p.MTU = 0
	p.PeerEndpoint = ""
	p.PeerKeepalive = 0
	got := BuildOverlayPeerWGConfig(p)

	for _, absent := range []string{"DNS = ", "MTU = ", "Endpoint = ", "PersistentKeepalive = "} {
		if strings.Contains(got, absent) {
			t.Errorf("expected %q to be omitted, got:\n%s", absent, got)
		}
	}
	// Always-present invariants.
	for _, present := range []string{"Table = off\n", "ovpeer7", "# WARNING: Only use inside namespace ns-overlay-peer7!"} {
		if !strings.Contains(got, present) {
			t.Errorf("expected %q present, got:\n%s", present, got)
		}
	}
	// The "# Endpoint:" comment line is ALWAYS written (only the Endpoint=
	// directive is conditional) -- pin that distinction.
	if !strings.Contains(got, "# Endpoint: \n") {
		t.Errorf("the '# Endpoint:' comment must always be present (empty here)")
	}
}
