package repository

import (
	"context"
	"database/sql"
)

// ShieldConnectionSQL is the production *sql.DB-backed
// ShieldConnectionRepository.
type ShieldConnectionSQL struct {
	db *sql.DB
}

// NewShieldConnectionSQL returns a ShieldConnectionSQL bound to the given
// *sql.DB.
func NewShieldConnectionSQL(db *sql.DB) *ShieldConnectionSQL {
	return &ShieldConnectionSQL{db: db}
}

// GetPeerEndpointByNameOrKeyRow -- exit-peer endpoint lookup. SQL
// preserved verbatim.
func (r *ShieldConnectionSQL) GetPeerEndpointByNameOrKeyRow(ctx context.Context, nameOrKey string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT endpoint FROM wireguard_peers WHERE peer_name = $1 OR public_key = $1 LIMIT 1`, nameOrKey)
}

// GetPeerIDByNameRow -- exit-peer lookup by name. SQL preserved verbatim.
func (r *ShieldConnectionSQL) GetPeerIDByNameRow(ctx context.Context, peerName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id
		FROM wireguard_peers p
		WHERE p.peer_name = $1
		LIMIT 1
	`, peerName)
}

// GetPeerIDByPublicKeyRow -- getOrCreateShieldPeer existing-peer lookup.
// The same key can exist on several sites and interfaces; the reporting site
// and interface decide which peer is meant.
func (r *ShieldConnectionSQL) GetPeerIDByPublicKeyRow(ctx context.Context, publicKey, agentID, interfaceName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.public_key = $1
		ORDER BY (i.agent_id = $2 AND i.interface_name = $3) DESC, (i.agent_id = $2) DESC, p.id
		LIMIT 1
	`, publicKey, agentID, interfaceName)
}

// GetShieldClientSiteRow returns (interface_id, agent_id) of a WireGuard
// client on a shield interface.
func (r *ShieldConnectionSQL) GetShieldClientSiteRow(ctx context.Context, peerID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT i.id, i.agent_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1 AND i.interface_role = 'overlay_clients'
	`, peerID)
}

// InsertShieldPeerRow -- getOrCreateShieldPeer create branch (peer_type
// literal 'overlay_client', RETURNING id).
//
// allowed_ips is NOT NULL with no default, and the previous revision of this
// statement omitted it: every auto-creation of a shield peer died with
// "null value in column \"allowed_ips\" ... violates not-null constraint",
// so this branch has never once succeeded.
//
// The value is the peer's SERVER-side AllowedIPs, i.e. its tunnel host
// address(es): "10.100.113.4/32,fd43:43:45::4/128". That is the convention the
// working peer-creation path writes (cmd/gateway/interfaces_peers_api.go
// buildAllowedIPs -> the peer's wg_interface_ip / wg_interface_ipv6, /32 + /128
// hosts) and it is what every live wgShield* peer holds. A subnet mask here
// (a /24) would not merely be imprecise -- WireGuard would install a connected
// route for the whole shield subnet towards one peer.
//
// The caller passes the value the AGENT reported from `wg show` for this peer
// (ShieldConnectionMetric.AllowedIPs), which is the box's own truth: the DB row
// then mirrors the live interface exactly, so the config-sync that pushes
// DB -> .conf is a no-op instead of rewriting a live tunnel's AllowedIPs.
//
// The NULLIF on the fourth placeholder is the guard: an empty report has no
// legal value for this column, and an empty string would silently persist a
// peer with no reachable address (breaking the .conf and the /32-based ACL
// derivations in nginx_access_control / network_access_sync). NULLIF turns that
// into the not-null violation above -- a loud failure the caller already wraps
// ("failed to create peer: %w") -- rather than a lie in the row.
func (r *ShieldConnectionSQL) InsertShieldPeerRow(ctx context.Context, interfaceID int, peerName, publicKey, allowedIPs string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers (
			interface_id, peer_name, public_key, allowed_ips, peer_type, is_connected, created_at, updated_at
		) VALUES ($1, $2, $3, NULLIF($4, ''), 'overlay_client', true, NOW(), NOW())
		RETURNING id
	`, interfaceID, peerName, publicKey, allowedIPs)
}

// GetShieldInterfaceIDRow -- getOrCreateShieldInterface lookup. SQL
// preserved verbatim (wgShield% LIKE, lowest id).
func (r *ShieldConnectionSQL) GetShieldInterfaceIDRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM wireguard_interfaces
		WHERE interface_name LIKE 'wgShield%'
		AND agent_id = $1
		ORDER BY id ASC
		LIMIT 1
	`, agentID)
}

// InsertShieldInterfaceRow -- getOrCreateShieldInterface create branch.
// SQL preserved verbatim (default wgShield1 provisioning, obfuscation
// disabled, RETURNING id).
func (r *ShieldConnectionSQL) InsertShieldInterfaceRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, listen_port, address, public_key,
			status, obfuscation_enabled, obfuscation_config, created_at, updated_at
		) VALUES ($1, 'wgShield1', 'overlay_clients', 51823, '10.100.113.1/24', '',
			'active', FALSE, NULL, NOW(), NOW())
		RETURNING id
	`, agentID)
}

// GetRoutingPolicyForPeer -- getRoutingPolicyForPeer. SQL preserved
// verbatim (COALESCE empty default).
func (r *ShieldConnectionSQL) GetRoutingPolicyForPeer(ctx context.Context, peerID int) (string, error) {
	var routingPolicy string
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(routing_policy, '') as routing_policy
		FROM peer_routing_rules
		WHERE peer_id = $1
		LIMIT 1
	`, peerID).Scan(&routingPolicy)
	return routingPolicy, err
}

// UpsertShieldConnection -- the overlay_shield_connections upsert. SQL
// preserved verbatim (29 placeholders, ON CONFLICT ON CONSTRAINT
// unique_active_connection DO UPDATE with COALESCE-preserve on routing
// fields). Values passed as variadic args.
func (r *ShieldConnectionSQL) UpsertShieldConnection(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO overlay_shield_connections (
			peer_id, interface_id, agent_id, peer_name, peer_public_key,
			client_ip, client_country_code, client_country_name,
			client_city, client_latitude, client_longitude,
			exit_peer_id, exit_interface_id, exit_agent_id, exit_peer_name,
			exit_country_code, exit_country_name, exit_city,
			exit_latitude, exit_longitude,
			connection_status, latency_ms, bandwidth_up_mbps, bandwidth_down_mbps,
			packet_loss_percent, routing_policy, routing_via,
			connected_at, last_handshake, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27,
			$28, $29, NOW()
		)
		ON CONFLICT ON CONSTRAINT unique_active_connection
		DO UPDATE SET
			connection_status = EXCLUDED.connection_status,
			latency_ms = EXCLUDED.latency_ms,
			bandwidth_up_mbps = EXCLUDED.bandwidth_up_mbps,
			bandwidth_down_mbps = EXCLUDED.bandwidth_down_mbps,
			packet_loss_percent = EXCLUDED.packet_loss_percent,
			client_country_code = EXCLUDED.client_country_code,
			client_country_name = EXCLUDED.client_country_name,
			client_city = EXCLUDED.client_city,
			client_latitude = EXCLUDED.client_latitude,
			client_longitude = EXCLUDED.client_longitude,
			exit_country_code = EXCLUDED.exit_country_code,
			exit_country_name = EXCLUDED.exit_country_name,
			exit_city = EXCLUDED.exit_city,
			exit_latitude = EXCLUDED.exit_latitude,
			exit_longitude = EXCLUDED.exit_longitude,
			routing_policy = COALESCE(EXCLUDED.routing_policy, overlay_shield_connections.routing_policy),
			routing_via = COALESCE(EXCLUDED.routing_via, overlay_shield_connections.routing_via),
			last_handshake = EXCLUDED.last_handshake,
			updated_at = NOW()
	`, args...)
	return err
}

// ListActiveShieldStatsRows -- HandleGetShieldStats. SQL preserved verbatim.
func (r *ShieldConnectionSQL) ListActiveShieldStatsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			osc.latency_ms,
			TRIM(osc.client_country_code)
		FROM overlay_shield_connections osc
		WHERE osc.connection_status = 'active'
		  AND osc.updated_at > NOW() - INTERVAL '5 minutes'
	`)
}
