package main

import (
	"strings"
)

// ComputeWGClientAllowedIPsBase returns the [Peer] AllowedIPs string that
// the WireGuard *client* config would carry, based on peer + interface
// metadata. It mirrors the runtime logic in wireguard_client_config.go's
// download-config handler so that the same computation can be surfaced in
// peer-list / peer-detail API responses without having to download the
// full .conf for each peer.
//
// What it does NOT do:
//   - Subtract excluded networks (peer_bypass_networks). Callers that need
//     the exact final value should call applyExcludedNetworksToAllowedIPs
//     on the returned string with the peer's excluded list.
//
// Inputs:
//   - peerType:           wireguard_peers.peer_type ("router", "client",
//     "overlay_clients", "mobile", "server", "standard", ...). Only "router"
//     gets the network-fallback path; all others get the full-tunnel /
//     split-tunnel branch.
//   - isOverlayClient:    interface_role == "overlay_clients". Distinct
//     from peerType because the role lives on the parent interface, not
//     on the peer row.
//   - serverNetworks:     wireguard_peers.server_networks (comma-separated
//     CIDRs). When non-empty: split-tunnel — these are the AllowedIPs.
//     When empty: full-tunnel default ("0.0.0.0/0, ::/0").
//   - interfaceAddress:   wireguard_interfaces.address. Only used as the
//     router-peer fallback when server_networks is empty (e.g. a routing
//     peer in a fresh interface that has no explicit networks list).
//
// Output: comma-separated AllowedIPs string ready for the [Peer] block of
// the client .conf. Always includes "::/0" for non-router peers as the
// fail-closed v6 leak prevention default introduced in v0.8.1.185 — even
// when the tunnel itself carries no IPv6, the route-claim prevents native-
// interface leak by black-holing v6 instead of letting it bypass the VPN.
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
