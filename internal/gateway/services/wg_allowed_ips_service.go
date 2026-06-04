package services

import "strings"

// WireGuard client AllowedIPs computation, extracted from cmd/gateway's
// wireguard_allowed_ips_helper.go. Pure (strings only) so the peer-type /
// tunnel-mode branching is unit-tested and reusable by the peer-list,
// peer-detail and download-config paths without touching the apply/namespace
// machinery.

// ComputeWGClientAllowedIPsBase returns the [Peer] AllowedIPs string that the
// WireGuard *client* config would carry, based on peer + interface metadata.
//
// What it does NOT do:
//   - Subtract excluded networks (peer_bypass_networks). Callers that need the
//     exact final value should call ApplyExcludedNetworksToAllowedIPs on the
//     returned string with the peer's excluded list.
//
// Inputs:
//   - peerType:         wireguard_peers.peer_type. Only "router" gets the
//     network-fallback path; all others get the full/split-tunnel branch.
//   - isOverlayClient:  interface_role == "overlay_clients" (lives on the
//     parent interface, not the peer row).
//   - serverNetworks:   wireguard_peers.server_networks (comma-separated CIDRs).
//     Non-empty => split-tunnel (these are the AllowedIPs); empty => full-tunnel
//     default ("0.0.0.0/0, ::/0").
//   - interfaceAddress: wireguard_interfaces.address, used only as the router-
//     peer fallback when server_networks is empty.
//
// Output always includes "::/0" for non-router peers as the fail-closed v6
// leak-prevention default (v0.8.1.185): even when the tunnel carries no IPv6,
// the route-claim black-holes v6 instead of letting it bypass the VPN.
func ComputeWGClientAllowedIPsBase(peerType string, isOverlayClient bool, serverNetworks, interfaceAddress string) string {
	var allowedIPs string

	if peerType == "router" {
		if serverNetworks != "" {
			allowedIPs = serverNetworks
		} else if interfaceAddress != "" {
			parts := strings.Split(interfaceAddress, ",")
			if len(parts) > 0 {
				allowedIPs = strings.TrimSpace(parts[0])
			}
		}
		return allowedIPs
	}

	if isOverlayClient {
		if serverNetworks != "" {
			allowedIPs = serverNetworks
		} else {
			allowedIPs = "0.0.0.0/0, ::/0"
		}
	} else {
		if serverNetworks != "" {
			allowedIPs = serverNetworks
		} else {
			allowedIPs = "0.0.0.0/0, ::/0"
		}
	}

	if !strings.Contains(allowedIPs, "::/0") {
		if allowedIPs == "" {
			allowedIPs = "::/0"
		} else {
			allowedIPs = allowedIPs + ", ::/0"
		}
	}

	return allowedIPs
}
