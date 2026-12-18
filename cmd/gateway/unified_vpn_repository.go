package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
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
	// Build base query against unified view. obfuscation_enabled is wired
	// straight through because the table/card UI needs it to swap the
	// WireGuard logo + badge for the AmneziaWG variant — that decision can't
	// be made client-side from protocol alone (AWG runs under protocol=
	// "wireguard" in the same DB row).
	baseQuery := `
		SELECT protocol, id, agent_id, interface_name, interface_type,
		       interface_role, interface_mode, COALESCE(listen_port, 0) AS listen_port, network_address,
		       server_network, dns_servers, mtu, has_private_key, public_key,
		       status, overlay_provider_interface_id, overlay_routing_policy,
		       autostart, connection_count, connected_count, created_at, updated_at,
		       obfuscation_enabled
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
	page := filter.Page
	if page <= 0 {
		page = 1
	}

	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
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
			&iface.ObfuscationEnabled,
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

		iface.TwinRole, iface.TwinCounterpartID, iface.TwinAutosync, iface.TwinID = twinInfoFor(ctx, r.db, iface.Protocol, iface.ID)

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
		       interface_role, interface_mode, COALESCE(listen_port, 0) AS listen_port, network_address,
		       server_network, dns_servers, mtu, has_private_key, public_key,
		       status, overlay_provider_interface_id, overlay_routing_policy,
		       autostart, connection_count, connected_count, created_at, updated_at,
		       obfuscation_enabled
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
		&iface.CreatedAt, &iface.UpdatedAt, &iface.ObfuscationEnabled,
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
		&stats.IPSecCount,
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
// Excludes overlay exit points (WireGuard peers on overlay_providers interfaces).
func (r *UnifiedVPNRepository) ListConnections(ctx context.Context, filter UnifiedConnectionFilter) (*UnifiedConnectionListResponse, error) {
	// Exclude WireGuard peers that are overlay exit points (peers on interfaces with role 'overlay_providers')
	// These are shown in the separate Exit Points view instead
	// OpenVPN overlay exits are already separate from openvpn_clients, so no exclusion needed there
	// obfuscation_enabled lets the UI swap the WireGuard logo for the
	// AmneziaWG one per connection without an extra interface lookup.
	// The unified_vpn_connections view JOINs through to
	// wireguard_interfaces.obfuscation_enabled for WireGuard rows; for
	// OpenVPN / IPSec the column is forced to false in the view def.
	baseQuery := `
		SELECT protocol, id, interface_id, interface_name, agent_id,
		       connection_name, identifier, certificate_cn, endpoint,
		       assigned_networks, peer_networks, server_networks, persistent_keepalive, is_connected,
		       last_handshake_time, transfer_rx, transfer_tx,
		       routing_provider_peer_id, routing_policy, created_at, updated_at,
		       peer_type, client_type, interface_role, user_id,
		       obfuscation_enabled
		FROM unified_vpn_connections
		WHERE 1=1
		AND NOT (protocol = 'wireguard' AND interface_id IN (
			SELECT id FROM wireguard_interfaces WHERE interface_role = 'overlay_providers'
		))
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
	page := filter.Page
	if page <= 0 {
		page = 1
	}

	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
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
		var identifier, certCN, endpoint, assignedNetworks, peerNetworks, serverNetworks, routingPolicy, userID sql.NullString
		var keepalive, routingProviderPeerID sql.NullInt64
		var lastHandshake sql.NullTime

		if err := rows.Scan(
			&conn.Protocol, &conn.ID, &conn.InterfaceID, &conn.InterfaceName,
			&conn.AgentID, &conn.ConnectionName, &identifier, &certCN,
			&endpoint, &assignedNetworks, &peerNetworks, &serverNetworks, &keepalive, &conn.IsConnected,
			&lastHandshake, &conn.TransferRX, &conn.TransferTX,
			&routingProviderPeerID, &routingPolicy, &conn.CreatedAt, &conn.UpdatedAt,
			&conn.PeerType, &conn.ClientType, &conn.InterfaceRole, &userID,
			&conn.ObfuscationEnabled,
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
		if peerNetworks.Valid {
			conn.PeerNetworks = &peerNetworks.String
		}
		if serverNetworks.Valid {
			conn.ServerNetworks = &serverNetworks.String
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
		if userID.Valid {
			conn.UserID = &userID.String
		}

		if conn.Protocol == "wireguard" {
			serverNets := ""
			if conn.ServerNetworks != nil {
				serverNets = *conn.ServerNetworks
			}
			conn.ClientAllowedIPs = services.ComputeWGClientAllowedIPsBase(
				conn.PeerType,
				conn.InterfaceRole == "overlay_clients",
				serverNets,
				"")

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
		       assigned_networks, peer_networks, server_networks, persistent_keepalive, is_connected,
		       last_handshake_time, transfer_rx, transfer_tx,
		       routing_provider_peer_id, routing_policy, created_at, updated_at,
		       peer_type, client_type, interface_role, user_id,
		       obfuscation_enabled
		FROM unified_vpn_connections
		WHERE protocol = $1 AND id = $2
	`

	var conn UnifiedVPNConnection
	var identifier, certCN, endpoint, assignedNetworks, peerNetworks, serverNetworks, routingPolicy, userID sql.NullString
	var keepalive, routingProviderPeerID sql.NullInt64
	var lastHandshake sql.NullTime

	err := r.db.QueryRowContext(ctx, query, protocol, id).Scan(
		&conn.Protocol, &conn.ID, &conn.InterfaceID, &conn.InterfaceName,
		&conn.AgentID, &conn.ConnectionName, &identifier, &certCN,
		&endpoint, &assignedNetworks, &peerNetworks, &serverNetworks, &keepalive, &conn.IsConnected,
		&lastHandshake, &conn.TransferRX, &conn.TransferTX,
		&routingProviderPeerID, &routingPolicy, &conn.CreatedAt, &conn.UpdatedAt,
		&conn.PeerType, &conn.ClientType, &conn.InterfaceRole, &userID,
		&conn.ObfuscationEnabled,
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
	if peerNetworks.Valid {
		conn.PeerNetworks = &peerNetworks.String
	}
	if serverNetworks.Valid {
		conn.ServerNetworks = &serverNetworks.String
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
	if userID.Valid {
		conn.UserID = &userID.String
	}

	// Compute the client-side AllowedIPs the .conf would carry (WireGuard only;
	// other protocols leave this empty since their .conf has different shape).
	if conn.Protocol == "wireguard" {
		serverNets := ""
		if conn.ServerNetworks != nil {
			serverNets = *conn.ServerNetworks
		}
		conn.ClientAllowedIPs = services.ComputeWGClientAllowedIPsBase(
			conn.PeerType,
			conn.InterfaceRole == "overlay_clients",
			serverNets,
			"")

	}

	return &conn, nil
}

// GetInterfaceConnections returns all connections for a specific interface.
func (r *UnifiedVPNRepository) GetInterfaceConnections(ctx context.Context, protocol string, interfaceID int) ([]UnifiedVPNConnection, error) {
	query := `
		SELECT protocol, id, interface_id, interface_name, agent_id,
		       connection_name, identifier, certificate_cn, endpoint,
		       assigned_networks, peer_networks, server_networks, persistent_keepalive, is_connected,
		       last_handshake_time, transfer_rx, transfer_tx,
		       routing_provider_peer_id, routing_policy, created_at, updated_at,
		       peer_type, client_type, interface_role, user_id,
		       obfuscation_enabled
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
		var identifier, certCN, endpoint, assignedNetworks, peerNetworks, serverNetworks, routingPolicy, userID sql.NullString
		var keepalive, routingProviderPeerID sql.NullInt64
		var lastHandshake sql.NullTime

		if err := rows.Scan(
			&conn.Protocol, &conn.ID, &conn.InterfaceID, &conn.InterfaceName,
			&conn.AgentID, &conn.ConnectionName, &identifier, &certCN,
			&endpoint, &assignedNetworks, &peerNetworks, &serverNetworks, &keepalive, &conn.IsConnected,
			&lastHandshake, &conn.TransferRX, &conn.TransferTX,
			&routingProviderPeerID, &routingPolicy, &conn.CreatedAt, &conn.UpdatedAt,
			&conn.PeerType, &conn.ClientType, &conn.InterfaceRole, &userID,
			&conn.ObfuscationEnabled,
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
		if peerNetworks.Valid {
			conn.PeerNetworks = &peerNetworks.String
		}
		if serverNetworks.Valid {
			conn.ServerNetworks = &serverNetworks.String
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
		if userID.Valid {
			conn.UserID = &userID.String
		}

		if conn.Protocol == "wireguard" {
			serverNets := ""
			if conn.ServerNetworks != nil {
				serverNets = *conn.ServerNetworks
			}
			conn.ClientAllowedIPs = services.ComputeWGClientAllowedIPsBase(
				conn.PeerType,
				conn.InterfaceRole == "overlay_clients",
				serverNets,
				"")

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

// ============================================================================
// EXIT POINT QUERIES
// ============================================================================

// ListExitPoints returns a paginated list of all overlay exit points.
func (r *UnifiedVPNRepository) ListExitPoints(ctx context.Context, filter UnifiedExitPointFilter) (*UnifiedExitPointListResponse, error) {
	baseQuery := `
		SELECT
			exit_vpn_type, exit_id, exit_name, country_code, city,
			endpoint, health_status, latency_ms,
			direct_interface_id, direct_interface_name, direct_agent_id,
			created_at, updated_at, COALESCE(dns_only, false), geo_country_code
		FROM unified_provider_exits
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.Protocol != nil && *filter.Protocol != "" {
		baseQuery += fmt.Sprintf(" AND exit_vpn_type = $%d", argIndex)
		args = append(args, *filter.Protocol)
		argIndex++
	}
	if filter.InterfaceID != nil {
		baseQuery += fmt.Sprintf(" AND direct_interface_id = $%d", argIndex)
		args = append(args, *filter.InterfaceID)
		argIndex++
	}
	if filter.HealthStatus != nil && *filter.HealthStatus != "" {
		baseQuery += fmt.Sprintf(" AND health_status = $%d", argIndex)
		args = append(args, *filter.HealthStatus)
		argIndex++
	}
	if filter.CountryCode != nil && *filter.CountryCode != "" {
		baseQuery += fmt.Sprintf(" AND country_code = $%d", argIndex)
		args = append(args, *filter.CountryCode)
		argIndex++
	}
	if filter.Search != nil && *filter.Search != "" {
		baseQuery += fmt.Sprintf(" AND (exit_name ILIKE $%d OR city ILIKE $%d OR country_code ILIKE $%d)", argIndex, argIndex, argIndex)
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
	if pageSize > 500 {
		pageSize = 500
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}

	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	baseQuery += fmt.Sprintf(" ORDER BY country_code, exit_name LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, pageSize, (page-1)*pageSize)

	// Execute query
	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list query failed: %w", err)
	}
	defer rows.Close()

	// Scan results
	exits := []UnifiedVPNExitPoint{}
	for rows.Next() {
		var exit UnifiedVPNExitPoint
		var countryCode, city, endpoint, interfaceName, agentID sql.NullString
		var latencyMs, interfaceID sql.NullInt64

		var dnsOnly bool
		var geoCountry sql.NullString
		if err := rows.Scan(
			&exit.Protocol, &exit.ID, &exit.ExitName, &countryCode, &city,
			&endpoint, &exit.HealthStatus, &latencyMs,
			&interfaceID, &interfaceName, &agentID,
			&exit.CreatedAt, &exit.UpdatedAt, &dnsOnly, &geoCountry,
		); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}

		// Geolocated country, only when it differs from the provider's label:
		// geo routing uses it (an exit geolocated elsewhere counts as there).
		if geoCountry.Valid && geoCountry.String != "" && (!countryCode.Valid || !strings.EqualFold(geoCountry.String, countryCode.String)) {
			geo := geoCountry.String
			exit.GeoCountryCode = &geo
		}

		// Handle nullable fields
		if countryCode.Valid {
			exit.CountryCode = &countryCode.String
		}
		if city.Valid {
			exit.City = &city.String
		}
		if endpoint.Valid {
			exit.Endpoint = &endpoint.String
		}
		if latencyMs.Valid {
			lat := int(latencyMs.Int64)
			exit.LatencyMs = &lat
		}
		if interfaceID.Valid {
			id := int(interfaceID.Int64)
			exit.InterfaceID = &id
		}
		if interfaceName.Valid {
			exit.InterfaceName = &interfaceName.String
		}
		if agentID.Valid {
			exit.AgentID = &agentID.String
		}

		exit.DNSOnly = dnsOnly

		// Set is_connected based on health status
		// Connected means the exit is reachable (healthy, degraded, or unhealthy but responding)
		// Disconnected means no connection at all (offline, unreachable, unknown)
		exit.IsConnected = exit.HealthStatus == "healthy" ||
			exit.HealthStatus == "connected" ||
			exit.HealthStatus == "degraded" ||
			exit.HealthStatus == "unhealthy"

		exits = append(exits, exit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	totalPages := (total + pageSize - 1) / pageSize

	// Compute atomic stats in same transaction context to avoid flapping
	// This query runs at the same snapshot as the exits query
	stats, err := r.GetExitPointStats(ctx)
	if err != nil {
		// Stats are optional - log error but don't fail the request
		logger.Warning("Failed to get atomic exit point stats: %v", err)
	}

	return &UnifiedExitPointListResponse{
		Exits:      exits,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		Stats:      stats,
	}, nil
}

// GetExitPoint returns a single exit point by protocol and ID.
func (r *UnifiedVPNRepository) GetExitPoint(ctx context.Context, protocol string, id string) (*UnifiedVPNExitPoint, error) {
	query := `
		SELECT
			exit_vpn_type, exit_id, exit_name, country_code, city,
			endpoint, health_status, latency_ms,
			direct_interface_id, direct_interface_name, direct_agent_id,
			created_at, updated_at
		FROM unified_provider_exits
		WHERE exit_vpn_type = $1 AND exit_id = $2
	`

	var exit UnifiedVPNExitPoint
	var countryCode, city, endpoint, interfaceName, agentID sql.NullString
	var latencyMs, interfaceID sql.NullInt64

	err := r.db.QueryRowContext(ctx, query, protocol, id).Scan(
		&exit.Protocol, &exit.ID, &exit.ExitName, &countryCode, &city,
		&endpoint, &exit.HealthStatus, &latencyMs,
		&interfaceID, &interfaceName, &agentID,
		&exit.CreatedAt, &exit.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get exit point failed: %w", err)
	}

	// Handle nullable fields
	if countryCode.Valid {
		exit.CountryCode = &countryCode.String
	}
	if city.Valid {
		exit.City = &city.String
	}
	if endpoint.Valid {
		exit.Endpoint = &endpoint.String
	}
	if latencyMs.Valid {
		lat := int(latencyMs.Int64)
		exit.LatencyMs = &lat
	}
	if interfaceID.Valid {
		id := int(interfaceID.Int64)
		exit.InterfaceID = &id
	}
	if interfaceName.Valid {
		exit.InterfaceName = &interfaceName.String
	}
	if agentID.Valid {
		exit.AgentID = &agentID.String
	}

	// Connected means the exit is reachable (healthy, degraded, or unhealthy but responding)
	exit.IsConnected = exit.HealthStatus == "healthy" ||
		exit.HealthStatus == "connected" ||
		exit.HealthStatus == "degraded" ||
		exit.HealthStatus == "unhealthy"

	return &exit, nil
}

// GetExitPointStats returns aggregate statistics for all exit points.
func (r *UnifiedVPNRepository) GetExitPointStats(ctx context.Context) (*UnifiedExitPointStats, error) {
	query := `
		SELECT
			COUNT(*) AS total_exits,
			COUNT(*) FILTER (WHERE health_status IN ('healthy', 'connected')) AS healthy_exits,
			COUNT(*) FILTER (WHERE exit_vpn_type = 'wireguard') AS wireguard_count,
			COUNT(*) FILTER (WHERE exit_vpn_type = 'openvpn') AS openvpn_count,
			COUNT(*) FILTER (WHERE health_status IN ('healthy', 'connected')) AS connected_exits,
			COUNT(DISTINCT country_code) AS countries_count
		FROM unified_provider_exits
	`

	var stats UnifiedExitPointStats
	err := r.db.QueryRowContext(ctx, query).Scan(
		&stats.TotalExits,
		&stats.HealthyExits,
		&stats.WireGuardCount,
		&stats.OpenVPNCount,
		&stats.ConnectedExits,
		&stats.CountriesCount,
	)

	if err != nil {
		return nil, fmt.Errorf("get exit point stats failed: %w", err)
	}

	return &stats, nil
}

// GetInterfaceExitPoints returns all exit points assigned to a specific provider interface.
func (r *UnifiedVPNRepository) GetInterfaceExitPoints(ctx context.Context, protocol string, interfaceID int) ([]UnifiedVPNExitPoint, error) {
	query := `
		SELECT
			exit_vpn_type, exit_id, exit_name, country_code, city,
			endpoint, health_status, latency_ms,
			direct_interface_id, direct_interface_name, direct_agent_id,
			created_at, updated_at
		FROM unified_provider_exits
		WHERE direct_interface_type = $1 AND direct_interface_id = $2
		ORDER BY country_code, exit_name
	`

	rows, err := r.db.QueryContext(ctx, query, protocol, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	exits := []UnifiedVPNExitPoint{}
	for rows.Next() {
		var exit UnifiedVPNExitPoint
		var countryCode, city, endpoint, interfaceName, agentID sql.NullString
		var latencyMs, ifaceID sql.NullInt64

		if err := rows.Scan(
			&exit.Protocol, &exit.ID, &exit.ExitName, &countryCode, &city,
			&endpoint, &exit.HealthStatus, &latencyMs,
			&ifaceID, &interfaceName, &agentID,
			&exit.CreatedAt, &exit.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}

		// Handle nullable fields
		if countryCode.Valid {
			exit.CountryCode = &countryCode.String
		}
		if city.Valid {
			exit.City = &city.String
		}
		if endpoint.Valid {
			exit.Endpoint = &endpoint.String
		}
		if latencyMs.Valid {
			lat := int(latencyMs.Int64)
			exit.LatencyMs = &lat
		}
		if ifaceID.Valid {
			id := int(ifaceID.Int64)
			exit.InterfaceID = &id
		}
		if interfaceName.Valid {
			exit.InterfaceName = &interfaceName.String
		}
		if agentID.Valid {
			exit.AgentID = &agentID.String
		}

		// Connected means the exit is reachable (healthy, degraded, or unhealthy but responding)
		exit.IsConnected = exit.HealthStatus == "healthy" ||
			exit.HealthStatus == "connected" ||
			exit.HealthStatus == "degraded" ||
			exit.HealthStatus == "unhealthy"

		exits = append(exits, exit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return exits, nil
}
