package services

import (
	"fmt"
	"strings"
)

// Overlay-peer WireGuard config assembly, extracted from cmd/gateway's
// overlay_wireguard_config_generator.go (generateConfigContent). PURE string
// assembly: it renders the per-peer .conf TEXT only. The load-bearing namespace
// setup (creating ns-overlay-peerXXX, applying the config inside it) stays in
// the agent/apply path -- this function never touches it; it just produces the
// bytes that path writes.

// OverlayPeerWGParams is the flat, primitive input for BuildOverlayPeerWGConfig
// (the subset of cmd/gateway's PeerConfig that the assembly reads).
type OverlayPeerWGParams struct {
	PeerID         int
	CountryCode    string
	Namespace      string
	PrivateKey     string
	PeerVPNAddress string // VPN IP assigned by the provider (preferred over Address)
	DNS            string
	MTU            int
	PeerPublicKey  string
	PeerEndpoint   string
	PeerAllowedIPs string
	PeerKeepalive  int
}

// BuildOverlayPeerWGConfig renders the WireGuard .conf for an overlay peer.
// The config is designed for use INSIDE the peer's network namespace only
// (Table = off + default-route PostUp/PreDown); running it on the host would
// break connectivity. Optional fields (DNS, MTU, Endpoint, PersistentKeepalive)
// are omitted when empty/zero.
func BuildOverlayPeerWGConfig(config OverlayPeerWGParams) string {
	var sb strings.Builder

	// [Interface] section
	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("# Overlay Peer %d (%s)\n", config.PeerID, config.CountryCode))
	sb.WriteString(fmt.Sprintf("# Namespace: %s\n", config.Namespace))
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", config.PrivateKey))
	// Use PeerVPNAddress (from provider .conf) - this is the VPN IP assigned by the provider
	sb.WriteString(fmt.Sprintf("Address = %s\n", config.PeerVPNAddress))

	if config.DNS != "" {
		sb.WriteString(fmt.Sprintf("DNS = %s\n", config.DNS))
	}

	if config.MTU > 0 {
		sb.WriteString(fmt.Sprintf("MTU = %d\n", config.MTU))
	}

	// Disable wg-quick's automatic routing table management (avoids iptables-restore dependency)
	sb.WriteString("Table = off\n")

	// Interface name for PostUp/PreDown
	interfaceName := fmt.Sprintf("ovpeer%d", config.PeerID)

	// WARNING: This config is designed for use INSIDE namespace only!
	// Running on host will break internet. Use: ip netns exec ns-overlay-peerXXX wg-quick up/down
	sb.WriteString(fmt.Sprintf("# WARNING: Only use inside namespace %s!\n", config.Namespace))

	// PostUp: Add default routes through WireGuard
	sb.WriteString(fmt.Sprintf("PostUp = ip route replace default dev %s\n", interfaceName))
	sb.WriteString(fmt.Sprintf("PostUp = ip -6 route replace default dev %s 2>/dev/null || true\n", interfaceName))

	// PreDown: Remove routes
	sb.WriteString(fmt.Sprintf("PreDown = ip route del default dev %s 2>/dev/null || true\n", interfaceName))
	sb.WriteString(fmt.Sprintf("PreDown = ip -6 route del default dev %s 2>/dev/null || true\n", interfaceName))

	sb.WriteString("\n")

	// [Peer] section
	sb.WriteString("[Peer]\n")
	sb.WriteString(fmt.Sprintf("# Endpoint: %s\n", config.PeerEndpoint))
	sb.WriteString(fmt.Sprintf("PublicKey = %s\n", config.PeerPublicKey))

	if config.PeerEndpoint != "" {
		sb.WriteString(fmt.Sprintf("Endpoint = %s\n", config.PeerEndpoint))
	}

	sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", config.PeerAllowedIPs))

	if config.PeerKeepalive > 0 {
		sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", config.PeerKeepalive))
	}

	return sb.String()
}
