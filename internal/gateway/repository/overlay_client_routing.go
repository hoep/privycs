package repository

import (
	"context"
	"database/sql"
)

// OverlayClientRoutingRepository abstracts SQL access for the overlay client
// routing API (cmd/gateway/overlay_client_routing_api.go): the default
// provider-interface lookup, the per-client routing-rule reads (one per
// protocol), the bypass-network interface lookup, and the peer geo-info read.
//
// Scope (Phase 2.73): the 5 inline-SQL sites in overlay_client_routing_api.go
// (the list/regions handlers share one default-interface lookup; the routing-
// rule read has IPSec/OpenVPN/WireGuard static variants).
type OverlayClientRoutingRepository interface {
	// GetDefaultOverlayProviderInterfaceRow returns the lowest-id
	// overlay_providers interface id, used as the default provider
	// (Pattern-D). Shared by the exits and regions list handlers.
	GetDefaultOverlayProviderInterfaceRow(ctx context.Context) *sql.Row
	// GetPeerRoutingRuleByIPSecRow returns the active routing rule for an
	// IPSec connection id (Pattern-D). Distinct from the OpenVPN/peer
	// variants only by the WHERE key column.
	GetPeerRoutingRuleByIPSecRow(ctx context.Context, ipsecConnectionID int) *sql.Row
	// GetPeerRoutingRuleByOpenVPNRow returns the active routing rule for an
	// OpenVPN client id (Pattern-D).
	GetPeerRoutingRuleByOpenVPNRow(ctx context.Context, openvpnClientID int) *sql.Row
	// GetPeerRoutingRuleByPeerRow returns the active routing rule for a
	// WireGuard peer id (Pattern-D).
	GetPeerRoutingRuleByPeerRow(ctx context.Context, peerID int) *sql.Row
	// GetBypassNetworkInterfaceIDRow returns the interface_id of a bypass
	// network row, captured before deletion for agent notification
	// (Pattern-D).
	GetBypassNetworkInterfaceIDRow(ctx context.Context, networkID int) *sql.Row
	// GetPeerGeoInfoRow returns a peer's last-seen IP + geo/RTT columns
	// (Pattern-D).
	GetPeerGeoInfoRow(ctx context.Context, peerID int) *sql.Row
}
