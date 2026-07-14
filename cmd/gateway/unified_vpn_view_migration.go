package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureUnifiedVPNConnectionsView creates or replaces the unified_vpn_connections view.
// This view unions WireGuard peers, OpenVPN clients, and IPSec connections into a single
// queryable view for the unified connections UI.
//
// The WireGuard section joins peer_routing_rules via LEFT JOIN LATERAL to include
// routing_policy and routing_provider_peer_id (which live in peer_routing_rules,
// not in wireguard_peers).
//
// obfuscation_enabled is the LAST column of all three branches and must stay there.
// The migration baseline (migrations/000_baseline_2026_06_24.up.sql) added it to the
// view; this bootstrap copy did not follow, and CREATE OR REPLACE VIEW may add
// columns at the end but may never remove one, so every gateway start failed with
//
//	ERROR:  cannot drop columns from view
//
// (31 times in the 2026-07-05..12 window). The failure is warning-only, so the view
// silently kept whatever definition it already had and no later change to the text
// below could ever reach the database. Any column added here in future must likewise
// be appended, never inserted.
func ensureUnifiedVPNConnectionsView(db *sql.DB) {
	query := `
CREATE OR REPLACE VIEW unified_vpn_connections AS
SELECT 'wireguard'::text AS protocol,
    wp.id, wp.interface_id, wi.interface_name, wi.agent_id,
    COALESCE(wp.peer_name, ('Peer-'::text || wp.id::text)::character varying) AS connection_name,
    wp.public_key AS identifier, NULL::text AS certificate_cn, wp.endpoint,
    wp.allowed_ips AS assigned_networks, wp.peer_networks, wp.server_networks,
    wp.persistent_keepalive, wp.is_connected, wp.last_handshake AS last_handshake_time,
    COALESCE(wp.rx_bytes, 0::bigint) AS transfer_rx, COALESCE(wp.tx_bytes, 0::bigint) AS transfer_tx,
    COALESCE(wp.routing_provider_peer_id, prr.routing_provider_peer_id) AS routing_provider_peer_id,
    COALESCE(wp.routing_policy, prr.routing_policy::varchar) AS routing_policy,
    wp.created_at, wp.updated_at,
    COALESCE(wp.peer_type, 'other'::character varying)::text AS peer_type,
    ''::text AS client_type,
    COALESCE(wi.interface_role, wi.interface_type, 'server'::character varying)::text AS interface_role,
    wp.user_id,
    COALESCE(wi.obfuscation_enabled, false) AS obfuscation_enabled
FROM wireguard_peers wp
JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
LEFT JOIN LATERAL (
    SELECT prr2.routing_provider_peer_id, prr2.routing_policy
    FROM peer_routing_rules prr2
    WHERE prr2.peer_id = wp.id AND prr2.enabled = true
    ORDER BY prr2.updated_at DESC LIMIT 1
) prr ON true
UNION ALL
SELECT 'openvpn'::text AS protocol,
    oc.id, oc.interface_id, oi.interface_name, oi.agent_id,
    COALESCE(oc.client_name, ('Client-'::text || oc.id::text)::character varying) AS connection_name,
    NULL::text AS identifier, oc.certificate_cn, oc.real_address AS endpoint,
    oc.assigned_ip::text AS assigned_networks, NULL::text AS peer_networks, NULL::text AS server_networks,
    NULL::integer AS persistent_keepalive, COALESCE(oc.is_connected, false) AS is_connected,
    oc.connected_since AS last_handshake_time,
    COALESCE(oc.bytes_received, 0::bigint) AS transfer_rx, COALESCE(oc.bytes_sent, 0::bigint) AS transfer_tx,
    NULL::integer AS routing_provider_peer_id, NULL::text AS routing_policy,
    oc.created_at, oc.updated_at,
    ''::text AS peer_type,
    COALESCE(oc.client_type, 'standard'::character varying)::text AS client_type,
    COALESCE(oi.interface_role, 'server'::character varying)::text AS interface_role,
    oc.user_id,
    false AS obfuscation_enabled
FROM openvpn_clients oc JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
UNION ALL
SELECT 'ipsec'::text AS protocol,
    ic.id, ic.interface_id, ii.interface_name, ii.agent_id,
    ic.connection_name,
    ic.remote_id AS identifier, NULL::text AS certificate_cn, ic.remote_address AS endpoint,
    array_to_string(ic.remote_ts, ','::text) AS assigned_networks,
    NULL::text AS peer_networks, NULL::text AS server_networks,
    NULL::integer AS persistent_keepalive, COALESCE(ic.is_connected, false) AS is_connected,
    ic.connected_since AS last_handshake_time,
    COALESCE(ic.bytes_in, 0::bigint) AS transfer_rx, COALESCE(ic.bytes_out, 0::bigint) AS transfer_tx,
    NULL::integer AS routing_provider_peer_id, NULL::text AS routing_policy,
    ic.created_at, ic.updated_at,
    COALESCE(ic.device_type, 'mobile'::character varying)::text AS peer_type,
    COALESCE(ic.device_type, 'mobile'::character varying)::text AS client_type,
    COALESCE(ii.interface_role, 'server'::character varying)::text AS interface_role,
    ic.user_id,
    false AS obfuscation_enabled
FROM ipsec_connections ic JOIN ipsec_interfaces ii ON ic.interface_id = ii.id;
`
	_, err := db.ExecContext(context.Background(), query)
	if err != nil {
		logger.Warning("Failed to create/update unified_vpn_connections view: %v", err)
	} else {
		logger.Info("unified_vpn_connections view updated (includes peer_routing_rules join)")
	}
}
