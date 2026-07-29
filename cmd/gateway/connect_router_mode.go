package main

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// CONNECT ROUTER MODE
// ============================================================================
// Router mode lets a privycs-connect client act as a route-only VPN router for
// a downstream LAN: devices that cannot run a client themselves (e.g. an IP
// camera behind a Raspberry Pi) become reachable over the overlay without
// double-NAT. Shared by the v1 (HandleConnectEnroll) and v2 (HandleConnectEnrollV2)
// enrollment handlers so both paths behave identically.
//
// Server side (here):
//   - the advertised downstream subnet(s) are added to the peer's server-side
//     AllowedIPs, so WireGuard crypto-routing sends that subnet's traffic to
//     this peer;
//   - the peer is marked user_id='system' so the agent's PRIVYCS-ACCESS ACL
//     treats it as an infrastructure peer (see buildAccessRuleLines).
// Client side is driven by the ConnectRouterConfig returned to the client.

// connectRouterSystemUserID is the built-in owner assigned to router peers so the
// network-access ACL grants them their advertised subnet, mirroring s2s peers.
const connectRouterSystemUserID = "system"

// routerModeServerAllowedIPs returns the server-side peer AllowedIPs for an
// enrollment: the tunnel address(es) plus, in router mode, every advertised
// downstream subnet. For a non-router token it returns tunnelAllowedIPs
// unchanged, so existing enrollments are byte-identical.
func routerModeServerAllowedIPs(tunnelAllowedIPs string, token *ConnectEnrollmentToken) string {
	if !token.RouterMode {
		return tunnelAllowedIPs
	}
	routes := normalizeCIDRList(token.AdvertisedRoutes)
	if routes == "" {
		return tunnelAllowedIPs
	}
	return tunnelAllowedIPs + ", " + routes
}

// finalizeRouterModePeer marks a freshly-enrolled peer as a route-only router:
// it stores the advertised subnets in peer_networks, sets user_id='system', and
// auto-provisions the network-access grant so the advertised LAN is reachable by
// VPN clients out of the box. No-op for non-router tokens. Every step is
// best-effort logged, not fatal -- the peer row and crypto-routing already exist.
func (g *Gateway) finalizeRouterModePeer(ctx context.Context, peerID int, token *ConnectEnrollmentToken) {
	if !token.RouterMode {
		return
	}
	routes := normalizeCIDRList(token.AdvertisedRoutes)
	if err := repository.NewConnectEnrollmentSQL(g.dbManager.GetDB()).
		SetPeerRouterMode(ctx, peerID, routes, connectRouterSystemUserID); err != nil {
		logger.Warning("Connect router-mode: failed to mark peer %d as router (peer usable, ACL grant may be needed): %v", peerID, err)
	} else {
		logger.Info("Connect router-mode: peer %d advertises %s (user_id=%s)", peerID, routes, connectRouterSystemUserID)
	}

	g.ensureRouterSubnetAccess(ctx, token)
}

// ensureRouterSubnetAccess makes each advertised subnet reachable by VPN clients:
// it registers the subnet as a network (if not already present) and grants
// all-users full access (if not already granted). The router peer holds
// user_id='system' so its own return traffic passes the ACL; this grant is the
// other half -- it lets requesting clients' PRIVYCS-ACCESS rules ACCEPT traffic
// TO the advertised LAN (the chain is default-deny per client). Idempotent and
// best-effort: existing networks/grants are reused, failures are logged only.
func (g *Gateway) ensureRouterSubnetAccess(ctx context.Context, token *ConnectEnrollmentToken) {
	subnets := splitCIDRSlice(token.AdvertisedRoutes)
	if len(subnets) == 0 {
		return
	}

	acRepo := NewAccessControlRepository(g.dbManager.GetDB())
	routingRepo := &RoutingRepository{connectionPool: g.connectionPool}

	existingNets, _ := acRepo.ListNetworks(ctx)
	existingGrants, _ := acRepo.ListAllAccessGrants(ctx)

	for _, cidr := range subnets {
		netID := findNetworkIDByCIDR(existingNets, cidr)
		if netID == "" {
			n := &Network{
				NetworkName: "Router LAN " + cidr,
				NetworkCIDR: cidr,
				NetworkType: "remote_office",
			}
			desc := "Auto-created for connect router token " + token.Label
			n.Description = &desc
			if err := routingRepo.CreateNetwork(ctx, n); err != nil {
				logger.Warning("Connect router-mode: failed to register network %s: %v", cidr, err)
				continue
			}
			netID = n.ID.String()
		}

		if hasAllUsersGrant(existingGrants, netID) {
			logger.Info("Connect router-mode: all-users access to %s already granted", cidr)
			continue
		}

		if _, err := acRepo.GrantAccess(ctx, &GrantAccessRequest{
			AppliesToAllUsers: true,
			NetworkID:         &netID,
			AccessType:        "full",
		}); err != nil {
			logger.Warning("Connect router-mode: failed to grant all-users access to %s: %v", cidr, err)
			continue
		}
		logger.Info("Connect router-mode: granted all-users full access to advertised LAN %s", cidr)
	}
}

// splitCIDRSlice returns the canonical (masked) CIDRs of a comma-separated list.
func splitCIDRSlice(list string) []string {
	var out []string
	for _, p := range strings.Split(list, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, ipnet, err := net.ParseCIDR(p); err == nil {
			out = append(out, ipnet.String())
		}
	}
	return out
}

// findNetworkIDByCIDR returns the id of an existing network whose canonical CIDR
// matches, or "" if none. The stored CIDR is canonicalized for comparison so
// "192.168.1.5/24" and "192.168.1.0/24" match the same network.
func findNetworkIDByCIDR(networks []map[string]interface{}, cidr string) string {
	for _, n := range networks {
		stored, _ := n["network_cidr"].(string)
		if _, ipnet, err := net.ParseCIDR(strings.TrimSpace(stored)); err == nil && ipnet.String() == cidr {
			if id, ok := n["id"].(string); ok {
				return id
			}
		}
	}
	return ""
}

// hasAllUsersGrant reports whether an active all-users grant to the given network
// already exists, so re-enrolling the same subnet does not stack duplicate grants.
func hasAllUsersGrant(grants []AccessGrant, netID string) bool {
	for _, gr := range grants {
		if gr.AppliesToAllUsers && gr.IsActive && gr.NetworkID != nil && *gr.NetworkID == netID {
			return true
		}
	}
	return false
}

// routerModeClientConfig builds the client-facing router block and the client-side
// Peer.AllowedIPs for an enrollment. A router client routes the interface's VPN
// subnet(s) back into the tunnel (so replies from the LAN reach the VPN clients)
// and does NOT full-tunnel. For a non-router token it returns
// (fallbackClientAllowedIPs, nil), leaving existing behavior unchanged.
func routerModeClientConfig(token *ConnectEnrollmentToken, interfaceAddress, fallbackClientAllowedIPs string) (string, *ConnectRouterConfig) {
	if !token.RouterMode {
		return fallbackClientAllowedIPs, nil
	}
	returnRoutes := deriveInterfaceSubnets(interfaceAddress)
	clientAllowedIPs := returnRoutes
	if clientAllowedIPs == "" {
		// Interface address unparseable: fall back so the client still connects.
		clientAllowedIPs = fallbackClientAllowedIPs
	}
	cfg := &ConnectRouterConfig{
		Enabled:          true,
		AdvertisedRoutes: normalizeCIDRList(token.AdvertisedRoutes),
		ReturnRoutes:     returnRoutes,
		NAT:              token.RouterNAT,
	}
	return clientAllowedIPs, cfg
}

// deriveInterfaceSubnets converts a comma-separated interface address list
// (e.g. "10.100.110.1/24, fd00:110::1/64") into masked network CIDRs
// (e.g. "10.100.110.0/24, fd00:110::/64"). Malformed parts are skipped.
func deriveInterfaceSubnets(address string) string {
	var out []string
	for _, part := range strings.Split(address, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		_, ipnet, err := net.ParseCIDR(part)
		if err != nil {
			continue
		}
		out = append(out, ipnet.String())
	}
	return strings.Join(out, ", ")
}

// normalizeCIDRList trims and re-joins a comma-separated list, dropping empties.
func normalizeCIDRList(list string) string {
	var out []string
	for _, part := range strings.Split(list, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, ", ")
}

// validateAdvertisedRoutes ensures a router token carries at least one valid
// CIDR (IPv4 or IPv6). Called at token-create time so a bad subnet is rejected
// before any client enrolls.
func validateAdvertisedRoutes(list string) error {
	list = strings.TrimSpace(list)
	if list == "" {
		return fmt.Errorf("router mode requires at least one advertised subnet")
	}
	for _, part := range strings.Split(list, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(part); err != nil {
			return fmt.Errorf("invalid advertised subnet %q: use CIDR notation, e.g. 192.168.1.0/24", part)
		}
	}
	return nil
}
