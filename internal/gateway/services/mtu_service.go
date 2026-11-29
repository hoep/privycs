package services

// MTU recommendation domain logic, extracted from cmd/gateway's
// mtu_fragmentation_api.go. Pure functions (no dependencies) so they are
// trivially unit-testable and reusable by the several handlers that compute a
// recommended client MTU.

// RecommendedMTU returns the recommended client MTU for an interface role,
// assuming the WireGuard protocol (the common default).
func RecommendedMTU(interfaceRole string) int {
	return RecommendedMTUForProtocol(interfaceRole, "wireguard")
}

// RecommendedMTUForProtocol returns the recommended client MTU based on the
// interface role and VPN protocol. Overlay clients carry double encapsulation
// (the outer VPN protocol plus an inner WireGuard exit tunnel), so they need a
// lower MTU than single-encapsulation roles.
func RecommendedMTUForProtocol(interfaceRole, protocol string) int {
	if interfaceRole != "overlay_clients" {
		// Single encapsulation -- protocol default.
		switch protocol {
		case "openvpn":
			return 1420 // 1500 - ~80 OpenVPN/TLS overhead
		default:
			return 1420 // 1500 - ~80 WireGuard/IPSec overhead
		}
	}

	// Overlay clients: double encapsulation (client protocol + WireGuard exit
	// tunnel). Inner WireGuard exit tunnel overhead: 60 bytes.
	switch protocol {
	case "openvpn":
		// Ethernet(1500) - WG exit(60) - OpenVPN+TLS(~80) - headroom(40) = 1320
		return 1320
	case "ipsec":
		// Ethernet(1500) - WG exit(60) - ESP+IKE(~80) - headroom(40) = 1320
		return 1320
	default:
		// WireGuard and AmneziaWG: 1280, the IPv6 minimum. The arithmetic
		// 1500 - 60 (client WG) - 60 (exit WG) - 40 headroom gives 1340, but
		// that assumes the client's own line carries 1500 bytes. Home lines
		// with PPPoE, DS-Lite or a provider tunnel often carry only ~1400;
		// measured on one such line, inner packets above 1340 bytes were
		// dropped without an ICMP error, so 1340 left no margin and large
		// downloads (video, QUIC) stalled. 1280 leaves 60 bytes for that.
		return 1280
	}
}
