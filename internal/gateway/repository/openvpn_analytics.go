package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ============================================================================
// OpenVPN Analytics Repository
// ============================================================================

// OpenVPNAnalyticsRepository handles analytics queries for OpenVPN
type OpenVPNAnalyticsRepository struct {
	db *sql.DB
}

// NewOpenVPNAnalyticsRepository creates a new OpenVPN analytics repository
func NewOpenVPNAnalyticsRepository(db *sql.DB) *OpenVPNAnalyticsRepository {
	return &OpenVPNAnalyticsRepository{db: db}
}

// OpenVPNInterfaceStats represents statistics for an OpenVPN interface
type OpenVPNInterfaceStats struct {
	InterfaceID    int       `json:"interface_id"`
	InterfaceName  string    `json:"interface_name"`
	TotalClients   int       `json:"total_clients"`
	ActiveClients  int       `json:"active_clients"`
	RevokedClients int       `json:"revoked_clients"`
	TotalBytesIn   int64     `json:"total_bytes_in"`
	TotalBytesOut  int64     `json:"total_bytes_out"`
	LastActivity   time.Time `json:"last_activity"`
	UptimeSeconds  int64     `json:"uptime_seconds"`
}

// OpenVPNClientStats represents statistics for an OpenVPN client
type OpenVPNClientStats struct {
	ClientID        int       `json:"client_id"`
	ClientName      string    `json:"client_name"`
	TotalBytesIn    int64     `json:"total_bytes_in"`
	TotalBytesOut   int64     `json:"total_bytes_out"`
	ConnectionCount int       `json:"connection_count"`
	LastConnected   time.Time `json:"last_connected"`
	TotalUptime     int64     `json:"total_uptime_seconds"`
}

// GetInterfaceStats returns statistics for an interface
func (r *OpenVPNAnalyticsRepository) GetInterfaceStats(ctx context.Context, interfaceID int) (*OpenVPNInterfaceStats, error) {
	query := `
		SELECT
			i.id,
			i.interface_name,
			COUNT(c.id) as total_clients,
			COUNT(CASE WHEN c.is_connected THEN 1 END) as active_clients,
			COUNT(CASE WHEN c.certificate_revoked THEN 1 END) as revoked_clients,
			COALESCE(SUM(c.bytes_received), 0) as total_bytes_in,
			COALESCE(SUM(c.bytes_sent), 0) as total_bytes_out
		FROM openvpn_interfaces i
		LEFT JOIN openvpn_clients c ON c.interface_id = i.id
		WHERE i.id = $1
		GROUP BY i.id, i.interface_name
	`

	stats := &OpenVPNInterfaceStats{}
	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(
		&stats.InterfaceID,
		&stats.InterfaceName,
		&stats.TotalClients,
		&stats.ActiveClients,
		&stats.RevokedClients,
		&stats.TotalBytesIn,
		&stats.TotalBytesOut,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("interface not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get interface stats: %w", err)
	}

	return stats, nil
}

// GetClientStats returns statistics for a client
//
// last_handshake is a WireGuard column and does not exist on openvpn_clients:
// the query failed with ERROR: column "last_handshake" does not exist on
// every request. The OpenVPN equivalent of "when was this client last seen"
// is last_active (connected_since is the start of the current session,
// last_connection the start of the previous one), which is what the
// last_connected alias means.
func (r *OpenVPNAnalyticsRepository) GetClientStats(ctx context.Context, clientID int) (*OpenVPNClientStats, error) {
	query := `
		SELECT
			id,
			client_name,
			COALESCE(bytes_received, 0) as total_bytes_in,
			COALESCE(bytes_sent, 0) as total_bytes_out,
			COALESCE(last_active, NOW()) as last_connected
		FROM openvpn_clients
		WHERE id = $1
	`

	stats := &OpenVPNClientStats{}
	err := r.db.QueryRowContext(ctx, query, clientID).Scan(
		&stats.ClientID,
		&stats.ClientName,
		&stats.TotalBytesIn,
		&stats.TotalBytesOut,
		&stats.LastConnected,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("client not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get client stats: %w", err)
	}

	// Set defaults for fields not yet tracked
	stats.ConnectionCount = 0
	stats.TotalUptime = 0

	return stats, nil
}

// GetTopClients returns top clients by data usage
//
// Same defect and same fix as GetClientStats: openvpn_clients has no
// last_handshake column, its last-seen timestamp is last_active.
func (r *OpenVPNAnalyticsRepository) GetTopClients(ctx context.Context, interfaceID int, limit int) ([]OpenVPNClientStats, error) {
	query := `
		SELECT
			id,
			client_name,
			COALESCE(bytes_received, 0) as total_bytes_in,
			COALESCE(bytes_sent, 0) as total_bytes_out,
			COALESCE(last_active, NOW()) as last_connected
		FROM openvpn_clients
		WHERE interface_id = $1
		ORDER BY (COALESCE(bytes_received, 0) + COALESCE(bytes_sent, 0)) DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, interfaceID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query top clients: %w", err)
	}
	defer rows.Close()

	var clients []OpenVPNClientStats
	for rows.Next() {
		var stats OpenVPNClientStats
		if err := rows.Scan(
			&stats.ClientID,
			&stats.ClientName,
			&stats.TotalBytesIn,
			&stats.TotalBytesOut,
			&stats.LastConnected,
		); err != nil {
			return nil, fmt.Errorf("failed to scan client stats: %w", err)
		}
		stats.ConnectionCount = 0
		stats.TotalUptime = 0
		clients = append(clients, stats)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate client stats: %w", err)
	}

	return clients, nil
}

// GetConnectionHistory returns connection history for an interface
func (r *OpenVPNAnalyticsRepository) GetConnectionHistory(ctx context.Context, interfaceID int, hours int) ([]map[string]interface{}, error) {
	// TODO: Implement actual connection history tracking
	// For now, return empty result
	return []map[string]interface{}{}, nil
}
