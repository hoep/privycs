package repository

import (
	"context"
	"database/sql"
)

// OverlayClientRoutingSQL is the production *sql.DB-backed
// OverlayClientRoutingRepository.
type OverlayClientRoutingSQL struct {
	db *sql.DB
}

// NewOverlayClientRoutingSQL returns an OverlayClientRoutingSQL bound to the
// given *sql.DB.
func NewOverlayClientRoutingSQL(db *sql.DB) *OverlayClientRoutingSQL {
	return &OverlayClientRoutingSQL{db: db}
}

// GetDefaultOverlayProviderInterfaceRow -- HandleListAvailableExits /
// HandleListAvailableRegions default lookup. SQL preserved verbatim.
func (r *OverlayClientRoutingSQL) GetDefaultOverlayProviderInterfaceRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM wireguard_interfaces
		WHERE interface_role = 'overlay_providers'
		ORDER BY id ASC
		LIMIT 1
	`)
}

// The three per-client routing-rule reads share an identical SELECT + JOIN
// and differ only in the WHERE key column; each is kept fully verbatim so the
// SQL text moves byte-for-byte from the handler's static branches.

// GetPeerRoutingRuleByIPSecRow -- getRoutingConfig IPSec branch. SQL
// preserved verbatim.
func (r *OverlayClientRoutingSQL) GetPeerRoutingRuleByIPSecRow(ctx context.Context, ipsecConnectionID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(prr.routing_policy, 'lowest_latency'),
			COALESCE(prr.round_robin_region, ''),
			COALESCE(prr.round_robin_interval_seconds, 300),
			COALESCE(prr.round_robin_current_index, 0),
			COALESCE(prr.routing_provider_peer_id, prr.openvpn_exit_id, 0),
			COALESCE(ep.peer_name, oe.exit_name, ''),
			CASE WHEN prr.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
			     WHEN prr.openvpn_exit_id IS NOT NULL THEN 'openvpn' ELSE '' END
		FROM peer_routing_rules prr
		LEFT JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
		LEFT JOIN openvpn_overlay_exits oe ON prr.openvpn_exit_id = oe.id
		WHERE prr.ipsec_connection_id = $1 AND prr.enabled = true
		LIMIT 1
	`, ipsecConnectionID)
}

// GetPeerRoutingRuleByOpenVPNRow -- getRoutingConfig OpenVPN branch. SQL
// preserved verbatim.
func (r *OverlayClientRoutingSQL) GetPeerRoutingRuleByOpenVPNRow(ctx context.Context, openvpnClientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(prr.routing_policy, 'lowest_latency'),
			COALESCE(prr.round_robin_region, ''),
			COALESCE(prr.round_robin_interval_seconds, 300),
			COALESCE(prr.round_robin_current_index, 0),
			COALESCE(prr.routing_provider_peer_id, prr.openvpn_exit_id, 0),
			COALESCE(ep.peer_name, oe.exit_name, ''),
			CASE WHEN prr.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
			     WHEN prr.openvpn_exit_id IS NOT NULL THEN 'openvpn' ELSE '' END
		FROM peer_routing_rules prr
		LEFT JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
		LEFT JOIN openvpn_overlay_exits oe ON prr.openvpn_exit_id = oe.id
		WHERE prr.openvpn_client_id = $1 AND prr.enabled = true
		LIMIT 1
	`, openvpnClientID)
}

// GetPeerRoutingRuleByPeerRow -- getRoutingConfig WireGuard/default branch.
// SQL preserved verbatim.
func (r *OverlayClientRoutingSQL) GetPeerRoutingRuleByPeerRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(prr.routing_policy, 'lowest_latency'),
			COALESCE(prr.round_robin_region, ''),
			COALESCE(prr.round_robin_interval_seconds, 300),
			COALESCE(prr.round_robin_current_index, 0),
			COALESCE(prr.routing_provider_peer_id, prr.openvpn_exit_id, 0),
			COALESCE(ep.peer_name, oe.exit_name, ''),
			CASE WHEN prr.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
			     WHEN prr.openvpn_exit_id IS NOT NULL THEN 'openvpn' ELSE '' END
		FROM peer_routing_rules prr
		LEFT JOIN wireguard_peers ep ON prr.routing_provider_peer_id = ep.id
		LEFT JOIN openvpn_overlay_exits oe ON prr.openvpn_exit_id = oe.id
		WHERE prr.peer_id = $1 AND prr.enabled = true
		LIMIT 1
	`, peerID)
}

// GetBypassNetworkInterfaceIDRow -- HandleDeleteBypassNetwork pre-delete
// lookup. SQL preserved verbatim.
func (r *OverlayClientRoutingSQL) GetBypassNetworkInterfaceIDRow(ctx context.Context, networkID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT interface_id FROM overlay_bypass_networks WHERE id = $1`, networkID)
}

// GetPeerGeoInfoRow -- HandleGetPeerGeoInfo. SQL preserved verbatim.
func (r *OverlayClientRoutingSQL) GetPeerGeoInfoRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(last_seen_ip::text, ''),
			COALESCE(client_country_code, ''),
			COALESCE(client_city, ''),
			COALESCE(client_latitude, 0),
			COALESCE(client_longitude, 0),
			COALESCE(client_rtt_ms, 0)
		FROM wireguard_peers
		WHERE id = $1
	`, peerID)
}
