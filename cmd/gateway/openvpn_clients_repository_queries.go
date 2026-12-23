package main

import (
	"context"
	"fmt"

	"github.com/lib/pq"
)

// ============================================================================
// OpenVPN Clients Repository - Query Operations
// ============================================================================
// Core CRUD operations are in openvpn_clients_repository.go
// Types are defined in openvpn_repository_types.go
// ============================================================================

const openvpnClientSelectQuery = `
	SELECT
		oc.id, oc.interface_id, oc.client_name, oc.client_type, oc.user_id,
		oc.certificate_cn, oc.certificate_serial, oc.certificate_fingerprint,
		oc.certificate_issued_at, oc.certificate_expires_at, oc.certificate_revoked,
		oc.certificate_revoked_at, oc.certificate_revoked_reason,
		oc.certificate_pem, oc.private_key_encrypted,
		oc.assigned_ip, oc.assigned_ip_ipv6,
		oc.push_routes, oc.iroute, oc.push_reset, oc.ifconfig_push_netmask, oc.ccd_config,
		COALESCE(oc.persistent_tunnel, true) AS persistent_tunnel,
		oc.connected_since, oc.real_address, oc.virtual_address, oc.virtual_address_ipv6,
		oc.bytes_received, oc.bytes_sent, oc.is_connected, oc.last_ref,
		oc.openvpn_client_id, oc.openvpn_peer_id,
		oc.created_at, oc.updated_at,
		oi.interface_name, oi.agent_id, u.email AS user_email,
		COALESCE(oc.pending_deletion, false) AS pending_deletion,
		oc.expires_at
	FROM openvpn_clients oc
	INNER JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
	LEFT JOIN users u ON oc.user_id = u.id::text
`

// GetByID retrieves an OpenVPN client by ID
func (r *OpenVPNClientsRepository) GetByID(ctx context.Context, id int) (*OpenVPNClient, error) {
	query := openvpnClientSelectQuery + ` WHERE oc.id = $1`
	return r.scanClient(r.db.QueryRowContext(ctx, query, id))
}

// GetByInterfaceID retrieves all clients for a specific interface
func (r *OpenVPNClientsRepository) GetByInterfaceID(ctx context.Context, interfaceID int) ([]OpenVPNClient, error) {
	query := openvpnClientSelectQuery + ` WHERE oc.interface_id = $1 ORDER BY oc.client_name`

	rows, err := r.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get clients for interface %d: %w", interfaceID, err)
	}

	return r.scanClients(rows)
}

// GetByUserID retrieves all clients for a specific user
func (r *OpenVPNClientsRepository) GetByUserID(ctx context.Context, userID string) ([]OpenVPNClient, error) {
	query := openvpnClientSelectQuery + ` WHERE oc.user_id = $1 ORDER BY oc.client_name`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get clients for user %s: %w", userID, err)
	}

	return r.scanClients(rows)
}

// GetAll retrieves clients with optional filters
func (r *OpenVPNClientsRepository) GetAll(ctx context.Context, filters *OpenVPNClientListFilters) ([]OpenVPNClient, int, error) {
	filters = normalizeClientFilters(filters)
	qp := buildClientQueryParams(filters)
	return r.fetchClientsWithPagination(ctx, qp, filters)
}

// normalizeClientFilters applies default values to filters
func normalizeClientFilters(filters *OpenVPNClientListFilters) *OpenVPNClientListFilters {
	if filters == nil {
		filters = &OpenVPNClientListFilters{}
	}
	if filters.Limit <= 0 || filters.Limit > 1000 {
		filters.Limit = 100
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}
	return filters
}

// buildClientQueryParams builds query parameters from filters
func buildClientQueryParams(filters *OpenVPNClientListFilters) *queryParams {
	qp := &queryParams{whereClause: " WHERE 1=1", argIdx: 1}
	if filters.InterfaceID != nil {
		qp.whereClause += fmt.Sprintf(" AND oc.interface_id = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.InterfaceID)
		qp.argIdx++
	}
	if filters.UserID != nil && *filters.UserID != "" {
		qp.whereClause += fmt.Sprintf(" AND oc.user_id = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.UserID)
		qp.argIdx++
	}
	if filters.IsConnected != nil {
		qp.whereClause += fmt.Sprintf(" AND oc.is_connected = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.IsConnected)
		qp.argIdx++
	}
	if filters.IsRevoked != nil {
		qp.whereClause += fmt.Sprintf(" AND oc.certificate_revoked = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.IsRevoked)
		qp.argIdx++
	}
	if filters.ClientType != nil && *filters.ClientType != "" {
		qp.whereClause += fmt.Sprintf(" AND oc.client_type = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.ClientType)
		qp.argIdx++
	}
	if filters.SearchQuery != nil && *filters.SearchQuery != "" {
		qp.whereClause += fmt.Sprintf(" AND (oc.client_name ILIKE $%d OR oc.certificate_cn ILIKE $%d)", qp.argIdx, qp.argIdx)
		qp.args = append(qp.args, "%"+*filters.SearchQuery+"%")
		qp.argIdx++
	}
	return qp
}

// countClients counts total clients matching filters
func (r *OpenVPNClientsRepository) countClients(ctx context.Context, qp *queryParams) (int, error) {
	countQuery := `SELECT COUNT(*) FROM openvpn_clients oc` + qp.whereClause
	var totalCount int
	if err := r.db.QueryRowContext(ctx, countQuery, qp.args...).Scan(&totalCount); err != nil {
		return 0, fmt.Errorf("failed to count clients: %w", err)
	}
	return totalCount, nil
}

// fetchClientsWithPagination fetches clients with pagination
func (r *OpenVPNClientsRepository) fetchClientsWithPagination(ctx context.Context, qp *queryParams, filters *OpenVPNClientListFilters) ([]OpenVPNClient, int, error) {
	totalCount, err := r.countClients(ctx, qp)
	if err != nil {
		return nil, 0, err
	}

	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	fullQuery := openvpnClientSelectQuery + qp.whereClause +
		fmt.Sprintf(" ORDER BY oc.created_at DESC LIMIT $%d OFFSET $%d", qp.argIdx, qp.argIdx+1)
	args := append([]interface{}{}, qp.args...)
	args = append(args, filters.Limit, filters.Offset)

	rows, err := r.db.QueryContext(ctx, fullQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list clients: %w", err)
	}

	clients, err := r.scanClients(rows)
	if err != nil {
		return nil, 0, err
	}

	return clients, totalCount, nil
}

// GetByName retrieves a client by interface ID and client name
func (r *OpenVPNClientsRepository) GetByName(ctx context.Context, interfaceID int, clientName string) (*OpenVPNClient, error) {
	query := openvpnClientSelectQuery + ` WHERE oc.interface_id = $1 AND oc.client_name = $2`
	return r.scanClient(r.db.QueryRowContext(ctx, query, interfaceID, clientName))
}

// GetByCommonName retrieves a client by interface ID and certificate common name
func (r *OpenVPNClientsRepository) GetByCommonName(ctx context.Context, interfaceID int, commonName string) (*OpenVPNClient, error) {
	query := openvpnClientSelectQuery + ` WHERE oc.interface_id = $1 AND oc.certificate_cn = $2`
	return r.scanClient(r.db.QueryRowContext(ctx, query, interfaceID, commonName))
}

// GetRevokedClients retrieves all revoked clients for an interface
func (r *OpenVPNClientsRepository) GetRevokedClients(ctx context.Context, interfaceID int) ([]OpenVPNClient, error) {
	query := openvpnClientSelectQuery + ` WHERE oc.interface_id = $1 AND oc.certificate_revoked = TRUE ORDER BY oc.certificate_revoked_at DESC`

	rows, err := r.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get revoked clients: %w", err)
	}

	return r.scanClients(rows)
}

// GetExpiringCertificates retrieves clients with certificates expiring within specified days
func (r *OpenVPNClientsRepository) GetExpiringCertificates(ctx context.Context, daysUntilExpiry int) ([]OpenVPNClient, error) {
	query := openvpnClientSelectQuery + `
		WHERE oc.certificate_expires_at IS NOT NULL
		AND oc.certificate_expires_at <= NOW() + ($1 || ' days')::INTERVAL
		AND oc.certificate_revoked = FALSE
		ORDER BY oc.certificate_expires_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, daysUntilExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to get expiring certificates: %w", err)
	}

	return r.scanClients(rows)
}

// GetConnectedClients retrieves all currently connected clients for an interface
func (r *OpenVPNClientsRepository) GetConnectedClients(ctx context.Context, interfaceID int) ([]OpenVPNClient, error) {
	query := openvpnClientSelectQuery + `
		WHERE oc.interface_id = $1 AND oc.is_connected = TRUE
		ORDER BY oc.connected_since DESC
	`

	rows, err := r.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get connected clients: %w", err)
	}

	return r.scanClients(rows)
}

// GetClientsByAgentID retrieves all clients for a specific agent (across all interfaces)
func (r *OpenVPNClientsRepository) GetClientsByAgentID(ctx context.Context, agentID string) ([]OpenVPNClient, error) {
	query := openvpnClientSelectQuery + ` WHERE oi.agent_id = $1 ORDER BY oc.client_name`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get clients for agent %s: %w", agentID, err)
	}

	return r.scanClients(rows)
}

// GetClientTrafficStats retrieves traffic statistics for clients on an interface
func (r *OpenVPNClientsRepository) GetClientTrafficStats(ctx context.Context, interfaceID int) (totalRx, totalTx int64, activeClients int, err error) {
	query := `
		SELECT
			COALESCE(SUM(bytes_received), 0) AS total_rx,
			COALESCE(SUM(bytes_sent), 0) AS total_tx,
			COUNT(*) FILTER (WHERE is_connected = TRUE) AS active_clients
		FROM openvpn_clients
		WHERE interface_id = $1
	`

	err = r.db.QueryRowContext(ctx, query, interfaceID).Scan(&totalRx, &totalTx, &activeClients)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to get traffic stats: %w", err)
	}

	return totalRx, totalTx, activeClients, nil
}

// BulkUpdateConnectionStatus updates connection status for multiple clients by CN
func (r *OpenVPNClientsRepository) BulkUpdateConnectionStatus(ctx context.Context, interfaceID int, connectedCNs []string) error {
	// First, mark all clients as disconnected
	if err := r.DisconnectAllClients(ctx, interfaceID); err != nil {
		return err
	}

	if len(connectedCNs) == 0 {
		return nil
	}

	// Then mark the connected ones
	query := `
		UPDATE openvpn_clients
		SET is_connected = TRUE, last_ref = NOW(), updated_at = NOW()
		WHERE interface_id = $1 AND certificate_cn = ANY($2)
	`

	_, err := r.db.ExecContext(ctx, query, interfaceID, pq.Array(connectedCNs))
	if err != nil {
		return fmt.Errorf("failed to bulk update connection status: %w", err)
	}

	return nil
}
