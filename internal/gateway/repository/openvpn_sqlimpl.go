package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

// OpenVPNSQL is the production *sql.DB-backed OpenVPNRepository.
type OpenVPNSQL struct {
	db *sql.DB
}

// NewOpenVPNSQL returns an OpenVPNSQL bound to the given *sql.DB.
func NewOpenVPNSQL(db *sql.DB) *OpenVPNSQL {
	return &OpenVPNSQL{db: db}
}

// SetInterfaceStatus migrated from cmd/gateway/interface_migration_service.go.
// SQL preserved verbatim.
func (r *OpenVPNSQL) SetInterfaceStatus(ctx context.Context, ifaceID int, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET status = $1 WHERE id = $2`,
		status, ifaceID,
	)
	return err
}

// DeleteInterface migrated from cmd/gateway/interface_migration_service.go's
// rollback paths.
func (r *OpenVPNSQL) DeleteInterface(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM openvpn_interfaces WHERE id = $1`,
		ifaceID,
	)
	if err == nil {
		DeleteTwinLinks(ctx, r.db, "openvpn", ifaceID)
	}
	return err
}

// BackfillServerNetwork migrated from
// cmd/gateway/openvpn_network_backfill.go. SQL preserved verbatim.
func (r *OpenVPNSQL) BackfillServerNetwork(ctx context.Context, value, agentID, interfaceName string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_interfaces
		SET server_network = $1, updated_at = NOW()
		WHERE agent_id = $2 AND interface_name = $3
		  AND (server_network IS NULL OR server_network = '')
	`, value, agentID, interfaceName)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// BackfillServerNetworkIPv6 migrated from
// cmd/gateway/openvpn_network_backfill.go. SQL preserved verbatim.
func (r *OpenVPNSQL) BackfillServerNetworkIPv6(ctx context.Context, value, agentID, interfaceName string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_interfaces
		SET server_network_ipv6 = $1, updated_at = NOW()
		WHERE agent_id = $2 AND interface_name = $3
		  AND (server_network_ipv6 IS NULL OR server_network_ipv6 = '')
	`, value, agentID, interfaceName)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// GetClientUserID migrated from cmd/gateway/connect_my_configs_api.go.
// SQL preserved verbatim, including COALESCE(user_id, ”).
func (r *OpenVPNSQL) GetClientUserID(ctx context.Context, clientID int) (string, error) {
	var ownerID string
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(user_id, '') FROM openvpn_clients WHERE id = $1`,
		clientID,
	).Scan(&ownerID)
	return ownerID, err
}

// GetInterfaceName migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *OpenVPNSQL) GetInterfaceName(ctx context.Context, ifaceID int) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_name FROM openvpn_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&name)
	return name, err
}

// GetClientInterfaceID migrated from multiple sites (interface_twins_repo.go,
// overlay_client_routing_api.go, shield_provider_link_api.go,
// unified_routing_*.go). SQL preserved verbatim.
func (r *OpenVPNSQL) GetClientInterfaceID(ctx context.Context, clientID int) (int, error) {
	var ifID int
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_id FROM openvpn_clients WHERE id = $1`,
		clientID,
	).Scan(&ifID)
	return ifID, err
}

// GetInterfaceAgentID migrated from
// cmd/gateway/interface_migration_service.go. SQL preserved verbatim.
func (r *OpenVPNSQL) GetInterfaceAgentID(ctx context.Context, ifaceID int) (string, error) {
	var agentID string
	err := r.db.QueryRowContext(ctx,
		`SELECT agent_id FROM openvpn_interfaces WHERE id = $1`,
		ifaceID,
	).Scan(&agentID)
	return agentID, err
}

// DeleteClient migrated from multiple sites. SQL preserved verbatim.
func (r *OpenVPNSQL) DeleteClient(ctx context.Context, clientID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM openvpn_clients WHERE id = $1`,
		clientID,
	)
	return err
}

// DeleteClientRoutingRules migrated from
// cmd/gateway/peer_clone_move_openvpn.go's removeOpenVPNClientFromSource.
// SQL preserved verbatim. WireGuard's counterpart on
// WireGuardRepository keys on peer_id; this one keys on
// openvpn_client_id so the two methods cannot share an implementation.
func (r *OpenVPNSQL) DeleteClientRoutingRules(ctx context.Context, clientID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM peer_routing_rules WHERE openvpn_client_id = $1`,
		clientID,
	)
	return err
}

// DeleteClientsByInterfaceID migrated from
// cmd/gateway/unified_vpn_interface_handlers.go's openvpn branch of
// HandleDeleteUnifiedInterface. SQL preserved verbatim.
func (r *OpenVPNSQL) DeleteClientsByInterfaceID(ctx context.Context, ifaceID int) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM openvpn_clients WHERE interface_id = $1`,
		ifaceID,
	)
	return err
}

// CountClientsByNameOnInterface migrated from
// cmd/gateway/peer_clone_move_openvpn.go and
// cmd/gateway/peer_clone_move_api.go. SQL preserved verbatim.
func (r *OpenVPNSQL) CountClientsByNameOnInterface(ctx context.Context, ifaceID int, clientName string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM openvpn_clients WHERE interface_id = $1 AND client_name = $2`,
		ifaceID, clientName,
	).Scan(&n)
	return n, err
}

// CountOverlayClientsByID migrated from
// cmd/gateway/overlay_client_routing.go's DetectClientType. SQL
// preserved verbatim.
func (r *OpenVPNSQL) CountOverlayClientsByID(ctx context.Context, id int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1 AND i.interface_role = 'overlay_clients'
	`, id).Scan(&n)
	return n, err
}

// CountClientsByID migrated from
// cmd/gateway/overlay_client_routing.go's DetectClientType fallback.
// SQL preserved verbatim.
func (r *OpenVPNSQL) CountClientsByID(ctx context.Context, id int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM openvpn_clients WHERE id = $1`,
		id,
	).Scan(&n)
	return n, err
}

// GetClientLastSeenAndCountry migrated from
// cmd/gateway/overlay_client_routing.go's getClientCountry (OpenVPN
// branch). SQL preserved verbatim including the empty-string country
// pad column.
func (r *OpenVPNSQL) GetClientLastSeenAndCountry(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error) {
	var lastSeenIP, country sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT split_part(real_address, '/', 1), ''
		FROM openvpn_clients
		WHERE id = $1
	`, clientID).Scan(&lastSeenIP, &country)
	return lastSeenIP, country, err
}

// ClientBypassNetworksByTypeRows migrated from
// cmd/gateway/overlay_client_routing.go's GetPeerBypassNetworks
// (OpenVPN branch). SQL preserved verbatim including ORDER BY
// priority DESC, network ASC.
func (r *OpenVPNSQL) ClientBypassNetworksByTypeRows(ctx context.Context, clientID int, networkType string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network, enabled, COALESCE(network_type, 'bypass')
		FROM peer_bypass_networks
		WHERE openvpn_client_id = $1 AND COALESCE(network_type, 'bypass') = $2
		ORDER BY priority DESC, network ASC
	`, clientID, networkType)
}

// InsertClientBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's AddPeerBypassNetwork
// (OpenVPN branch). SQL preserved verbatim including the partial-
// unique conflict target with WHERE openvpn_client_id IS NOT NULL.
func (r *OpenVPNSQL) InsertClientBypassNetwork(ctx context.Context, clientID int, network, networkType string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (openvpn_client_id, network, enabled, priority, network_type)
		VALUES ($1, $2, true, 100, $3)
		ON CONFLICT (openvpn_client_id, network, network_type) WHERE openvpn_client_id IS NOT NULL DO NOTHING
	`, clientID, network, networkType)
	return err
}

// DeleteClientBypassNetwork migrated from
// cmd/gateway/overlay_client_routing.go's DeletePeerBypassNetwork
// (OpenVPN branch). SQL preserved verbatim including COALESCE on
// network_type.
func (r *OpenVPNSQL) DeleteClientBypassNetwork(ctx context.Context, clientID int, network, networkType string) (sql.Result, error) {
	return r.db.ExecContext(ctx,
		`DELETE FROM peer_bypass_networks WHERE openvpn_client_id = $1 AND network = $2 AND COALESCE(network_type, 'bypass') = $3`,
		clientID, network, networkType,
	)
}

// ClientExists migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// protocol auto-detect. The original used SELECT EXISTS(SELECT 1 FROM
// openvpn_clients WHERE id = $1); this implementation uses COUNT(*)
// on the primary-key index. Postgres compiles both to a one-row
// index probe -- byte-identical execution plan, byte-identical bool
// result. The doc-equivalence rationale is documented on
// WireGuardRepository.PeerExists for the WG sibling.
func (r *OpenVPNSQL) ClientExists(ctx context.Context, clientID int) (bool, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM openvpn_clients WHERE id = $1`,
		clientID,
	).Scan(&n)
	return n > 0, err
}

// CountActiveClientsByInterface -- HandleRegenerateOpenVPNConfigs affected-
// client count. SQL preserved verbatim.
func (r *OpenVPNSQL) CountActiveClientsByInterface(ctx context.Context, ifaceID int) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM openvpn_clients WHERE interface_id = $1 AND certificate_revoked = false",
		ifaceID,
	).Scan(&count)
	return count, err
}

// GetInterfaceServerNetworkIPv6 -- buildOpenVPNCCDIPv6Fields. SQL preserved
// verbatim.
func (r *OpenVPNSQL) GetInterfaceServerNetworkIPv6(ctx context.Context, ifaceID int) (string, error) {
	var srvV6 string
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(server_network_ipv6, '')
		FROM openvpn_interfaces WHERE id = $1
	`, ifaceID).Scan(&srvV6)
	return srvV6, err
}

// InterfaceExists reports whether the agent has an OpenVPN interface row with
// this name.
func (r *OpenVPNSQL) InterfaceExists(ctx context.Context, agentID, interfaceName string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM openvpn_interfaces WHERE agent_id = $1 AND interface_name = $2)`,
		agentID, interfaceName).Scan(&exists)
	return exists, err
}

// UpsertInterfaceFromSync -- storeOpenVPNInterface config-sync upsert (24
// values variadic, ON CONFLICT (agent_id, interface_name)). server_network is
// only overwritten by a non-empty report.
func (r *OpenVPNSQL) UpsertInterfaceFromSync(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO openvpn_interfaces (
			agent_id, interface_name, config_file_path, config_file_mtime,
			status, listen_port, protocol, device_type,
			server_network, management_port, max_clients,
			cipher, auth_digest, keepalive_interval, keepalive_timeout,
			push_dns, push_routes, client_to_client, duplicate_cn,
			persist_key, persist_tun, compress, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
		ON CONFLICT (agent_id, interface_name) DO UPDATE SET
			config_file_path = EXCLUDED.config_file_path,
			config_file_mtime = EXCLUDED.config_file_mtime,
			status = EXCLUDED.status,
			listen_port = EXCLUDED.listen_port,
			protocol = EXCLUDED.protocol,
			device_type = EXCLUDED.device_type,
			-- An empty report keeps the stored network: the agent reads only a
			-- "server" directive, and a config built with "ifconfig" reports ''.
			server_network = COALESCE(NULLIF(EXCLUDED.server_network, ''), openvpn_interfaces.server_network),
			management_port = EXCLUDED.management_port,
			max_clients = EXCLUDED.max_clients,
			cipher = EXCLUDED.cipher,
			auth_digest = EXCLUDED.auth_digest,
			keepalive_interval = EXCLUDED.keepalive_interval,
			keepalive_timeout = EXCLUDED.keepalive_timeout,
			-- push_dns, push_routes, client_to_client and compress are set by
			-- the gateway and rendered into the config; reading them back
			-- stored the template's own DNS pin routes as user routes (they
			-- piled up with every save), dropped route-ipv6 / DNS6 entries
			-- and reset client-to-client and compression. They are taken from
			-- a sync only when the interface is first discovered (INSERT).
			duplicate_cn = EXCLUDED.duplicate_cn,
			persist_key = EXCLUDED.persist_key,
			persist_tun = EXCLUDED.persist_tun,
			updated_at = EXCLUDED.updated_at`, args...)
	return err
}

// GetClientProviderInterfaceID migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// (OpenVPN provider override branch). SQL preserved verbatim
// including the IS NOT NULL filter that makes the SELECT return zero
// rows when the parent interface has no provider override.
func (r *OpenVPNSQL) GetClientProviderInterfaceID(ctx context.Context, clientID int) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `
		SELECT oi.overlay_provider_interface_id
		FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oc.id = $1 AND oi.overlay_provider_interface_id IS NOT NULL
	`, clientID).Scan(&id)
	return id, err
}

// UpsertClientRoutingRuleWGExit migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// (OpenVPN + WG-exit branch). SQL preserved verbatim including the
// (openvpn_client_id) partial-unique conflict target.
func (r *OpenVPNSQL) UpsertClientRoutingRuleWGExit(ctx context.Context, serverInterfaceID, clientID, exitPeerID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, openvpn_client_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'openvpn', 'wireguard', true)
		ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
		DO UPDATE SET routing_provider_peer_id = $3, openvpn_exit_id = NULL, routing_policy = $4, exit_protocol = 'wireguard', server_interface_id = $1, updated_at = NOW()
	`, serverInterfaceID, clientID, exitPeerID, policy)
	return err
}

// UpsertClientRoutingRuleOVExit migrated from
// cmd/gateway/overlay_client_routing_api.go's HandleSelectExit
// (OpenVPN + OpenVPN-exit branch -- same-protocol). SQL preserved
// verbatim.
func (r *OpenVPNSQL) UpsertClientRoutingRuleOVExit(ctx context.Context, serverInterfaceID, clientID, exitOpenVPNID int, policy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (server_interface_id, openvpn_client_id, openvpn_exit_id, routing_policy, client_protocol, exit_protocol, enabled)
		VALUES ($1, $2, $3, $4, 'openvpn', 'openvpn', true)
		ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
		DO UPDATE SET openvpn_exit_id = $3, routing_provider_peer_id = NULL, routing_policy = $4, exit_protocol = 'openvpn', server_interface_id = $1, updated_at = NOW()
	`, serverInterfaceID, clientID, exitOpenVPNID, policy)
	return err
}

// GetClientBypassUpdateDetailsRow migrated from
// cmd/gateway/overlay_client_routing_api.go's
// triggerPeerBypassNetworkUpdate (OpenVPN branch). SQL preserved
// verbatim including the host()::text cast and COALESCE on empty
// virtual_address rows.
func (r *OpenVPNSQL) GetClientBypassUpdateDetailsRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT i.agent_id, i.interface_name, COALESCE(host(c.virtual_address)::text, '')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`, clientID)
}

// GetClientCCDDetailsRow migrated from
// cmd/gateway/overlay_client_routing_api.go's
// triggerExcludedNetworkCCDUpdate. SQL preserved verbatim including
// the 7-column scan list (client_name, interface_name, agent_id,
// assigned_ip, persistent_tunnel, interface_id, interface_role) and
// the JOIN to openvpn_interfaces.
func (r *OpenVPNSQL) GetClientCCDDetailsRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.client_name, i.interface_name, i.agent_id, c.assigned_ip,
		       c.persistent_tunnel, c.interface_id, i.interface_role
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`, clientID)
}

// GetClientPushRoutesAndIroute migrated from
// cmd/gateway/overlay_client_routing_api.go's
// triggerExcludedNetworkCCDUpdate (push_routes/iroute pull). SQL
// preserved verbatim including the array_to_string transforms.
func (r *OpenVPNSQL) GetClientPushRoutesAndIroute(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error) {
	var pushRoutes, iroute sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT
			array_to_string(push_routes, ','),
			array_to_string(iroute, ',')
		FROM openvpn_clients WHERE id = $1
	`, clientID).Scan(&pushRoutes, &iroute)
	return pushRoutes, iroute, err
}

// GetInterfacePushDNS migrated from
// cmd/gateway/overlay_client_routing_api.go's
// triggerExcludedNetworkCCDUpdate (interface DNS pull). SQL preserved
// verbatim including the array_to_string transform.
func (r *OpenVPNSQL) GetInterfacePushDNS(ctx context.Context, ifaceID int) (sql.NullString, error) {
	var dns sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT array_to_string(push_dns, ',')
		FROM openvpn_interfaces WHERE id = $1
	`, ifaceID).Scan(&dns)
	return dns, err
}

// GetInterfacePushRoutes migrated from
// cmd/gateway/overlay_client_routing_api.go's
// triggerExcludedNetworkCCDUpdate (overlay_clients role fallback).
// SQL preserved verbatim including the array_to_string transform.
func (r *OpenVPNSQL) GetInterfacePushRoutes(ctx context.Context, ifaceID int) (sql.NullString, error) {
	var routes sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT array_to_string(push_routes, ',')
		FROM openvpn_interfaces WHERE id = $1
	`, ifaceID).Scan(&routes)
	return routes, err
}

// GetOverlayExitDetailsRow migrated from
// cmd/gateway/websocket_ipsec_client_connected_handler.go's
// setupIPSecRoutingViaOpenVPNExit. SQL preserved verbatim.
func (r *OpenVPNSQL) GetOverlayExitDetailsRow(ctx context.Context, exitID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT exit_name, network_namespace, veth_subnet
		FROM openvpn_overlay_exits
		WHERE id = $1
	`, exitID)
}

// GetOverlayExitFullDetailsRow migrated from
// cmd/gateway/unified_routing_engine.go's getOpenVPNExitDetails. SQL
// preserved verbatim including the full 13-column projection: the
// engine consumes the veth_* + tunnel_ip block for the agent command
// payload and the country/health/latency fields for selection scoring.
func (r *OpenVPNSQL) GetOverlayExitFullDetailsRow(ctx context.Context, exitID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			id,
			exit_name,
			country_code,
			city,
			latency_ms,
			is_active,
			health_status,
			provider_id,
			network_namespace,
			veth_host,
			veth_namespace,
			veth_subnet,
			tunnel_ip
		FROM openvpn_overlay_exits
		WHERE id = $1
	`, exitID)
}

// HealthyOverlayExitsRows migrated from
// cmd/gateway/unified_routing_engine.go's getHealthyOpenVPNExits. SQL
// preserved verbatim including the four strict filters
// (is_active = true, is_enabled = true, health IN healthy/degraded,
// dns_only false-default).
func (r *OpenVPNSQL) HealthyOverlayExitsRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			e.id,
			e.exit_name,
			e.country_code,
			e.city,
			e.latency_ms,
			e.health_status,
			e.provider_id,
			e.network_namespace,
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			e.tunnel_ip
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		  AND e.is_active = true
		  AND e.health_status IN ('healthy', 'degraded')
		  -- Auto-selection must never bind a DNS-only exit (see the geo variant).
		  AND COALESCE(e.dns_only, false) = false
		ORDER BY e.latency_ms ASC NULLS LAST
	`, agentID)
}

// GetManualExitFromClientRoutingRuleRow migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// selectManualExitForClient (OV branch). SQL preserved verbatim
// including the client_protocol = 'openvpn' filter that scopes the
// match to the OV side of the cross-protocol routing schema.
func (r *OpenVPNSQL) GetManualExitFromClientRoutingRuleRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(routing_provider_peer_id, openvpn_exit_id) as exit_id,
			CASE
				WHEN routing_provider_peer_id IS NOT NULL THEN 'wireguard'
				WHEN openvpn_exit_id IS NOT NULL THEN 'openvpn'
				ELSE 'unknown'
			END as exit_type
		FROM peer_routing_rules
		WHERE openvpn_client_id = $1 AND client_protocol = 'openvpn' AND enabled = true
		LIMIT 1
	`, clientID)
}

// GetClientLastSeenAndCountryWithStored migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// selectGeoExitForClient (OV branch direct-table read). SQL preserved
// verbatim. Distinct from GetClientLastSeenAndCountryFromOverlay
// because the geo-exit selector reads the country code from
// openvpn_clients directly (where SetClientCountryCode persists it)
// rather than the overlay JOIN.
func (r *OpenVPNSQL) GetClientLastSeenAndCountryWithStored(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error) {
	var lastSeenIP, country sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT split_part(c.real_address::text, '/', 1),
		       c.client_country_code
		FROM openvpn_clients c
		WHERE c.id = $1
	`, clientID).Scan(&lastSeenIP, &country)
	return lastSeenIP, country, err
}

// SetClientCountryCode migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// selectGeoExitForClient (OV branch UPDATE). SQL preserved verbatim.
// Fire-and-forget at the call site.
func (r *OpenVPNSQL) SetClientCountryCode(ctx context.Context, clientID int, country string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients SET client_country_code = $2 WHERE id = $1
	`, clientID, country)
	return err
}

// GetClientGeoNearestExitIDRow migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// selectGeoExitForClient "preserve existing geo route" branch. SQL
// preserved verbatim including the routing_policy = 'geo_nearest'
// literal that scopes the lookup.
func (r *OpenVPNSQL) GetClientGeoNearestExitIDRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT routing_provider_peer_id FROM peer_routing_rules
		WHERE openvpn_client_id = $1 AND routing_policy = 'geo_nearest'
	`, clientID)
}

// GetClientRoundRobinConfigRow migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// selectRoundRobinExitForClient (OV branch). SQL preserved verbatim
// including the client_protocol = 'openvpn' filter.
func (r *OpenVPNSQL) GetClientRoundRobinConfigRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT round_robin_region, round_robin_interval_seconds
		FROM peer_routing_rules
		WHERE openvpn_client_id = $1 AND client_protocol = 'openvpn' AND enabled = true
		LIMIT 1
	`, clientID)
}

// OverlayClientsNeedingRotationRows migrated from
// cmd/gateway/round_robin_rotation_worker.go's
// processOpenVPNClientRotations. SQL preserved verbatim including:
//   - The COALESCE-default 'lowest_latency' for missing per-interface
//     overlay_routing_policy
//   - The COALESCE-default 'any' for protocol preference
//   - The 5-minute hard-coded interval gate (round-robin clients
//     rotate every 5 minutes regardless of per-rule interval)
//   - The IN ('round_robin', 'lowest_latency', 'geo_nearest') policy
//     allowlist that skips manual/other policies
func (r *OpenVPNSQL) OverlayClientsNeedingRotationRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			c.id as client_id,
			c.certificate_cn as common_name,
			i.agent_id,
			i.id as interface_id,
			i.interface_name,
			c.virtual_address,
			COALESCE(i.overlay_routing_policy, 'lowest_latency') as routing_policy,
			COALESCE(i.overlay_provider_vpn_type, 'any') as protocol_preference,
			prr.routing_provider_peer_id as current_exit_id,
			prr.exit_protocol as current_exit_protocol
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		LEFT JOIN peer_routing_rules prr ON prr.openvpn_client_id = c.id
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND c.is_connected = true
		  AND COALESCE(i.overlay_routing_policy, 'lowest_latency') IN ('round_robin', 'lowest_latency', 'geo_nearest')
		  AND (
		      prr.id IS NULL  -- No routing rule yet
		      OR (
		          prr.routing_policy = 'round_robin'
		          AND (
		              prr.round_robin_last_rotation IS NULL
		              OR NOW() - prr.round_robin_last_rotation >= INTERVAL '5 minutes'
		          )
		      )
		  )
		ORDER BY prr.round_robin_last_rotation ASC NULLS FIRST
		LIMIT 10
	`)
}

// GetClientRoutingAssignmentRow migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// GetRoutingAssignment (OV branch). SQL preserved verbatim. Sister of
// WireGuardRepository.GetPeerRoutingAssignmentRow with identical
// CASE projection shape -- the call site scans into the same vars
// regardless of which branch fired.
func (r *OpenVPNSQL) GetClientRoutingAssignmentRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			c.client_name,
			oi.agent_id,
			r.routing_policy,
			CASE
				WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'
				WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'
				ELSE NULL
			END as exit_protocol,
			COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id) as exit_id,
			CASE
				WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.peer_name
				WHEN r.openvpn_exit_id IS NOT NULL THEN oe.exit_name
				ELSE NULL
			END as exit_name,
			CASE
				WHEN r.routing_provider_peer_id IS NOT NULL THEN wp.network_namespace
				WHEN r.openvpn_exit_id IS NOT NULL THEN oe.network_namespace
				ELSE NULL
			END as namespace
		FROM peer_routing_rules r
		JOIN openvpn_clients c ON r.openvpn_client_id = c.id
		JOIN openvpn_interfaces oi ON c.interface_id = oi.id
		LEFT JOIN wireguard_peers wp ON r.routing_provider_peer_id = wp.id
		LEFT JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
		WHERE r.openvpn_client_id = $1 AND r.client_protocol = 'openvpn' AND r.enabled = true
		LIMIT 1
	`, clientID)
}

// UpsertClientCrossProtocolRoutingRule migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// UpdateRoutingRule (OV branch). SQL preserved verbatim including the
// partial-unique conflict target with openvpn_client_id IS NOT NULL
// and the client_protocol = 'openvpn' literal.
func (r *OpenVPNSQL) UpsertClientCrossProtocolRoutingRule(ctx context.Context, serverInterfaceID, clientID int, wgExitID, ovpnExitID *int, policy, protocolPref, exitProtocol string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, openvpn_client_id, routing_provider_peer_id, openvpn_exit_id,
			routing_policy, protocol_preference, client_protocol, exit_protocol, enabled, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, 'openvpn', $7, true, NOW(), NOW())
		ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
		DO UPDATE SET
			routing_provider_peer_id = EXCLUDED.routing_provider_peer_id,
			openvpn_exit_id = EXCLUDED.openvpn_exit_id,
			routing_policy = EXCLUDED.routing_policy,
			protocol_preference = EXCLUDED.protocol_preference,
			exit_protocol = EXCLUDED.exit_protocol,
			updated_at = NOW()
	`, serverInterfaceID, clientID, wgExitID, ovpnExitID, policy, protocolPref, exitProtocol)
	return err
}

// GetClientLastSeenAndCountryFromOverlay migrated from
// cmd/gateway/unified_routing_engine_cross_protocol.go's
// getClientCountryForCrossProtocol (OpenVPN branch). SQL preserved
// verbatim including the ::text cast on real_address and the
// LEFT JOIN to openvpn_overlay_client_peers that surfaces a stored
// country code when one exists.
func (r *OpenVPNSQL) GetClientLastSeenAndCountryFromOverlay(ctx context.Context, clientID int) (sql.NullString, sql.NullString, error) {
	var lastSeenIP, country sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT split_part(c.real_address::text, '/', 1), COALESCE(ocp.client_country_code, '')
		FROM openvpn_clients c
		LEFT JOIN openvpn_overlay_client_peers ocp ON c.id = ocp.openvpn_client_id
		WHERE c.id = $1
	`, clientID).Scan(&lastSeenIP, &country)
	return lastSeenIP, country, err
}

// HealthyOverlayExitsInRegionRows migrated from
// cmd/gateway/unified_routing_engine.go's getOpenVPNExitsInRegion.
// SQL preserved verbatim including the array-membership JOIN to
// overlay_exit_regions.
func (r *OpenVPNSQL) HealthyOverlayExitsInRegionRows(ctx context.Context, agentID, regionCode string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			e.id,
			e.exit_name,
			e.country_code,
			e.city,
			e.latency_ms,
			e.health_status,
			e.provider_id,
			e.network_namespace,
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			e.tunnel_ip
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		JOIN overlay_exit_regions r ON e.country_code = ANY(r.country_codes)
		WHERE p.agent_id = $1
		  AND r.region_code = $2
		  AND e.is_active = true
		  AND e.health_status IN ('healthy', 'degraded')
		  AND COALESCE(e.dns_only, false) = false
		ORDER BY e.latency_ms ASC NULLS LAST
	`, agentID, regionCode)
}

// HealthyOverlayExitByCountryRow migrated from
// cmd/gateway/unified_routing_engine.go's findOpenVPNExitByCountry.
// SQL preserved verbatim. Distinct from
// WireGuardRepository.HealthyOverlayProviderPeerByCountryRow because
// the SELECT projection differs (OpenVPN exits expose namespace and
// veth_* fields the WG exits don't have).
func (r *OpenVPNSQL) HealthyOverlayExitByCountryRow(ctx context.Context, agentID, countryCode string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			e.id,
			e.exit_name,
			e.country_code,
			e.city,
			e.latency_ms,
			e.health_status,
			e.provider_id,
			e.network_namespace,
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			e.tunnel_ip
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		  AND UPPER(COALESCE(NULLIF(TRIM(e.geo_country_code), ''), e.country_code)) = UPPER($2)
		  AND e.is_active = true
		  AND e.health_status = 'healthy'
		  -- Never auto-bind a DNS-only exit as a client's default route: it forwards
		  -- DNS and nothing else, so the client resolves names and loads nothing.
		  AND COALESCE(e.dns_only, false) = false
		ORDER BY e.latency_ms ASC NULLS LAST
		LIMIT 1
	`, agentID, countryCode)
}

// AllOverlayExitsForUIRows migrated from
// cmd/gateway/unified_routing_engine.go's getAllOpenVPNExitsForUI. SQL
// preserved verbatim including the additional COALESCE columns for
// is_active and dns_only used for UI status rendering. No health
// filter -- the UI dropdown shows every exit. Strict contract: do
// NOT call from auto-selection paths.
func (r *OpenVPNSQL) AllOverlayExitsForUIRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			e.id,
			e.exit_name,
			e.country_code,
			e.city,
			e.latency_ms,
			e.health_status,
			e.provider_id,
			e.network_namespace,
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			e.tunnel_ip,
			COALESCE(e.is_active, false),
			COALESCE(e.dns_only, false)
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		ORDER BY e.exit_name ASC
	`, agentID)
}

// ListTwinEntitiesByInterfaceRows returns the twin pairing keys
// (id, name, identity) for one OpenVPN interface, consumed by
// cmd/gateway/twin_autosync.go's listTwinEntities (openvpn branch).
//
// The third column is the rename-stable identity used by
// matchTwinEntity's fallback: certificate_serial is copied verbatim
// onto the clone row at clone time, so it is identical on source and
// clone and survives a client_name rename. (certificate_fingerprint is
// deliberately NOT used here — it is NULL on the clone row.) Without a
// stable identity a renamed source client would no longer match its
// clone by name, and the engine would re-clone a duplicate.
func (r *OpenVPNSQL) ListTwinEntitiesByInterfaceRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, COALESCE(client_name, ''), COALESCE(certificate_serial, '') FROM openvpn_clients
		 WHERE interface_id = $1 AND COALESCE(pending_deletion, false) = false
	`, interfaceID)
}

// SyncClientFieldsToClone migrated from
// cmd/gateway/twin_autosync.go's syncOpenVPNClientFields.
//
// static_ip and ccd_config are deliberately NOT in this statement even
// though they are user-authored: both carry addresses out of the source
// interface's subnet, and the clone lives on its own subnet (they are
// rebased by rehomeOpenVPNClientToTarget at clone time). A verbatim copy
// would re-inject the source subnet's ifconfig-push address into the
// clone's CCD, and — because the clone's rebased value can never equal the
// source's — the IS DISTINCT FROM guard would fire on every reconcile and
// rewrite the CCD forever. They are written by SetClientRehomedFields
// from values the caller rebased onto the clone's networks.
func (r *OpenVPNSQL) SyncClientFieldsToClone(ctx context.Context, srcClientID, cloneClientID int) (bool, error) {
	// client_name is synced (display-name propagation, issue #10). It is
	// no longer the twin match key — matchTwinEntity now pairs by
	// certificate_serial (see ListTwinEntitiesByInterfaceRows) — so
	// copying the source's renamed client_name onto the clone is safe and
	// does not orphan the pairing. Per-interface uniqueness holds: source
	// names are unique on the source interface and clones mirror 1:1.
	res, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients AS c SET
			client_name               = s.client_name,
			push_routes               = s.push_routes,
			iroute                    = s.iroute,
			push_reset                = s.push_reset,
			ifconfig_push_netmask     = s.ifconfig_push_netmask,
			persistent_tunnel         = s.persistent_tunnel,
			user_id                   = s.user_id,
			client_country_code       = s.client_country_code,
			client_type               = s.client_type,
			expires_at                = s.expires_at,
			certificate_revoked       = s.certificate_revoked,
			certificate_revoked_at    = s.certificate_revoked_at,
			certificate_revoked_reason = s.certificate_revoked_reason,
			updated_at                = now()
		FROM openvpn_clients AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.client_name               IS DISTINCT FROM s.client_name               OR
			c.push_routes               IS DISTINCT FROM s.push_routes               OR
			c.iroute                    IS DISTINCT FROM s.iroute                    OR
			c.push_reset                IS DISTINCT FROM s.push_reset                OR
			c.ifconfig_push_netmask     IS DISTINCT FROM s.ifconfig_push_netmask     OR
			c.persistent_tunnel         IS DISTINCT FROM s.persistent_tunnel         OR
			c.user_id                   IS DISTINCT FROM s.user_id                   OR
			c.client_country_code       IS DISTINCT FROM s.client_country_code       OR
			c.client_type               IS DISTINCT FROM s.client_type               OR
			c.expires_at                IS DISTINCT FROM s.expires_at                OR
			c.certificate_revoked       IS DISTINCT FROM s.certificate_revoked       OR
			c.certificate_revoked_at    IS DISTINCT FROM s.certificate_revoked_at    OR
			c.certificate_revoked_reason IS DISTINCT FROM s.certificate_revoked_reason
		)`, cloneClientID, srcClientID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SetClientRehomedFields writes the two address-bearing per-client text
// fields the caller rebased from the source subnet onto the clone's own
// subnet (static_ip, ccd_config). Guarded so a converged clone reports
// changed=false and triggers no CCD rewrite on the periodic backstop.
func (r *OpenVPNSQL) SetClientRehomedFields(ctx context.Context, cloneClientID int, staticIP, ccdConfig sql.NullString) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients SET
			static_ip  = $2,
			ccd_config = $3,
			updated_at = now()
		WHERE id = $1 AND (
			static_ip  IS DISTINCT FROM $2 OR
			ccd_config IS DISTINCT FROM $3
		)`, cloneClientID, staticIP, ccdConfig)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SyncBypassNetworksToClone mirrors the source client's peer_bypass_networks
// rows (both bypass- and excluded-type) onto the clone client. It first
// checks whether the two sets actually differ — so the periodic twin
// backstop does not rewrite the clone's CCD every cycle — and only when they
// differ clears the clone's rows and copies the source's verbatim (network_type
// preserved) in a single transaction. Returns true when a change was applied.
//
// The keying column is openvpn_client_id: peer_bypass_networks is shared with
// WireGuard peers (peer_id) and only the openvpn_client_id partial-unique index
// covers OpenVPN rows. The table has no description and no updated_at column,
// so the IPSec sibling's column list must not be reused here. network_type is
// nullable on legacy rows, hence the COALESCE in the diff (matching
// ClientBypassNetworksByTypeRows).
func (r *OpenVPNSQL) SyncBypassNetworksToClone(ctx context.Context, srcClientID, cloneClientID int) (bool, error) {
	var differs bool
	if err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			(SELECT network, COALESCE(network_type, 'bypass'), enabled, priority
			   FROM peer_bypass_networks WHERE openvpn_client_id = $1
			 EXCEPT
			 SELECT network, COALESCE(network_type, 'bypass'), enabled, priority
			   FROM peer_bypass_networks WHERE openvpn_client_id = $2)
			UNION ALL
			(SELECT network, COALESCE(network_type, 'bypass'), enabled, priority
			   FROM peer_bypass_networks WHERE openvpn_client_id = $2
			 EXCEPT
			 SELECT network, COALESCE(network_type, 'bypass'), enabled, priority
			   FROM peer_bypass_networks WHERE openvpn_client_id = $1)
		)`, srcClientID, cloneClientID).Scan(&differs); err != nil {
		return false, err
	}
	if !differs {
		return false, nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM peer_bypass_networks WHERE openvpn_client_id = $1`, cloneClientID); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (openvpn_client_id, network, enabled, priority, network_type, created_at)
		SELECT $1, network, enabled, priority, COALESCE(network_type, 'bypass'), now()
		FROM peer_bypass_networks WHERE openvpn_client_id = $2`, cloneClientID, srcClientID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// SyncInterfaceFieldsToClone reconciles the user-authored server settings of a
// twinned openvpn_interfaces row onto its clone, guarded by IS DISTINCT FROM so
// a converged twin reports changed=false and triggers no agent re-deploy.
//
// push_dns and push_routes are deliberately absent: the gateway prepends the
// OWNING agent's dns_ipv4_primary to them (resolveOpenVPNPushDNS) and the agent
// writes the resolved lists back on config-sync (UpsertInterfaceFromSync), so a
// verbatim compare against the source would differ forever and redeploy on every
// tick. They are reconciled agent-DNS-normalized via Get/SetInterfacePushSets.
// Also excluded: identity (agent_id, interface_name), re-homed addressing
// (listen_port/address, server_network*), PKI and secrets (ca_id, server_cert,
// server_key_encrypted, dh_params, tls_*_key, management_password_encrypted),
// agent-side paths and runtime state (config_file_*, log_file, status_file,
// status, process_id, systemd_enabled), the re-homed overlay provider reference,
// and interface_type/role/mode (a role flip rewires MTU, redirect-gateway and
// namespace routing on a live clone — it needs its own re-home, not a column copy).
//
// tun_mtu is deliberately NOT synced, for the same reason the WireGuard interface
// sync excludes mtu: MTU is a PER-HOST property, not a twinned server setting. The
// path from each agent to its clients has its own PMTU, so the operator tunes it per
// host (live proof on the WG side: wgShield2 sits at 1340 against a source of 1420).
// The OpenVPN twins happen to agree today (source ovnShield1 and all three clones
// ovnShield2/ovnShield3/ovnShieldUS are at 1320), so copying it is a no-op right now
// — which is exactly what makes it a trap: the first per-host tune would be reverted
// by the next reconcile tick and re-reverted forever. Not a storm today, a storm the
// day someone tunes it. Excluded on purpose, consistent with the WireGuard decision.
func (r *OpenVPNSQL) SyncInterfaceFieldsToClone(ctx context.Context, srcID, cloneID int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_interfaces AS c SET
			protocol                 = s.protocol,
			device_type              = s.device_type,
			topology                 = s.topology,
			push_options             = s.push_options,
			crl_verify               = s.crl_verify,
			auth_type                = s.auth_type,
			auth_user_pass_verify    = s.auth_user_pass_verify,
			auth_user_pass_optional  = s.auth_user_pass_optional,
			username_as_common_name  = s.username_as_common_name,
			cipher                   = s.cipher,
			auth_digest              = s.auth_digest,
			tls_version_min          = s.tls_version_min,
			tls_cipher               = s.tls_cipher,
			tls_mode                 = s.tls_mode,
			keepalive_interval       = s.keepalive_interval,
			keepalive_timeout        = s.keepalive_timeout,
			max_clients              = s.max_clients,
			duplicate_cn             = s.duplicate_cn,
			client_to_client         = s.client_to_client,
			compress                 = s.compress,
			log_verbosity            = s.log_verbosity,
			status_interval          = s.status_interval,
			client_connect_script    = s.client_connect_script,
			client_disconnect_script = s.client_disconnect_script,
			up_script                = s.up_script,
			down_script              = s.down_script,
			learn_address_script     = s.learn_address_script,
			autostart                = s.autostart,
			enable_rotation          = s.enable_rotation,
			overlay_routing_policy   = s.overlay_routing_policy,
			persist_key              = s.persist_key,
			persist_tun              = s.persist_tun,
			description              = s.description,
			updated_at               = now()
		FROM openvpn_interfaces AS s
		WHERE c.id = $1 AND s.id = $2 AND (
			c.protocol                 IS DISTINCT FROM s.protocol                 OR
			c.device_type              IS DISTINCT FROM s.device_type              OR
			c.topology                 IS DISTINCT FROM s.topology                 OR
			c.push_options             IS DISTINCT FROM s.push_options             OR
			c.crl_verify               IS DISTINCT FROM s.crl_verify               OR
			c.auth_type                IS DISTINCT FROM s.auth_type                OR
			c.auth_user_pass_verify    IS DISTINCT FROM s.auth_user_pass_verify    OR
			c.auth_user_pass_optional  IS DISTINCT FROM s.auth_user_pass_optional  OR
			c.username_as_common_name  IS DISTINCT FROM s.username_as_common_name  OR
			c.cipher                   IS DISTINCT FROM s.cipher                   OR
			c.auth_digest              IS DISTINCT FROM s.auth_digest              OR
			c.tls_version_min          IS DISTINCT FROM s.tls_version_min          OR
			c.tls_cipher               IS DISTINCT FROM s.tls_cipher               OR
			c.tls_mode                 IS DISTINCT FROM s.tls_mode                 OR
			c.keepalive_interval       IS DISTINCT FROM s.keepalive_interval       OR
			c.keepalive_timeout        IS DISTINCT FROM s.keepalive_timeout        OR
			c.max_clients              IS DISTINCT FROM s.max_clients              OR
			c.duplicate_cn             IS DISTINCT FROM s.duplicate_cn             OR
			c.client_to_client         IS DISTINCT FROM s.client_to_client         OR
			c.compress                 IS DISTINCT FROM s.compress                 OR
			c.log_verbosity            IS DISTINCT FROM s.log_verbosity            OR
			c.status_interval          IS DISTINCT FROM s.status_interval          OR
			c.client_connect_script    IS DISTINCT FROM s.client_connect_script    OR
			c.client_disconnect_script IS DISTINCT FROM s.client_disconnect_script OR
			c.up_script                IS DISTINCT FROM s.up_script                OR
			c.down_script              IS DISTINCT FROM s.down_script              OR
			c.learn_address_script     IS DISTINCT FROM s.learn_address_script     OR
			c.autostart                IS DISTINCT FROM s.autostart                OR
			c.enable_rotation          IS DISTINCT FROM s.enable_rotation          OR
			c.overlay_routing_policy   IS DISTINCT FROM s.overlay_routing_policy   OR
			c.persist_key              IS DISTINCT FROM s.persist_key              OR
			c.persist_tun              IS DISTINCT FROM s.persist_tun              OR
			c.description              IS DISTINCT FROM s.description
		)`, cloneID, srcID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// GetInterfacePushSets returns push_dns, push_routes and the owning agent of one
// interface. Both push sets are agent-polluted (the gateway prepends the owning
// agent's resolver and the agent emits a matching host route), so the caller must
// normalize them against the two agents' DNS before comparing source and clone.
func (r *OpenVPNSQL) GetInterfacePushSets(ctx context.Context, interfaceID int) ([]string, []string, string, error) {
	var pushDNS, pushRoutes []string
	var agentID string
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(push_dns, '{}'), COALESCE(push_routes, '{}'), agent_id
		FROM openvpn_interfaces WHERE id = $1
	`, interfaceID).Scan(pq.Array(&pushDNS), pq.Array(&pushRoutes), &agentID)
	if err != nil {
		return nil, nil, "", err
	}
	return pushDNS, pushRoutes, agentID, nil
}

// SetInterfacePushSets writes the already-normalized push sets onto the clone.
// Guarded so an unchanged clone reports changed=false: an unguarded write would
// fight the agent's config-sync write-back and redeploy the twin on every tick.
func (r *OpenVPNSQL) SetInterfacePushSets(ctx context.Context, cloneID int, pushDNS, pushRoutes []string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_interfaces SET
			push_dns    = $2,
			push_routes = $3,
			updated_at  = now()
		WHERE id = $1 AND (
			COALESCE(push_dns, '{}')    IS DISTINCT FROM $2::text[] OR
			COALESCE(push_routes, '{}') IS DISTINCT FROM $3::text[]
		)`, cloneID, pq.Array(pushDNS), pq.Array(pushRoutes))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// openvpnCloneRoutingRule is the source client's enabled peer_routing_rules row,
// as far as it is syncable onto a clone.
type openvpnCloneRoutingRule struct {
	routingPolicy      sql.NullString
	roundRobinRegion   sql.NullString
	roundRobinInterval sql.NullInt64
	clientProtocol     string
	exitProtocol       string
	protocolPreference string
	priority           int64
	providerPeerID     sql.NullInt64
	openvpnExitID      sql.NullInt64
	ipsecOverlayExitID sql.NullInt64
}

// loadSourceRoutingRule reads the source client's ENABLED routing rule. The
// partial unique index idx_peer_routing_rules_unique_openvpn guarantees at most
// one such row. found=false means the source has no rule to propagate.
func (r *OpenVPNSQL) loadSourceRoutingRule(ctx context.Context, srcClientID int) (openvpnCloneRoutingRule, bool, error) {
	var s openvpnCloneRoutingRule
	err := r.db.QueryRowContext(ctx, `
		SELECT routing_policy,
		       round_robin_region,
		       round_robin_interval_seconds,
		       COALESCE(client_protocol, 'openvpn'),
		       COALESCE(exit_protocol, 'wireguard'),
		       COALESCE(protocol_preference, 'any'),
		       COALESCE(priority, 0),
		       routing_provider_peer_id,
		       openvpn_exit_id,
		       ipsec_overlay_exit_id
		FROM peer_routing_rules
		 WHERE openvpn_client_id = $1 AND enabled = true
		 ORDER BY id ASC
		 LIMIT 1`, srcClientID).Scan(
		&s.routingPolicy, &s.roundRobinRegion, &s.roundRobinInterval,
		&s.clientProtocol, &s.exitProtocol, &s.protocolPreference, &s.priority,
		&s.providerPeerID, &s.openvpnExitID, &s.ipsecOverlayExitID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return s, false, nil
	}
	if err != nil {
		return s, false, err
	}
	return s, true, nil
}

// resolveCloneProviderInterface answers the question the FK actually asks:
// peer_routing_rules.server_interface_id references wireguard_interfaces(id), and
// for an OpenVPN client rule the live data holds the OWNING AGENT's overlay
// PROVIDER interface (wgVPNProviders*, interface_role='overlay_providers') -- never
// an openvpn_interfaces.id, which is what the previous revision inserted and what
// made every insert die on a foreign-key violation.
//
// It resolves that ID by the SAME rule the connect-time writer uses, so the twin
// reconciler and the live selection path can never disagree about the value of one
// column. The connect-time path (GetClientProviderInterfaceID -> HandleSelectExit ->
// UpsertClientRoutingRule*Exit) reads the parent interface's EXPLICIT
// openvpn_interfaces.overlay_provider_interface_id. This resolver therefore prefers
// that column too, and only falls back to the by-agent lookup when it is NULL. Two
// different rules for one column is how drift is born: the reconciler would keep
// rewriting server_interface_id to the value the writer does not use, and the guard
// would fire every tick.
//
// The explicit column has NO foreign key, so it is validated before it is trusted:
// it counts only when it really names a wireguard_interfaces row with
// interface_role='overlay_providers' on the CLONE's own agent. server_interface_id
// IS FK-checked against wireguard_interfaces(id), and pointing it at a foreign
// agent's interface is precisely the class of bug this wave is closing -- an
// unvalidated hint must not be able to reintroduce it.
//
// The fallback's tie-break (ORDER BY id ASC LIMIT 1) mirrors the existing
// GetDefaultOverlayProviderInterfaceRow lookup; live data has exactly one
// overlay_providers interface per agent, so the tie-break never actually fires.
// Live data also has the two rules agreeing on every OpenVPN interface that has the
// column set (ovnShield1->2939, ovnShield2->188701, ovnShield3->358251,
// ovnShieldUS->355452), so this change is a no-op on today's rows and a divergence
// guard on tomorrow's.
func (r *OpenVPNSQL) resolveCloneProviderInterface(ctx context.Context, cloneInterfaceID int) (int, string, error) {
	var agentID string
	var providerInterfaceID sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT o.agent_id,
		       COALESCE(
		           (SELECT w.id FROM wireguard_interfaces w
		             WHERE w.id = o.overlay_provider_interface_id
		               AND w.agent_id = o.agent_id
		               AND w.interface_role = 'overlay_providers'),
		           (SELECT w2.id FROM wireguard_interfaces w2
		             WHERE w2.agent_id = o.agent_id
		               AND w2.interface_role = 'overlay_providers'
		             ORDER BY w2.id ASC
		             LIMIT 1)
		       )
		  FROM openvpn_interfaces o
		 WHERE o.id = $1`, cloneInterfaceID).Scan(&agentID, &providerInterfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", fmt.Errorf("clone openvpn interface %d does not exist", cloneInterfaceID)
	}
	if err != nil {
		return 0, "", err
	}
	if !providerInterfaceID.Valid {
		// server_interface_id is NOT NULL and FK-checked: without a provider
		// interface on the clone's agent no rule can legally be written. Fail
		// loudly so the caller's failure counter marks the sync 'error' --
		// silently writing no rule is how this class of bug hides.
		return 0, "", fmt.Errorf(
			"clone agent %s has no overlay_providers interface: cannot write a peer_routing_rules row for openvpn interface %d",
			agentID, cloneInterfaceID)
	}
	return int(providerInterfaceID.Int64), agentID, nil
}

// remapExitToCloneAgent re-resolves one exit binding onto the clone's agent. Exit
// IDs are interface-scoped: the source's ID names a row on the SOURCE agent, so
// copying it verbatim points the clone at a foreign row (or, for the FK-less
// openvpn_exit_id, at a dangling one). Each exit is matched by its natural key on
// the clone's agent; if no counterpart exists the column is left NULL and the miss
// is logged, rather than writing an ID that does not belong to the clone.
func (r *OpenVPNSQL) remapExitToCloneAgent(ctx context.Context, query, kind string, srcID sql.NullInt64, agentID string, cloneClientID int) (sql.NullInt64, error) {
	if !srcID.Valid {
		return sql.NullInt64{}, nil
	}
	var mapped sql.NullInt64
	err := r.db.QueryRowContext(ctx, query, srcID.Int64, agentID).Scan(&mapped)
	key := fmt.Sprintf("openvpn|%d|%s|%d|%s", cloneClientID, kind, srcID.Int64, agentID)
	if errors.Is(err, sql.ErrNoRows) {
		logTwinSyncMiss(key, true,
			"[TwinSync] openvpn client %d: %s %d has no counterpart on clone agent %s -- leaving the binding NULL (the clone's optimizer selects on connect)",
			cloneClientID, kind, srcID.Int64, agentID)
		return sql.NullInt64{}, nil
	}
	if err != nil {
		return sql.NullInt64{}, err
	}
	logTwinSyncMiss(key, false, "")
	return mapped, nil
}

// The three exit-remap lookups. Each takes ($1 = source exit ID, $2 = clone agent)
// and returns the same exit as owned by the clone's agent. A same-agent clone
// self-matches, so the remap is an identity there and the sync stays a no-op.
const (
	// A provider exit peer lives on an overlay_providers WG interface; public_key
	// is its identity across agents.
	remapProviderPeerToAgentSQL = `
		SELECT p2.id
		  FROM wireguard_peers p1
		  JOIN wireguard_peers p2 ON p2.public_key = p1.public_key
		  JOIN wireguard_interfaces w2 ON w2.id = p2.interface_id
		 WHERE p1.id = $1
		   AND w2.agent_id = $2
		   AND w2.interface_role = 'overlay_providers'
		 ORDER BY p2.id ASC
		 LIMIT 1`

	// openvpn_overlay_exits.interface_id -> openvpn_interfaces(id) -> agent_id.
	remapOpenVPNExitToAgentSQL = `
		SELECT e2.id
		  FROM openvpn_overlay_exits e1
		  JOIN openvpn_overlay_exits e2
		    ON e2.exit_name = e1.exit_name AND e2.provider_id = e1.provider_id
		  JOIN openvpn_interfaces o2 ON o2.id = e2.interface_id
		 WHERE e1.id = $1
		   AND o2.agent_id = $2
		 ORDER BY e2.id ASC
		 LIMIT 1`

	// ipsec_overlay_exits.interface_id -> ipsec_interfaces(id) -> agent_id.
	remapIPSecExitToAgentSQL = `
		SELECT e2.id
		  FROM ipsec_overlay_exits e1
		  JOIN ipsec_overlay_exits e2
		    ON e2.exit_name = e1.exit_name AND e2.provider_id = e1.provider_id
		  JOIN ipsec_interfaces i2 ON i2.id = e2.interface_id
		 WHERE e1.id = $1
		   AND i2.agent_id = $2
		 ORDER BY e2.id ASC
		 LIMIT 1`
)

// SyncRoutingRuleToClone reconciles the clone client's peer_routing_rules row from
// the source client's enabled rule. Upsert-only: when the source has no enabled
// rule the clone's rule is LEFT ALONE (deleting routing state by "absent from
// desired" broke production in v0.9.0.12).
//
// server_interface_id is resolved to the CLONE AGENT's overlay_providers WireGuard
// interface -- it is FK-checked against wireguard_interfaces(id), so the
// openvpn_interfaces.id the previous revision wrote there raised a foreign-key
// violation on every single insert.
//
// The exit bindings are re-mapped onto the clone's agent and are SEEDED on insert,
// but only re-synced on update while routing_policy = 'manual' AND at least one of
// them actually resolved on the clone's agent (a manual pin that resolves to
// nothing is not an instruction to clear the clone's exit -- routing state is never
// deleted by "absent from desired", which broke production in v0.9.0.12). Under the
// auto-select policies (geo_nearest, lowest_latency, round_robin) the clone's own
// optimizer owns those columns; rewriting them from the source on every tick would
// fight the optimizer and redeploy the twin forever. The round-robin runtime cursor
// (round_robin_last_rotation, round_robin_current_index) is likewise the clone's own
// state, ipsec_connection_id belongs to the IPSec-client rule variant, and
// peer_country_code belongs to the interface-scoped country-rule variant.
//
// exit_protocol is NOT copied from the source at all. It is DERIVED, in Go, from
// whichever exit binding this statement actually writes ON the clone, with the
// routing engine's own precedence (routing_provider_peer_id -> 'wireguard', else
// openvpn_exit_id -> 'openvpn', else NULL -- the order
// GetPeerRoutingAssignmentRow reads them in), and it is written only where that
// binding is written.
//
// exit_protocol is a RESTATEMENT of the binding, not independent user intent:
// every selection writer stamps it as a literal consequence of the binding it just
// made -- UpsertClientRoutingRuleWGExit writes 'wireguard' next to
// routing_provider_peer_id and NULLs openvpn_exit_id, UpsertClientRoutingRuleOVExit
// does the mirror image. Copying it from the source while gating the BINDING behind
// routing_policy='manual' let the two drift apart: a non-manual clone rule declared
// exit_protocol='openvpn' while its real binding was a WireGuard exit its own
// optimizer had chosen. The declared protocol then contradicts the binding the
// engine actually routes by -- and it is the declared one that is the lie.
//
// Deriving it makes that state unrepresentable, and it is the option that keeps the
// reconcile a no-op in steady state: under an auto-select policy neither the binding
// NOR exit_protocol is written on update, so the reconciler cannot fight the clone's
// optimizer (which owns both, and which re-derives exit_protocol from the exit IT
// picked -- live: 153 enabled geo_nearest/lowest_latency rules split 97 'wireguard'
// / 56 'openvpn', so the source's value is genuinely not the clone's). Under 'manual'
// the whole exit triple IS the user's pin and is written from the source's remapped
// bindings -- and the derived exit_protocol travels with it, in the same statement,
// describing exactly the binding that was just written.
func (r *OpenVPNSQL) SyncRoutingRuleToClone(ctx context.Context, srcClientID, cloneClientID, cloneInterfaceID int) (bool, error) {
	src, found, err := r.loadSourceRoutingRule(ctx, srcClientID)
	if err != nil {
		return false, err
	}
	if !found {
		// Nothing authored on the source: never delete what the clone has.
		return false, nil
	}

	providerInterfaceID, cloneAgentID, err := r.resolveCloneProviderInterface(ctx, cloneInterfaceID)
	if err != nil {
		return false, err
	}

	providerPeerID, err := r.remapExitToCloneAgent(ctx, remapProviderPeerToAgentSQL,
		"provider exit peer", src.providerPeerID, cloneAgentID, cloneClientID)
	if err != nil {
		return false, err
	}
	openvpnExitID, err := r.remapExitToCloneAgent(ctx, remapOpenVPNExitToAgentSQL,
		"openvpn overlay exit", src.openvpnExitID, cloneAgentID, cloneClientID)
	if err != nil {
		return false, err
	}
	ipsecExitID, err := r.remapExitToCloneAgent(ctx, remapIPSecExitToAgentSQL,
		"ipsec overlay exit", src.ipsecOverlayExitID, cloneAgentID, cloneClientID)
	if err != nil {
		return false, err
	}

	// Only 'manual' pins an exit by user intent; every other policy hands the
	// binding to the clone's own exit optimizer. And a manual pin whose exit does
	// not exist on the clone's agent (nothing remapped) is NOT an instruction to
	// clear the clone's binding: routing state is never deleted by "absent from
	// desired" (v0.9.0.12). So the exit columns are only dictated by the source
	// when the policy is manual AND at least one binding actually resolved.
	pinned := src.routingPolicy.Valid && src.routingPolicy.String == "manual" &&
		(providerPeerID.Valid || openvpnExitID.Valid || ipsecExitID.Valid)

	// exit_protocol is DERIVED from the binding that is actually written on the
	// CLONE, never copied from the source -- see the doc comment. The precedence is
	// the routing engine's own (GetPeerRoutingAssignmentRow reads
	// routing_provider_peer_id first, then openvpn_exit_id), so the stored value can
	// never contradict the binding the engine routes by. An IPSec-exit binding has
	// no exit_protocol value to pair with (the CHECK admits only 'wireguard' and
	// 'openvpn'), and an unresolvable binding leaves it NULL -- which is exactly how
	// the engine spells "no exit selected".
	exitProtocol := sql.NullString{}
	switch {
	case providerPeerID.Valid:
		exitProtocol = sql.NullString{String: "wireguard", Valid: true}
	case openvpnExitID.Valid:
		exitProtocol = sql.NullString{String: "openvpn", Valid: true}
	}

	// One upsert. The arbiter is the partial unique index
	// idx_peer_routing_rules_unique_openvpn -- its predicate is repeated verbatim,
	// without which Postgres refuses to match a partial index. Because the arbiter
	// keys on openvpn_client_id alone, a clone rule that already sits on some other
	// server_interface_id is UPDATED in place (and its FK repaired) instead of being
	// duplicated. The DO UPDATE ... WHERE guard makes a converged twin report
	// changed=false and perform zero writes.
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules (
			server_interface_id, openvpn_client_id, routing_provider_peer_id, openvpn_exit_id,
			ipsec_overlay_exit_id, routing_policy, round_robin_region, round_robin_interval_seconds,
			client_protocol, exit_protocol, protocol_preference, priority,
			enabled, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, true, now(), now())
		ON CONFLICT (openvpn_client_id) WHERE openvpn_client_id IS NOT NULL AND enabled = true
		DO UPDATE SET
			server_interface_id          = EXCLUDED.server_interface_id,
			routing_policy               = EXCLUDED.routing_policy,
			round_robin_region           = EXCLUDED.round_robin_region,
			round_robin_interval_seconds = EXCLUDED.round_robin_interval_seconds,
			client_protocol              = EXCLUDED.client_protocol,
			protocol_preference          = EXCLUDED.protocol_preference,
			priority                     = EXCLUDED.priority,
			exit_protocol                = CASE WHEN $13 THEN EXCLUDED.exit_protocol
			                                    ELSE peer_routing_rules.exit_protocol END,
			routing_provider_peer_id     = CASE WHEN $13 THEN EXCLUDED.routing_provider_peer_id
			                                    ELSE peer_routing_rules.routing_provider_peer_id END,
			openvpn_exit_id              = CASE WHEN $13 THEN EXCLUDED.openvpn_exit_id
			                                    ELSE peer_routing_rules.openvpn_exit_id END,
			ipsec_overlay_exit_id        = CASE WHEN $13 THEN EXCLUDED.ipsec_overlay_exit_id
			                                    ELSE peer_routing_rules.ipsec_overlay_exit_id END,
			updated_at                   = now()
		WHERE (
			peer_routing_rules.server_interface_id          IS DISTINCT FROM EXCLUDED.server_interface_id          OR
			peer_routing_rules.routing_policy               IS DISTINCT FROM EXCLUDED.routing_policy               OR
			peer_routing_rules.round_robin_region           IS DISTINCT FROM EXCLUDED.round_robin_region           OR
			peer_routing_rules.round_robin_interval_seconds IS DISTINCT FROM EXCLUDED.round_robin_interval_seconds OR
			peer_routing_rules.client_protocol              IS DISTINCT FROM EXCLUDED.client_protocol              OR
			peer_routing_rules.protocol_preference          IS DISTINCT FROM EXCLUDED.protocol_preference          OR
			peer_routing_rules.priority                     IS DISTINCT FROM EXCLUDED.priority                     OR
			($13 AND (
				peer_routing_rules.exit_protocol            IS DISTINCT FROM EXCLUDED.exit_protocol            OR
				peer_routing_rules.routing_provider_peer_id IS DISTINCT FROM EXCLUDED.routing_provider_peer_id OR
				peer_routing_rules.openvpn_exit_id          IS DISTINCT FROM EXCLUDED.openvpn_exit_id          OR
				peer_routing_rules.ipsec_overlay_exit_id    IS DISTINCT FROM EXCLUDED.ipsec_overlay_exit_id
			))
		)`,
		providerInterfaceID, cloneClientID, providerPeerID, openvpnExitID,
		ipsecExitID, src.routingPolicy, src.roundRobinRegion, src.roundRobinInterval,
		src.clientProtocol, exitProtocol, src.protocolPreference, src.priority,
		pinned)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SyncPoolAssignmentsToClone mirrors the source interface's exit-pool
// assignments onto the clone. Diffs first so a converged twin performs zero
// writes. pool_id is copied verbatim — exit_pools is gateway-global, not
// agent-scoped, which is what the create path (copyInterfacePoolAssignmentsForType)
// already relies on. The per-side counters (total_traffic_bytes, selection_count,
// last_used_at) are not copied: they are telemetry of the clone's own traffic.
func (r *OpenVPNSQL) SyncPoolAssignmentsToClone(ctx context.Context, srcInterfaceID, cloneInterfaceID int) (bool, error) {
	var differs bool
	if err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			(SELECT pool_id, priority, weight, traffic_percent, enabled,
			        match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $1 AND interface_vpn_type = 'openvpn'
			 EXCEPT
			 SELECT pool_id, priority, weight, traffic_percent, enabled,
			        match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $2 AND interface_vpn_type = 'openvpn')
			UNION ALL
			(SELECT pool_id, priority, weight, traffic_percent, enabled,
			        match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $2 AND interface_vpn_type = 'openvpn'
			 EXCEPT
			 SELECT pool_id, priority, weight, traffic_percent, enabled,
			        match_source_nets, match_dest_nets, match_protocols, match_description
			   FROM interface_pool_assignments
			  WHERE interface_id = $1 AND interface_vpn_type = 'openvpn')
		)`, srcInterfaceID, cloneInterfaceID).Scan(&differs); err != nil {
		return false, err
	}
	if !differs {
		return false, nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM interface_pool_assignments
		 WHERE interface_id = $1 AND interface_vpn_type = 'openvpn'`, cloneInterfaceID); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO interface_pool_assignments (
			interface_id, interface_vpn_type, pool_id, priority, weight, traffic_percent, enabled,
			match_source_nets, match_dest_nets, match_protocols, match_description, created_at, updated_at
		)
		SELECT $1, 'openvpn', pool_id, priority, weight, traffic_percent, enabled,
		       match_source_nets, match_dest_nets, match_protocols, match_description, now(), now()
		FROM interface_pool_assignments
		 WHERE interface_id = $2 AND interface_vpn_type = 'openvpn'`, cloneInterfaceID, srcInterfaceID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// GetClientCertPropagationDetailsRow migrated from
// cmd/gateway/twin_autosync.go's propagateOpenVPNCertChangeToTwins
// initial blob load. SQL preserved verbatim including the
// COALESCE-to-empty-string sentinels on certificate_pem and
// private_key_encrypted.
func (r *OpenVPNSQL) GetClientCertPropagationDetailsRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT interface_id, client_name,
		       COALESCE(certificate_pem, ''), COALESCE(private_key_encrypted, ''),
		       certificate_serial, certificate_fingerprint,
		       certificate_issued_at, certificate_expires_at
		FROM openvpn_clients WHERE id = $1`, clientID)
}

// FindClientIDByInterfaceAndNameRow migrated from
// cmd/gateway/twin_autosync.go's per-twin clone-client match
// lookup. SQL preserved verbatim.
func (r *OpenVPNSQL) FindClientIDByInterfaceAndNameRow(ctx context.Context, interfaceID int, clientName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM openvpn_clients
		WHERE interface_id = $1 AND client_name = $2
		LIMIT 1`, interfaceID, clientName)
}

// CopyClientCertColumns migrated from
// cmd/gateway/twin_autosync.go's verbatim cert-column copy. SQL
// preserved verbatim.
func (r *OpenVPNSQL) CopyClientCertColumns(ctx context.Context, certPEM, privKeyEnc string, serial, fingerprint sql.NullString, issuedAt, expiresAt sql.NullTime, cloneClientID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients SET
			certificate_pem         = $1,
			private_key_encrypted   = $2,
			certificate_serial      = $3,
			certificate_fingerprint = $4,
			certificate_issued_at   = $5,
			certificate_expires_at  = $6,
			updated_at              = NOW()
		WHERE id = $7`,
		certPEM, privKeyEnc, serial, fingerprint, issuedAt, expiresAt, cloneClientID)
	return err
}

// GetClientInterfaceIDAndName migrated from
// cmd/gateway/twin_autosync.go's propagateOpenVPNRevokeToTwins
// initial id+name load. SQL preserved verbatim.
func (r *OpenVPNSQL) GetClientInterfaceIDAndName(ctx context.Context, clientID int) (int, string, error) {
	var interfaceID int
	var clientName string
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_id, client_name FROM openvpn_clients WHERE id = $1`,
		clientID).Scan(&interfaceID, &clientName)
	return interfaceID, clientName, err
}

// GetInterfaceNameAndAgentByID migrated from
// cmd/gateway/twin_autosync.go's per-twin clone interface lookup.
// SQL preserved verbatim.
func (r *OpenVPNSQL) GetInterfaceNameAndAgentByID(ctx context.Context, ifaceID int) (string, string, error) {
	var interfaceName, agentID string
	err := r.db.QueryRowContext(ctx,
		`SELECT interface_name, agent_id FROM openvpn_interfaces WHERE id = $1`,
		ifaceID).Scan(&interfaceName, &agentID)
	return interfaceName, agentID, err
}

// EnumerateCloneCAsByTwinChainRows migrated from
// cmd/gateway/twin_autosync.go's propagateOpenVPNCRLToTwins twin-
// chain walker. SQL preserved verbatim including DISTINCT.
func (r *OpenVPNSQL) EnumerateCloneCAsByTwinChainRows(ctx context.Context, srcCAID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT DISTINCT cca.id, cca.agent_id, cca.name
		FROM openvpn_interfaces si
		JOIN interface_twins it ON it.protocol = 'openvpn' AND it.source_interface_id = si.id
		JOIN openvpn_interfaces ci ON ci.id = it.clone_interface_id
		JOIN openvpn_certificate_authorities cca ON cca.id = ci.ca_id
		WHERE si.ca_id = $1`, srcCAID)
}

// CountEnabledInterfacesByAgent migrated from
// cmd/gateway/connect_enrollment_v2_api.go's
// detectAvailableProtocols sniff. SQL preserved verbatim.
func (r *OpenVPNSQL) CountEnabledInterfacesByAgent(ctx context.Context, agentID string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM openvpn_interfaces
		WHERE agent_id = $1 AND status = 'active'
	`, agentID).Scan(&n)
	return n, err
}

// FirstEnabledInterfaceByAgentRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's provisionConnectOpenVPN
// "pick an arbitrary default iface" lookup. SQL preserved verbatim
// including ORDER BY id ASC LIMIT 1 for deterministic selection.
func (r *OpenVPNSQL) FirstEnabledInterfaceByAgentRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, COALESCE(listen_port, 1194), COALESCE(protocol, 'udp')
		FROM openvpn_interfaces
		WHERE agent_id = $1 AND status = 'active'
		ORDER BY id ASC LIMIT 1
	`, agentID)
}

// GetConnectClientByPeerRow migrated from
// cmd/gateway/connect_enrollment_v2_api.go's
// getConnectOpenVPNConfig per-peer client lookup. SQL preserved
// verbatim including the (SELECT peer_name FROM wireguard_peers
// WHERE id=$1) subquery that joins cross-protocol.
func (r *OpenVPNSQL) GetConnectClientByPeerRow(ctx context.Context, peerID int, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.id, COALESCE(i.listen_port, 1194), COALESCE(i.protocol, 'udp'),
		       COALESCE(ac.public_fqdn, COALESCE(ac.public_ipv4, ''))
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON i.id = c.interface_id
		LEFT JOIN agent_configurations ac ON ac.agent_id = i.agent_id
		WHERE c.client_name = (SELECT peer_name FROM wireguard_peers WHERE id = $1)
		  AND i.agent_id = $2
		LIMIT 1
	`, peerID, agentID)
}

// GetAgentIDByClientID migrated from
// cmd/gateway/unified_routing_api.go's getAgentIDForClient OpenVPN
// branch. SQL preserved verbatim.
func (r *OpenVPNSQL) GetAgentIDByClientID(ctx context.Context, clientID int) (string, error) {
	var agentID string
	err := r.db.QueryRowContext(ctx, `
		SELECT i.agent_id
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`, clientID).Scan(&agentID)
	return agentID, err
}

// GetAgentIDAndVirtualAddressByClientID migrated from
// cmd/gateway/unified_routing_api.go's getClientDetailsForRouting
// OpenVPN branch. SQL preserved verbatim including the host()
// function that strips the CIDR mask off virtual_address (inet
// column) and the COALESCE-to-empty-string sentinel.
func (r *OpenVPNSQL) GetAgentIDAndVirtualAddressByClientID(ctx context.Context, clientID int) (string, string, error) {
	var agentID, virtualAddr string
	err := r.db.QueryRowContext(ctx, `
		SELECT i.agent_id, COALESCE(host(c.virtual_address), '')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1
	`, clientID).Scan(&agentID, &virtualAddr)
	return agentID, virtualAddr, err
}

// UpdateRoutingPolicyByClientID migrated from
// cmd/gateway/unified_routing_api.go's
// HandleCrossProtocolUpdatePolicy OpenVPN branch. SQL preserved
// verbatim. Distinct from WireGuardSQL.UpdateRoutingPolicyByPeerID
// because the WHERE-clause column changes (openvpn_client_id vs
// peer_id); the SET clause is byte-identical.
func (r *OpenVPNSQL) UpdateRoutingPolicyByClientID(ctx context.Context, policy, protocolPref string, region, intervalSeconds interface{}, openvpnClientID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_policy = $1,
			protocol_preference = $2,
			round_robin_region = $3,
			round_robin_interval_seconds = $4,
			updated_at = NOW()
		WHERE openvpn_client_id = $5 AND enabled = true
	`, policy, protocolPref, region, intervalSeconds, openvpnClientID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// GetClientForAutoRoutingRow migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// processOpenVPNAutoRouting initial load. SQL preserved verbatim
// including the assigned_ip_ipv6::text cast.
func (r *OpenVPNSQL) GetClientForAutoRoutingRow(ctx context.Context, interfaceName, agentID, commonName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			c.id,
			i.id,
			i.interface_role,
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type,
			COALESCE(i.overlay_routing_policy, 'lowest_latency'),
			c.assigned_ip_ipv6::text
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.interface_name = $1 AND i.agent_id = $2 AND c.certificate_cn = $3
	`, interfaceName, agentID, commonName)
}

// GetClientByCNAndAgentRow migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// processOpenVPNAutoRoutingByCommonName. SQL preserved verbatim
// including ORDER BY updated_at DESC LIMIT 1 disambiguation.
func (r *OpenVPNSQL) GetClientByCNAndAgentRow(ctx context.Context, agentID, commonName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			c.id,
			i.id,
			i.interface_name,
			i.interface_role,
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type,
			COALESCE(i.overlay_routing_policy, 'lowest_latency')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE i.agent_id = $1 AND c.certificate_cn = $2
		ORDER BY c.updated_at DESC
		LIMIT 1
	`, agentID, commonName)
}

// UpdateClientConnectionStatus migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// processOpenVPNAutoRouting status update. SQL preserved verbatim
// including the dual NOW() timestamps on connected_since and
// last_ref.
func (r *OpenVPNSQL) UpdateClientConnectionStatus(ctx context.Context, realAddress, virtualAddress string, clientID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients
		SET is_connected = true,
			real_address = $1,
			virtual_address = $2,
			connected_since = NOW(),
			last_ref = NOW(),
			updated_at = NOW()
		WHERE id = $3
	`, realAddress, virtualAddress, clientID)
	return err
}

// GetClientPushRoutesRow migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// getOpenVPNClientBypassNetworks step 1. SQL preserved verbatim.
func (r *OpenVPNSQL) GetClientPushRoutesRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(push_routes, '{}')
		FROM openvpn_clients
		WHERE id = $1
	`, clientID)
}

// ListInterfaceOverlayBypassNetworksRows migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// getOpenVPNClientBypassNetworks step 2. SQL preserved verbatim
// including the network::text cast.
func (r *OpenVPNSQL) ListInterfaceOverlayBypassNetworksRows(ctx context.Context, interfaceID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network::text
		FROM overlay_bypass_networks
		WHERE interface_id = $1 AND enabled = true
		ORDER BY priority ASC
	`, interfaceID)
}

// ListClientPeerBypassNetworksRows migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// getOpenVPNClientBypassNetworks step 3. SQL preserved verbatim.
func (r *OpenVPNSQL) ListClientPeerBypassNetworksRows(ctx context.Context, clientID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT network
		FROM peer_bypass_networks
		WHERE openvpn_client_id = $1 AND enabled = true
		ORDER BY priority ASC
	`, clientID)
}

// InsertClientEvent migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// storeOpenVPNClientEvent. SQL preserved verbatim including the
// literal NOW() created_at.
func (r *OpenVPNSQL) InsertClientEvent(ctx context.Context, interfaceName, agentID, commonName, eventType, realAddress, virtualAddress string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO openvpn_client_events (
			interface_name, agent_id, common_name, event_type,
			real_address, virtual_address, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, interfaceName, agentID, commonName, eventType, realAddress, virtualAddress)
	return err
}

// InsertOpenVPNAutoRoutingEvent migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// logOpenVPNRoutingEvent. SQL preserved verbatim including the
// 10-col projection. Distinct from
// WireGuardRepository.InsertWireGuardAutoRoutingEvent because the
// OpenVPN variant carries success bool + error_message text columns
// capturing both success and failure paths through the same INSERT.
func (r *OpenVPNSQL) InsertOpenVPNAutoRoutingEvent(ctx context.Context, agentID, eventType string, clientID, exitID int, exitProtocol, routingPolicy, triggerType, clientIP string, success bool, errorMsg string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id,
			event_type,
			openvpn_client_id,
			exit_peer_id,
			exit_protocol,
			routing_policy,
			trigger_type,
			client_ip,
			success,
			error_message,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
	`, agentID, eventType, clientID, exitID, exitProtocol, routingPolicy, triggerType, clientIP, success, errorMsg)
	return err
}

// InsertCrossProtocolRerouteEvent migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// unhealthy-exit reroute log. SQL preserved verbatim including the
// literal 'unhealthy_exit' trigger_type and 'reroute' event_type.
// The peer_id / openvpn_client_id columns receive sql.NullInt64 so
// only the correct one is set based on the client's protocol.
func (r *OpenVPNSQL) InsertCrossProtocolRerouteEvent(ctx context.Context, agentID string, peerID, openvpnClientID sql.NullInt64, exitID int, exitProtocol, routingPolicy string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO routing_events (
			agent_id, peer_id, openvpn_client_id, exit_peer_id, exit_protocol,
			routing_policy, trigger_type, event_type, success, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, 'unhealthy_exit', 'reroute', true, NOW())
	`, agentID, peerID, openvpnClientID, exitID, exitProtocol, routingPolicy)
	return err
}

// ListConnectedOverlayClientsWithoutRoutingRows migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// TriggerMissingOpenVPNRouting. SQL preserved verbatim including
// the LEFT JOIN to peer_routing_rules + WHERE r.id IS NULL filter
// that selects clients without a routing rule.
func (r *OpenVPNSQL) ListConnectedOverlayClientsWithoutRoutingRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			c.id AS client_id,
			c.certificate_cn AS common_name,
			c.real_address,
			c.virtual_address::text,
			i.interface_name,
			i.agent_id,
			COALESCE(i.overlay_routing_policy, 'lowest_latency'),
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		LEFT JOIN peer_routing_rules r ON r.openvpn_client_id = c.id AND r.enabled = true
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND c.is_connected = true
		  AND r.id IS NULL
	`)
}

// ListConnectedOverlayClientsWithRoutingRows migrated from
// cmd/gateway/websocket_openvpn_client_connected_handler.go's
// RepairEmptyOpenVPNRoutingTables. SQL preserved verbatim. Same
// base joins as the "without" variant but with an INNER JOIN to
// peer_routing_rules (clients WITH routing) and the projection adds
// routing_provider_peer_id + exit_protocol.
func (r *OpenVPNSQL) ListConnectedOverlayClientsWithRoutingRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			c.id AS client_id,
			c.certificate_cn AS common_name,
			c.real_address,
			c.virtual_address::text,
			i.interface_name,
			i.agent_id,
			COALESCE(i.overlay_routing_policy, 'lowest_latency'),
			i.overlay_provider_interface_id,
			i.overlay_provider_vpn_type,
			r.routing_provider_peer_id,
			r.exit_protocol
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		JOIN peer_routing_rules r ON r.openvpn_client_id = c.id AND r.enabled = true
		WHERE i.interface_role = 'overlay_clients'
		  AND i.overlay_provider_interface_id IS NOT NULL
		  AND c.is_connected = true
		  AND r.routing_provider_peer_id IS NOT NULL
	`)
}

// GetInterfaceForCloneTargetRow migrated from
// cmd/gateway/peer_clone_move_service.go's loadTargetInterface
// OpenVPN branch. SQL preserved verbatim including the literal ”
// for the address slot (openvpn_interfaces has no address column;
// the cross-protocol row shape requires a 5-col return).
func (r *OpenVPNSQL) GetInterfaceForCloneTargetRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, interface_name, agent_id, '', COALESCE(interface_role, 'server')
		FROM openvpn_interfaces WHERE id = $1`, interfaceID)
}

// --- Digital-twin PKI cloning (peer_clone_move_openvpn_pki.go) ---

// GetOpenVPNCAForCloneRow -- ensureOpenVPNCAForAgent source load. SQL
// preserved verbatim.
func (r *OpenVPNSQL) GetOpenVPNCAForCloneRow(ctx context.Context, srcCAID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT name, agent_id, ca_cert, COALESCE(ca_key_encrypted, ''), crl
		FROM openvpn_certificate_authorities WHERE id = $1`, srcCAID)
}

// FindOpenVPNCAByCertRow -- ensureOpenVPNCAForAgent idempotency check. SQL
// preserved verbatim.
func (r *OpenVPNSQL) FindOpenVPNCAByCertRow(ctx context.Context, targetAgentID, caCertPEM string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, COALESCE(ca_key_encrypted, '') FROM openvpn_certificate_authorities
		WHERE agent_id = $1 AND ca_cert = $2 LIMIT 1`, targetAgentID, caCertPEM)
}

// FindOpenVPNCAByNameRow -- ensureOpenVPNCAForAgent name-clash check. SQL
// preserved verbatim.
func (r *OpenVPNSQL) FindOpenVPNCAByNameRow(ctx context.Context, targetAgentID, name string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM openvpn_certificate_authorities
		WHERE agent_id = $1 AND name = $2 LIMIT 1`, targetAgentID, name)
}

// InsertClonedOpenVPNCARow -- ensureOpenVPNCAForAgent verbatim clone. SQL
// preserved verbatim (RETURNING id).
func (r *OpenVPNSQL) InsertClonedOpenVPNCARow(ctx context.Context, name, targetAgentID, tgtKeyStored string, srcCAID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO openvpn_certificate_authorities
			(name, agent_id, ca_cert, ca_key_encrypted, ca_serial,
			 key_size, digest, days_valid,
			 country, state, locality, organization, organizational_unit,
			 common_name, email, crl, crl_updated_at, crl_next_update,
			 created_at, updated_at)
		SELECT $1, $2, ca_cert, $3, ca_serial,
			 key_size, digest, days_valid,
			 country, state, locality, organization, organizational_unit,
			 common_name, email, crl, crl_updated_at, crl_next_update,
			 NOW(), NOW()
		FROM openvpn_certificate_authorities WHERE id = $4
		RETURNING id`, name, targetAgentID, tgtKeyStored, srcCAID)
}

// GetOpenVPNInterfaceCAIDRow -- cloneOpenVPNPKIForInterface CA-ref load. SQL
// preserved verbatim.
func (r *OpenVPNSQL) GetOpenVPNInterfaceCAIDRow(ctx context.Context, interfaceID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT ca_id FROM openvpn_interfaces WHERE id = $1`, interfaceID)
}

// RepointOpenVPNInterfaceCA -- cloneOpenVPNPKIForInterface ca_id repoint. SQL
// preserved verbatim.
func (r *OpenVPNSQL) RepointOpenVPNInterfaceCA(ctx context.Context, newCAID, targetInterfaceID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET ca_id = $1 WHERE id = $2`, newCAID, targetInterfaceID)
	return err
}

// --- assigned-IP conflict checks (openvpn_clients_api.go) ---

// FindOpenVPNClientByIPRow -- HandleCreateOpenVPNClient IPv4 check. SQL
// preserved verbatim.
func (r *OpenVPNSQL) FindOpenVPNClientByIPRow(ctx context.Context, interfaceID int, assignedIP string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, client_name FROM openvpn_clients WHERE interface_id = $1 AND assigned_ip = $2`,
		interfaceID, assignedIP)
}

// FindOpenVPNClientByIPv6Row -- HandleCreateOpenVPNClient IPv6 check. SQL
// preserved verbatim.
func (r *OpenVPNSQL) FindOpenVPNClientByIPv6Row(ctx context.Context, interfaceID int, assignedIPv6 string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, client_name FROM openvpn_clients WHERE interface_id = $1 AND assigned_ip_ipv6 = $2`,
		interfaceID, assignedIPv6)
}

// FindOpenVPNClientByIPExcludingRow -- HandleUpdateOpenVPNClient IPv4 check.
// SQL preserved verbatim (id != guard).
func (r *OpenVPNSQL) FindOpenVPNClientByIPExcludingRow(ctx context.Context, interfaceID int, assignedIP string, excludeID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, client_name FROM openvpn_clients WHERE interface_id = $1 AND assigned_ip = $2 AND id != $3`,
		interfaceID, assignedIP, excludeID)
}

// FindOpenVPNClientByIPv6ExcludingRow -- HandleUpdateOpenVPNClient IPv6 check.
// SQL preserved verbatim (id != guard).
func (r *OpenVPNSQL) FindOpenVPNClientByIPv6ExcludingRow(ctx context.Context, interfaceID int, assignedIPv6 string, excludeID int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT id, client_name FROM openvpn_clients WHERE interface_id = $1 AND assigned_ip_ipv6 = $2 AND id != $3`,
		interfaceID, assignedIPv6, excludeID)
}

// --- twin clone/move (peer_clone_move_openvpn.go) ---

// InsertClonedOpenVPNClientRow -- processOneOpenVPNClient insert (RETURNING id;
// 12 values variadic).
//
// The caller passes $8..$11 as plain Go strings, but assigned_ip/assigned_ip_ipv6
// are inet and push_routes/iroute are text[]. An empty string is not a valid inet
// and a comma-joined string is not a valid array literal, so both are projected
// here: NULLIF+cast for the inet columns and string_to_array for the text[] ones,
// with an empty string mapping to NULL. This makes the insert round-trippable with
// LoadOpenVPNClientForCloneRow's text projection.
func (r *OpenVPNSQL) InsertClonedOpenVPNClientRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO openvpn_clients
			(interface_id, client_name, user_id, certificate_cn, certificate_serial,
			 certificate_pem, private_key_encrypted, assigned_ip, assigned_ip_ipv6,
			 push_routes, iroute, ccd_config, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7,
			NULLIF($8, '')::inet, NULLIF($9, '')::inet,
			string_to_array(NULLIF($10, ''), ','),
			string_to_array(NULLIF($11, ''), ','),
			$12, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`, args...)
}

// LoadOpenVPNClientForCloneRow -- loadOpenVPNClient.
//
// assigned_ip/assigned_ip_ipv6 are inet and push_routes/iroute are text[], so
// COALESCE against an empty-string literal does not compile in Postgres: the
// unknown literal is coerced to the column type at plan time and fails with
// "invalid input syntax for type inet". host()/array_to_string() project the
// columns to text first -- same pattern as GetClientPushRoutesAndIroute.
func (r *OpenVPNSQL) LoadOpenVPNClientForCloneRow(ctx context.Context, clientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT c.id, c.client_name, c.interface_id, i.interface_name, i.agent_id,
			COALESCE(c.certificate_cn, ''), COALESCE(c.certificate_serial, ''),
			COALESCE(c.certificate_pem, ''),
			COALESCE(c.private_key_encrypted, ''),
			COALESCE(host(c.assigned_ip), ''), COALESCE(host(c.assigned_ip_ipv6), ''),
			COALESCE(array_to_string(c.push_routes, ','), ''),
			COALESCE(array_to_string(c.iroute, ','), ''),
			COALESCE(c.ccd_config, ''),
			c.user_id, COALESCE(i.interface_role, 'server')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1`, clientID)
}

// CopyClientBypassNetworksToClone mirrors WireGuardSQL.CopyPeerBypassNetworksToClone
// for the openvpn_client_id branch of peer_bypass_networks (the table is shared
// by WG and OpenVPN through mutually-exclusive FK columns, enforced by the
// check_client_type constraint). Returns the number of copied rows.
func (r *OpenVPNSQL) CopyClientBypassNetworksToClone(ctx context.Context, newClientID, srcClientID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks
			(openvpn_client_id, network, enabled, priority, network_type, created_at)
		SELECT $1, network, enabled, priority, network_type, CURRENT_TIMESTAMP
		FROM peer_bypass_networks WHERE openvpn_client_id = $2
		ON CONFLICT DO NOTHING`,
		newClientID, srcClientID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// GetOpenVPNClientRoutingRuleRow -- copyOpenVPNClientRoutingRule select. SQL
// preserved verbatim.
func (r *OpenVPNSQL) GetOpenVPNClientRoutingRuleRow(ctx context.Context, srcClientID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(routing_policy, 'geo_nearest'), COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 300),
			COALESCE(client_protocol, 'openvpn'), COALESCE(exit_protocol, 'wireguard'),
			COALESCE(protocol_preference, 'any')
		FROM peer_routing_rules WHERE openvpn_client_id = $1 AND enabled = true LIMIT 1`, srcClientID)
}

// InsertOpenVPNClientRoutingRule -- copyOpenVPNClientRoutingRule insert. SQL
// preserved verbatim (ON CONFLICT DO NOTHING; 8 values variadic).
func (r *OpenVPNSQL) InsertOpenVPNClientRoutingRule(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, openvpn_client_id, routing_policy, round_robin_region,
			 round_robin_interval_seconds, client_protocol, exit_protocol, protocol_preference,
			 enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT DO NOTHING`, args...)
	return err
}

// GetInterfaceRoleAndRoutingPolicyRow -- handleOpenVPNClientIPChange interface
// gate. SQL preserved verbatim.
func (r *OpenVPNSQL) GetInterfaceRoleAndRoutingPolicyRow(ctx context.Context, interfaceName, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT i.interface_role, COALESCE(i.overlay_routing_policy, 'lowest_latency')
		FROM openvpn_interfaces i
		WHERE i.interface_name = $1 AND i.agent_id = $2
	`, interfaceName, agentID)
}

// UpdateClientRealAddress -- handleOpenVPNClientIPChange persist step. SQL
// preserved verbatim.
func (r *OpenVPNSQL) UpdateClientRealAddress(ctx context.Context, newIP, certCN, interfaceName, agentID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_clients
		SET real_address = $1, updated_at = NOW()
		WHERE certificate_cn = $2 AND interface_id IN (
			SELECT id FROM openvpn_interfaces WHERE interface_name = $3 AND agent_id = $4
		)
	`, newIP, certCN, interfaceName, agentID)
	return err
}

// InsertTrafficTimeseries -- handleOpenVPNStats traffic upsert. SQL preserved
// verbatim.
func (r *OpenVPNSQL) InsertTrafficTimeseries(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
			INSERT INTO openvpn_traffic_timeseries (
				time, agent_id, interface_name, common_name,
				bytes_received, bytes_sent, real_address, virtual_address,
				is_connected, connected_since,
				latency_ms, packet_loss_percent
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
				bytes_received = EXCLUDED.bytes_received,
				bytes_sent = EXCLUDED.bytes_sent,
				real_address = EXCLUDED.real_address,
				virtual_address = EXCLUDED.virtual_address,
				is_connected = EXCLUDED.is_connected,
				latency_ms = EXCLUDED.latency_ms,
				packet_loss_percent = EXCLUDED.packet_loss_percent
		`, args...)
	return err
}

// SetClientAssignedIPv6IfEmpty backfills openvpn_clients.assigned_ipv6 from the
// address the agent observed in the OpenVPN status file, and only while the column
// is still empty, so a deliberate UI-driven assignment is never overwritten.
//
// openvpn_clients.assigned_ipv6 is an INET column, and the previous revision compared
// it against an EMPTY STRING literal. An empty string is not a valid inet, so Postgres
// failed to coerce the literal during parse analysis and the statement raised
//
//	ERROR:  invalid input syntax for type inet: ""
//
// on EVERY call -- before touching a row, and regardless of the IS NULL branch OR-ed
// next to it, because the failure is at parse time, not at evaluation time. The caller
// (websocket_openvpn_handlers.go, the config-sync backfill loop) only continues on
// error, so the breakage was silent: OpenVPN clients never got an assigned_ipv6.
//
// An INET is either NULL or a valid address; there is no empty-string state to test
// for. IS NULL is the whole condition. The parameter is cast explicitly so the driver
// cannot infer the wrong type for it either.
//
// The match is ALSO scoped to the interface whose IPv6 subnet actually contains the
// reported address, which the old CN-only WHERE clause was not. certificate_cn is not
// unique: a twinned client exists once per twin, and all copies share the CN (live:
// 'Alice-IPhone-Shielded' is one row on each of ovnShield1/2/3/ovnShieldUS, on four
// different agents). Each twin runs its OWN /64 (fd47/fd57/fd67/fd77 -- see
// project_shield_twin_non_ula_prefixes_are_intentional), so a CN-only UPDATE would
// take the address the FIRST reporting agent observed and stamp it onto all four
// rows, three of which are then holding an address from another host's subnet -- and
// because the IS NULL guard then sees the column as populated, that wrong value is
// frozen in forever. This statement has NEVER once executed (see above), so switching
// it on unscoped would not have restored the feature, it would have corrupted it.
// The reported address identifies its own interface unambiguously, so containment
// (<<) against that interface's server_network_ipv6 is the correct scope and needs no
// extra parameter. NULLIF keeps an unset server_network_ipv6 from reaching the cast.
func (r *OpenVPNSQL) SetClientAssignedIPv6IfEmpty(ctx context.Context, ipv6, certCN string) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
			UPDATE openvpn_clients AS oc
			SET assigned_ipv6 = $1::inet, updated_at = NOW()
			FROM openvpn_interfaces AS oi
			WHERE oi.id = oc.interface_id
			  AND oc.certificate_cn = $2
			  AND oc.assigned_ipv6 IS NULL
			  AND $1::inet << NULLIF(oi.server_network_ipv6, '')::inet
		`, ipv6, certCN)
}
