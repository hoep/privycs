package repository

import "context"

// OverlayRoutingRepository covers SQL against the overlay-routing-
// specific tables: overlay_bypass_networks, overlay_exit_regions,
// overlay_provider_interface_exits.
//
// Scope (Phase 2.5): seeded with one delete method for the single-
// line site in cmd/gateway/overlay_client_routing.go's
// DeleteBypassNetwork. The repository grows per commit as the 42-site
// sweep through that file progresses.
//
// Cross-protocol SQL in overlay_client_routing.go (queries against
// wireguard_peers, openvpn_clients, ipsec_connections, networks,
// peer_routing_rules, peer_bypass_networks, ipsec_bypass_networks)
// routes to the existing protocol-owned repositories rather than
// here -- this repository owns only the truly overlay-specific
// tables that have no other home.
type OverlayRoutingRepository interface {
	// DeleteBypassNetwork removes an overlay_bypass_networks row by id.
	// Returns err verbatim so callers can choose the response code; the
	// existing handler propagates the err to the caller's HTTP layer.
	DeleteBypassNetwork(ctx context.Context, networkID int) error
}
