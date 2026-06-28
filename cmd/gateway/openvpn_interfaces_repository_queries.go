package main

import (
	"context"
	"fmt"
)

// ============================================================================
// OpenVPN Interfaces Repository - Query Operations
// ============================================================================
// Core CRUD operations are in openvpn_interfaces_repository.go
// Types are defined in openvpn_repository_types.go
// ============================================================================

const openvpnInterfaceSelectQuery = `
	SELECT
		oi.id, oi.agent_id, oi.interface_name, oi.interface_type, oi.interface_role, oi.interface_mode,
		oi.listen_address, oi.listen_port, oi.protocol, oi.device_type, oi.topology,
		oi.server_network, oi.server_network_ipv6, oi.push_routes, oi.push_dns, oi.push_options,
		oi.ca_id, oi.server_cert, oi.server_key_encrypted, oi.dh_params, oi.tls_auth_key, oi.tls_crypt_key,
		COALESCE(oi.tls_mode, 'tls-crypt') AS tls_mode, oi.tls_crypt_v2_server_key, oi.crl_verify,
		oi.auth_type, oi.auth_user_pass_verify, oi.auth_user_pass_optional, oi.username_as_common_name,
		oi.cipher, oi.auth_digest, oi.tls_version_min, oi.tls_cipher,
		oi.keepalive_interval, oi.keepalive_timeout, oi.max_clients, oi.duplicate_cn, oi.client_to_client,
		oi.compress, oi.log_file, oi.log_verbosity, oi.status_file, oi.status_interval,
		oi.management_address, oi.management_port, oi.management_password_encrypted,
		oi.client_connect_script, oi.client_disconnect_script, oi.up_script, oi.down_script, oi.learn_address_script,
		COALESCE(oi.tun_mtu, 1420) AS tun_mtu, COALESCE(oi.description, '') AS description,
		oi.config_file_path, oi.status, oi.process_id, oi.autostart, oi.systemd_enabled,
		oi.overlay_provider_interface_id, oi.overlay_provider_vpn_type, COALESCE(oi.overlay_routing_policy, 'lowest_latency') AS overlay_routing_policy,
		oi.created_at, oi.updated_at,
		ca.name AS ca_name,
		COALESCE(client_count.count, 0) AS client_count,
		COALESCE(connected_count.count, 0) AS connected_count
	FROM openvpn_interfaces oi
	LEFT JOIN openvpn_certificate_authorities ca ON oi.ca_id = ca.id
	LEFT JOIN (
		SELECT interface_id, COUNT(*) as count
		FROM openvpn_clients
		GROUP BY interface_id
	) client_count ON oi.id = client_count.interface_id
	LEFT JOIN (
		SELECT interface_id, COUNT(*) as count
		FROM openvpn_clients
		WHERE is_connected = true
		GROUP BY interface_id
	) connected_count ON oi.id = connected_count.interface_id
`

// GetByID retrieves an OpenVPN interface by ID
func (r *OpenVPNInterfacesRepository) GetByID(ctx context.Context, id int) (*OpenVPNInterface, error) {
	query := openvpnInterfaceSelectQuery + ` WHERE oi.id = $1`
	return r.scanInterface(r.db.QueryRowContext(ctx, query, id))
}

// GetByAgentID retrieves all OpenVPN interfaces for a specific agent
func (r *OpenVPNInterfacesRepository) GetByAgentID(ctx context.Context, agentID string) ([]OpenVPNInterface, error) {
	query := openvpnInterfaceSelectQuery + ` WHERE oi.agent_id = $1 ORDER BY oi.interface_name`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces for agent %s: %w", agentID, err)
	}

	return r.scanInterfaces(rows)
}

// GetByName retrieves an OpenVPN interface by agent ID and name
func (r *OpenVPNInterfacesRepository) GetByName(ctx context.Context, agentID, interfaceName string) (*OpenVPNInterface, error) {
	query := openvpnInterfaceSelectQuery + ` WHERE oi.agent_id = $1 AND oi.interface_name = $2`
	return r.scanInterface(r.db.QueryRowContext(ctx, query, agentID, interfaceName))
}

// GetAll retrieves OpenVPN interfaces with optional filters
func (r *OpenVPNInterfacesRepository) GetAll(ctx context.Context, filters *OpenVPNInterfaceListFilters) ([]OpenVPNInterface, int, error) {
	filters = normalizeInterfaceFilters(filters)
	qp := buildInterfaceQueryParams(filters)
	return r.fetchInterfacesWithPagination(ctx, qp, filters)
}

// normalizeInterfaceFilters applies default values to filters
func normalizeInterfaceFilters(filters *OpenVPNInterfaceListFilters) *OpenVPNInterfaceListFilters {
	if filters == nil {
		filters = &OpenVPNInterfaceListFilters{}
	}
	if filters.Limit <= 0 || filters.Limit > 1000 {
		filters.Limit = 100
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}
	return filters
}

// buildInterfaceQueryParams builds query parameters from filters
func buildInterfaceQueryParams(filters *OpenVPNInterfaceListFilters) *queryParams {
	qp := &queryParams{whereClause: " WHERE 1=1", argIdx: 1}
	if filters.AgentID != nil && *filters.AgentID != "" {
		qp.whereClause += fmt.Sprintf(" AND oi.agent_id = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.AgentID)
		qp.argIdx++
	}
	if filters.InterfaceType != nil && *filters.InterfaceType != "" {
		qp.whereClause += fmt.Sprintf(" AND oi.interface_type = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.InterfaceType)
		qp.argIdx++
	}
	if filters.InterfaceRole != nil && *filters.InterfaceRole != "" {
		qp.whereClause += fmt.Sprintf(" AND oi.interface_role = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.InterfaceRole)
		qp.argIdx++
	}
	if filters.Status != nil && *filters.Status != "" {
		qp.whereClause += fmt.Sprintf(" AND oi.status = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.Status)
		qp.argIdx++
	}
	if filters.Autostart != nil {
		qp.whereClause += fmt.Sprintf(" AND oi.autostart = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.Autostart)
		qp.argIdx++
	}
	return qp
}

// countInterfaces counts total interfaces matching filters
func (r *OpenVPNInterfacesRepository) countInterfaces(ctx context.Context, qp *queryParams) (int, error) {
	countQuery := `SELECT COUNT(*) FROM openvpn_interfaces oi` + qp.whereClause
	var totalCount int
	if err := r.db.QueryRowContext(ctx, countQuery, qp.args...).Scan(&totalCount); err != nil {
		return 0, fmt.Errorf("failed to count interfaces: %w", err)
	}
	return totalCount, nil
}

// fetchInterfacesWithPagination fetches interfaces with pagination
func (r *OpenVPNInterfacesRepository) fetchInterfacesWithPagination(ctx context.Context, qp *queryParams, filters *OpenVPNInterfaceListFilters) ([]OpenVPNInterface, int, error) {
	totalCount, err := r.countInterfaces(ctx, qp)
	if err != nil {
		return nil, 0, err
	}

	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	fullQuery := openvpnInterfaceSelectQuery + qp.whereClause +
		fmt.Sprintf(" ORDER BY oi.created_at DESC LIMIT $%d OFFSET $%d", qp.argIdx, qp.argIdx+1)
	args := append([]interface{}{}, qp.args...)
	args = append(args, filters.Limit, filters.Offset)

	rows, err := r.db.QueryContext(ctx, fullQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list interfaces: %w", err)
	}

	interfaces, err := r.scanInterfaces(rows)
	if err != nil {
		return nil, 0, err
	}

	return interfaces, totalCount, nil
}

// GetAutostartInterfaces retrieves all interfaces with autostart enabled for an agent
func (r *OpenVPNInterfacesRepository) GetAutostartInterfaces(ctx context.Context, agentID string) ([]OpenVPNInterface, error) {
	query := openvpnInterfaceSelectQuery + ` WHERE oi.agent_id = $1 AND oi.autostart = TRUE ORDER BY oi.interface_name`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get autostart interfaces: %w", err)
	}

	return r.scanInterfaces(rows)
}

// GetActiveInterfaces retrieves all active interfaces for an agent
func (r *OpenVPNInterfacesRepository) GetActiveInterfaces(ctx context.Context, agentID string) ([]OpenVPNInterface, error) {
	// Use different client count for active interfaces (only connected clients)
	query := `
		SELECT
			oi.id, oi.agent_id, oi.interface_name, oi.interface_type, oi.interface_role, oi.interface_mode,
			oi.listen_address, oi.listen_port, oi.protocol, oi.device_type, oi.topology,
			oi.server_network, oi.server_network_ipv6, oi.push_routes, oi.push_dns, oi.push_options,
			oi.ca_id, oi.server_cert, oi.server_key_encrypted, oi.dh_params, oi.tls_auth_key, oi.tls_crypt_key,
			COALESCE(oi.tls_mode, 'tls-crypt') AS tls_mode, oi.tls_crypt_v2_server_key, oi.crl_verify,
			oi.auth_type, oi.auth_user_pass_verify, oi.auth_user_pass_optional, oi.username_as_common_name,
			oi.cipher, oi.auth_digest, oi.tls_version_min, oi.tls_cipher,
			oi.keepalive_interval, oi.keepalive_timeout, oi.max_clients, oi.duplicate_cn, oi.client_to_client,
			oi.compress, oi.log_file, oi.log_verbosity, oi.status_file, oi.status_interval,
			oi.management_address, oi.management_port, oi.management_password_encrypted,
			oi.client_connect_script, oi.client_disconnect_script, oi.up_script, oi.down_script, oi.learn_address_script,
			oi.config_file_path, oi.status, oi.process_id, oi.autostart, oi.systemd_enabled,
			oi.overlay_provider_interface_id, oi.overlay_provider_vpn_type, COALESCE(oi.overlay_routing_policy, 'lowest_latency') AS overlay_routing_policy,
			oi.created_at, oi.updated_at,
			ca.name AS ca_name,
			COALESCE(client_count.count, 0) AS client_count
		FROM openvpn_interfaces oi
		LEFT JOIN openvpn_certificate_authorities ca ON oi.ca_id = ca.id
		LEFT JOIN (
			SELECT interface_id, COUNT(*) as count
			FROM openvpn_clients WHERE is_connected = TRUE
			GROUP BY interface_id
		) client_count ON oi.id = client_count.interface_id
		WHERE oi.agent_id = $1 AND oi.status = 'active'
		ORDER BY oi.interface_name
	`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active interfaces: %w", err)
	}

	return r.scanInterfaces(rows)
}
