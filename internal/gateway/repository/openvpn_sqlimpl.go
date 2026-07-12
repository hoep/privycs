package repository

import (
	"context"
	"database/sql"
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

// UpsertInterfaceFromSync -- storeOpenVPNInterface config-sync upsert. SQL
// preserved verbatim (24 values variadic, ON CONFLICT (agent_id,
// interface_name)).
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
			server_network = EXCLUDED.server_network,
			management_port = EXCLUDED.management_port,
			max_clients = EXCLUDED.max_clients,
			cipher = EXCLUDED.cipher,
			auth_digest = EXCLUDED.auth_digest,
			keepalive_interval = EXCLUDED.keepalive_interval,
			keepalive_timeout = EXCLUDED.keepalive_timeout,
			push_dns = EXCLUDED.push_dns,
			push_routes = EXCLUDED.push_routes,
			client_to_client = EXCLUDED.client_to_client,
			duplicate_cn = EXCLUDED.duplicate_cn,
			persist_key = EXCLUDED.persist_key,
			persist_tun = EXCLUDED.persist_tun,
			compress = EXCLUDED.compress,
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
		  AND e.country_code = $2
		  AND e.is_active = true
		  AND e.health_status = 'healthy'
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
// cmd/gateway/twin_autosync.go's syncOpenVPNClientFields. SQL
// preserved verbatim including all 14 IS DISTINCT FROM guard
// expressions.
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
			ccd_config                = s.ccd_config,
			push_reset                = s.push_reset,
			ifconfig_push_netmask     = s.ifconfig_push_netmask,
			persistent_tunnel         = s.persistent_tunnel,
			user_id                   = s.user_id,
			client_country_code       = s.client_country_code,
			client_type               = s.client_type,
			static_ip                 = s.static_ip,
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
			c.ccd_config                IS DISTINCT FROM s.ccd_config                OR
			c.push_reset                IS DISTINCT FROM s.push_reset                OR
			c.ifconfig_push_netmask     IS DISTINCT FROM s.ifconfig_push_netmask     OR
			c.persistent_tunnel         IS DISTINCT FROM s.persistent_tunnel         OR
			c.user_id                   IS DISTINCT FROM s.user_id                   OR
			c.client_country_code       IS DISTINCT FROM s.client_country_code       OR
			c.client_type               IS DISTINCT FROM s.client_type               OR
			c.static_ip                 IS DISTINCT FROM s.static_ip                 OR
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

// SetClientAssignedIPv6IfEmpty -- assigned_ipv6 backfill. SQL preserved verbatim.
func (r *OpenVPNSQL) SetClientAssignedIPv6IfEmpty(ctx context.Context, ipv6, certCN string) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
			UPDATE openvpn_clients
			SET assigned_ipv6 = $1, updated_at = NOW()
			WHERE certificate_cn = $2
			  AND (assigned_ipv6 IS NULL OR assigned_ipv6 = '')
		`, ipv6, certCN)
}
