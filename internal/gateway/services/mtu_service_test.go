package services

import "testing"

func TestRecommendedMTUForProtocol(t *testing.T) {
	cases := []struct {
		role     string
		protocol string
		want     int
	}{
		// Single encapsulation (any non-overlay role) -> protocol default 1420.
		{"server", "wireguard", 1420},
		{"server", "openvpn", 1420},
		{"server", "ipsec", 1420},
		{"routing", "wireguard", 1420},
		{"", "wireguard", 1420},
		// Overlay clients: double encapsulation -> lower MTU.
		{"overlay_clients", "openvpn", 1320},
		{"overlay_clients", "ipsec", 1320},
		{"overlay_clients", "wireguard", 1280}, // WG-over-WG, margin for client lines below 1500
		{"overlay_clients", "", 1280},          // default branch
	}
	for _, c := range cases {
		t.Run(c.role+"/"+c.protocol, func(t *testing.T) {
			if got := RecommendedMTUForProtocol(c.role, c.protocol); got != c.want {
				t.Errorf("RecommendedMTUForProtocol(%q,%q) = %d, want %d", c.role, c.protocol, got, c.want)
			}
		})
	}
}

func TestRecommendedMTU_DefaultsToWireGuard(t *testing.T) {
	if got := RecommendedMTU("server"); got != 1420 {
		t.Errorf("RecommendedMTU(server) = %d, want 1420", got)
	}
	// Must match the wireguard branch of RecommendedMTUForProtocol.
	if RecommendedMTU("overlay_clients") != RecommendedMTUForProtocol("overlay_clients", "wireguard") {
		t.Error("RecommendedMTU should equal the wireguard-protocol result")
	}
	if got := RecommendedMTU("overlay_clients"); got != 1280 {
		t.Errorf("RecommendedMTU(overlay_clients) = %d, want 1280", got)
	}
}
