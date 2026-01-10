package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ============================================================================
// UNIFIED VPN REPOSITORY - Database access layer for unified VPN operations
// ============================================================================
// Reference: Unified_Architecture.md, Unified_Architecture_TODO.md
// Compliance: CLAUDE.md - Parameterized queries, proper error handling
// Architecture: Gateway-only database access (agents use WebSocket)
// ============================================================================

// UnifiedVPNRepository provides unified access to VPN data across protocols.
type UnifiedVPNRepository struct {
	db *sql.DB
}

// NewUnifiedVPNRepository creates a new repository instance.
func NewUnifiedVPNRepository(db *sql.DB) *UnifiedVPNRepository {
	return &UnifiedVPNRepository{db: db}
}

// ============================================================================
// INTERFACE QUERIES
// ============================================================================

// ListInterfaces returns a paginated list of all VPN interfaces.
func (r *UnifiedVPNRepository) ListInterfaces(ctx context.Context, filter UnifiedInterfaceFilter) (*UnifiedInterfaceListResponse, error) {
	// Build base query against unified view
	baseQuery := `
		SELECT protocol, id, agent_id, interface_name, interface_type,
		       interface_role, interface_mode, listen_port, network_address,
		       server_network, dns_servers, mtu, has_private_key, public_key,
		       status, overlay_provider_interface_id, overlay_routing_policy,
		       autostart, connection_count, connected_count, created_at, updated_at
		FROM unified_vpn_interfaces
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.Protocol != nil && *filter.Protocol != "" {
		baseQuery += fmt.Sprintf(" AND protocol = $%d", argIndex)
		args = append(args, *filter.Protocol)
		argIndex++
	}
	if filter.AgentID != nil && *filter.AgentID != "" {
		baseQuery += fmt.Sprintf(" AND agent_id = $%d", argIndex)
		args = append(args, *filter.AgentID)
		argIndex++
	}
	if filter.Role != nil && *filter.Role != "" {
		baseQuery += fmt.Sprintf(" AND interface_role = $%d", argIndex)
		args = append(args, *filter.Role)
		argIndex++
	}
	if filter.Status != nil && *filter.Status != "" {
		baseQuery += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.Search != nil && *filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND interface_name ILIKE $%d", argIndex)
		args = append(args, "%"+*filter.Search+"%")
		argIndex++
	}

	// Count total matching records
	countQuery := "SELECT COUNT(*) FROM (" + baseQuery + ") AS filtered"
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count query failed: %w", err)
	}

	// Apply pagination
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}

	baseQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, pageSize, (page-1)*pageSize)

	// Execute query
	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list query failed: %w", err)
	}
	defer rows.Close()

	// Scan results
	interfaces := []UnifiedVPNInterface{}
	for rows.Next() {
		var iface UnifiedVPNInterface
		var networkAddress, serverNetwork, dnsServers, publicKey, overlayPolicy sql.NullString
		var mtu, overlayProviderID sql.NullInt64

		if err := rows.Scan(
			&iface.Protocol, &iface.ID, &iface.AgentID, &iface.InterfaceName,
			&iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
			&iface.ListenPort, &networkAddress, &serverNetwork,
			&dnsServers, &mtu, &iface.HasPrivateKey, &publicKey,
			&iface.Status, &overlayProviderID, &overlayPolicy,
			&iface.Autostart, &iface.ConnectionCount, &iface.ConnectedCount,
			&iface.CreatedAt, &iface.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}

		// Handle nullable fields
		if networkAddress.Valid {
			iface.NetworkAddress = &networkAddress.String
		}
		if serverNetwork.Valid {
			iface.ServerNetwork = &serverNetwork.String
		}
		if dnsServers.Valid {
			iface.DNSServers = &dnsServers.String
		}
		if mtu.Valid {
			mtuInt := int(mtu.Int64)
			iface.MTU = &mtuInt
		}
		if publicKey.Valid {
			iface.PublicKey = &publicKey.String
		}
		if overlayProviderID.Valid {
			overlayID := int(overlayProviderID.Int64)
			iface.OverlayProviderInterfaceID = &overlayID
		}
		if overlayPolicy.Valid {
			iface.OverlayRoutingPolicy = &overlayPolicy.String
		}

		interfaces = append(interfaces, iface)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	totalPages := (total + pageSize - 1) / pageSize

	return &UnifiedInterfaceListResponse{
		Interfaces: interfaces,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetInterface returns a single interface by protocol and ID.
func (r *UnifiedVPNRepository) GetInterface(ctx context.Context, protocol string, id int) (*UnifiedVPNInterface, error) {
	query := `
		SELECT protocol, id, agent_id, interface_name, interface_type,
		       interface_role, interface_mode, listen_port, network_address,
		       server_network, dns_servers, mtu, has_private_key, public_key,
		       status, overlay_provider_interface_id, overlay_routing_policy,
		       autostart, connection_count, connected_count, created_at, updated_at
		FROM unified_vpn_interfaces
		WHERE protocol = $1 AND id = $2
	`

	var iface UnifiedVPNInterface
	var networkAddress, serverNetwork, dnsServers, publicKey, overlayPolicy sql.NullString
	var mtu, overlayProviderID sql.NullInt64

	err := r.db.QueryRowContext(ctx, query, protocol, id).Scan(
		&iface.Protocol, &iface.ID, &iface.AgentID, &iface.InterfaceName,
		&iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
		&iface.ListenPort, &networkAddress, &serverNetwork,
		&dnsServers, &mtu, &iface.HasPrivateKey, &publicKey,
		&iface.Status, &overlayProviderID, &overlayPolicy,
		&iface.Autostart, &iface.ConnectionCount, &iface.ConnectedCount,
		&iface.CreatedAt, &iface.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get interface failed: %w", err)
	}

	// Handle nullable fields
	if networkAddress.Valid {
		iface.NetworkAddress = &networkAddress.String
	}
	if serverNetwork.Valid {
		iface.ServerNetwork = &serverNetwork.String
	}
	if dnsServers.Valid {
		iface.DNSServers = &dnsServers.String
	}
	if mtu.Valid {
		mtuInt := int(mtu.Int64)
		iface.MTU = &mtuInt
	}
	if publicKey.Valid {
		iface.PublicKey = &publicKey.String
	}
	if overlayProviderID.Valid {
		overlayID := int(overlayProviderID.Int64)
		iface.OverlayProviderInterfaceID = &overlayID
	}
	if overlayPolicy.Valid {
		iface.OverlayRoutingPolicy = &overlayPolicy.String
	}

	return &iface, nil
}

// GetInterfaceStats returns aggregate statistics for all VPN interfaces.
func (r *UnifiedVPNRepository) GetInterfaceStats(ctx context.Context) (*UnifiedVPNStats, error) {
	query := `SELECT * FROM get_unified_vpn_interface_stats()`

	var stats UnifiedVPNStats
	err := r.db.QueryRowContext(ctx, query).Scan(
		&stats.TotalInterfaces,
		&stats.ActiveInterfaces,
		&stats.WireGuardCount,
		&stats.OpenVPNCount,
		&stats.TotalConnections,
		&stats.ConnectedConnections,
	)

	if err != nil {
		return nil, fmt.Errorf("get stats failed: %w", err)
	}

	return &stats, nil
}

// ============================================================================
// CONNECTION QUERIES
// ============================================================================

// ListConnections returns a paginated list of all VPN connections.
func (r *UnifiedVPNRepository) ListConnections(ctx context.Context, filter UnifiedConnectionFilter) (*UnifiedConnectionListResponse, error) {
	baseQuery := `
		SELECT protocol, id, interface_id, interface_name, agent_id,
		       connection_name, identifier, certificate_cn, endpoint,
		       assigned_networks, persistent_keepalive, is_connected,
		       last_handshake_time, transfer_rx, transfer_tx,
		       routing_provider_peer_id, routing_policy, created_at, updated_at
		FROM unified_vpn_connections
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.Protocol != nil && *filter.Protocol != "" {
		baseQuery += fmt.Sprintf(" AND protocol = $%d", argIndex)
		args = append(args, *filter.Protocol)
		argIndex++
	}
	if filter.InterfaceID != nil {
		baseQuery += fmt.Sprintf(" AND interface_id = $%d", argIndex)
		args = append(args, *filter.InterfaceID)
		argIndex++
	}
	if filter.AgentID != nil && *filter.AgentID != "" {
		baseQuery += fmt.Sprintf(" AND agent_id = $%d", argIndex)
		args = append(args, *filter.AgentID)
		argIndex++
	}
	if filter.IsConnected != nil {
		baseQuery += fmt.Sprintf(" AND is_connected = $%d", argIndex)
		args = append(args, *filter.IsConnected)
		argIndex++
	}
	if filter.Search != nil && *filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND connection_name ILIKE $%d", argIndex)
		args = append(args, "%"+*filter.Search+"%")
		argIndex++
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM (" + baseQuery + ") AS filtered"
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count query failed: %w", err)
	}

	// Apply pagination
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}

	baseQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, pageSize, (page-1)*pageSize)

	// Execute query
	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list query failed: %w", err)
	}
	defer rows.Close()

	// Scan results
	connections := []UnifiedVPNConnection{}
	for rows.Next() {
		var conn UnifiedVPNConnection
		var identifier, certCN, endpoint, assignedNetworks, routingPolicy sql.NullString
		var keepalive, routingProviderPeerID sql.NullInt64
		var lastHandshake sql.NullTime

		if err := rows.Scan(
			&conn.Protocol, &conn.ID, &conn.InterfaceID, &conn.InterfaceName,
			&conn.AgentID, &conn.ConnectionName, &identifier, &certCN,
			&endpoint, &assignedNetworks, &keepalive, &conn.IsConnected,
			&lastHandshake, &conn.TransferRX, &conn.TransferTX,
			&routingProviderPeerID, &routingPolicy, &conn.CreatedAt, &conn.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}

		// Handle nullable fields
		if identifier.Valid {
			conn.Identifier = &identifier.String
		}
		if certCN.Valid {
			conn.CertificateCN = &certCN.String
		}
		if endpoint.Valid {
			conn.Endpoint = &endpoint.String
		}
		if assignedNetworks.Valid {
			conn.AssignedNetworks = &assignedNetworks.String
		}
		if keepalive.Valid {
			ka := int(keepalive.Int64)
			conn.PersistentKeepalive = &ka
		}
		if lastHandshake.Valid {
			conn.LastHandshake = &lastHandshake.Time
		}
		if routingProviderPeerID.Valid {
			rpID := int(routingProviderPeerID.Int64)
			conn.RoutingProviderPeerID = &rpID
		}
		if routingPolicy.Valid {
			conn.RoutingPolicy = &routingPolicy.String
		}

		connections = append(connections, conn)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	totalPages := (total + pageSize - 1) / pageSize

	return &UnifiedConnectionListResponse{
		Connections: connections,
		Total:       total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
	}, nil
}

// GetConnection returns a single connection by protocol and ID.
func (r *UnifiedVPNRepository) GetConnection(ctx context.Context, protocol string, id int) (*UnifiedVPNConnection, error) {
	query := `
		SELECT protocol, id, interface_id, interface_name, agent_id,
		       connection_name, identifier, certificate_cn, endpoint,
		       assigned_networks, persistent_keepalive, is_connected,
		       last_handshake_time, transfer_rx, transfer_tx,
		       routing_provider_peer_id, routing_policy, created_at, updated_at
		FROM unified_vpn_connections
		WHERE protocol = $1 AND id = $2
	`

	var conn UnifiedVPNConnection
	var identifier, certCN, endpoint, assignedNetworks, routingPolicy sql.NullString
	var keepalive, routingProviderPeerID sql.NullInt64
	var lastHandshake sql.NullTime

	err := r.db.QueryRowContext(ctx, query, protocol, id).Scan(
		&conn.Protocol, &conn.ID, &conn.InterfaceID, &conn.InterfaceName,
		&conn.AgentID, &conn.ConnectionName, &identifier, &certCN,
		&endpoint, &assignedNetworks, &keepalive, &conn.IsConnected,
		&lastHandshake, &conn.TransferRX, &conn.TransferTX,
		&routingProviderPeerID, &routingPolicy, &conn.CreatedAt, &conn.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get connection failed: %w", err)
	}

	// Handle nullable fields
	if identifier.Valid {
		conn.Identifier = &identifier.String
	}
	if certCN.Valid {
		conn.CertificateCN = &certCN.String
	}
	if endpoint.Valid {
		conn.Endpoint = &endpoint.String
	}
	if assignedNetworks.Valid {
		conn.AssignedNetworks = &assignedNetworks.String
	}
	if keepalive.Valid {
		ka := int(keepalive.Int64)
		conn.PersistentKeepalive = &ka
	}
	if lastHandshake.Valid {
		conn.LastHandshake = &lastHandshake.Time
	}
	if routingProviderPeerID.Valid {
		rpID := int(routingProviderPeerID.Int64)
		conn.RoutingProviderPeerID = &rpID
	}
	if routingPolicy.Valid {
		conn.RoutingPolicy = &routingPolicy.String
	}

	return &conn, nil
}

// GetInterfaceConnections returns all connections for a specific interface.
func (r *UnifiedVPNRepository) GetInterfaceConnections(ctx context.Context, protocol string, interfaceID int) ([]UnifiedVPNConnection, error) {
	query := `
		SELECT protocol, id, interface_id, interface_name, agent_id,
		       connection_name, identifier, certificate_cn, endpoint,
		       assigned_networks, persistent_keepalive, is_connected,
		       last_handshake_time, transfer_rx, transfer_tx,
		       routing_provider_peer_id, routing_policy, created_at, updated_at
		FROM unified_vpn_connections
		WHERE protocol = $1 AND interface_id = $2
		ORDER BY connection_name
	`

	rows, err := r.db.QueryContext(ctx, query, protocol, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	connections := []UnifiedVPNConnection{}
	for rows.Next() {
		var conn UnifiedVPNConnection
		var identifier, certCN, endpoint, assignedNetworks, routingPolicy sql.NullString
		var keepalive, routingProviderPeerID sql.NullInt64
		var lastHandshake sql.NullTime

		if err := rows.Scan(
			&conn.Protocol, &conn.ID, &conn.InterfaceID, &conn.InterfaceName,
			&conn.AgentID, &conn.ConnectionName, &identifier, &certCN,
			&endpoint, &assignedNetworks, &keepalive, &conn.IsConnected,
			&lastHandshake, &conn.TransferRX, &conn.TransferTX,
			&routingProviderPeerID, &routingPolicy, &conn.CreatedAt, &conn.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}

		// Handle nullable fields
		if identifier.Valid {
			conn.Identifier = &identifier.String
		}
		if certCN.Valid {
			conn.CertificateCN = &certCN.String
		}
		if endpoint.Valid {
			conn.Endpoint = &endpoint.String
		}
		if assignedNetworks.Valid {
			conn.AssignedNetworks = &assignedNetworks.String
		}
		if keepalive.Valid {
			ka := int(keepalive.Int64)
			conn.PersistentKeepalive = &ka
		}
		if lastHandshake.Valid {
			conn.LastHandshake = &lastHandshake.Time
		}
		if routingProviderPeerID.Valid {
			rpID := int(routingProviderPeerID.Int64)
			conn.RoutingProviderPeerID = &rpID
		}
		if routingPolicy.Valid {
			conn.RoutingPolicy = &routingPolicy.String
		}

		connections = append(connections, conn)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return connections, nil
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// scanNullableTime safely scans a nullable time value.
func scanNullableTime(t *time.Time, nt sql.NullTime) {
	if nt.Valid {
		*t = nt.Time
	}
}
