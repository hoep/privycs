package repository

import (
	"context"
	"database/sql"
)

// HealthCheckSQL is the production *sql.DB-backed HealthCheckRepository.
type HealthCheckSQL struct {
	db *sql.DB
}

// NewHealthCheckSQL returns a HealthCheckSQL bound to the given *sql.DB.
func NewHealthCheckSQL(db *sql.DB) *HealthCheckSQL {
	return &HealthCheckSQL{db: db}
}

// ListWireGuardExitsRows -- getWireGuardExits. SQL preserved verbatim.
func (r *HealthCheckSQL) ListWireGuardExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			wp.id,
			COALESCE(wp.peer_name, '') as peer_name,
			COALESCE(wp.network_namespace, '') as namespace,
			COALESCE(wp.health_status, 'unknown') as health_status,
			wp.is_connected,
			wp.last_handshake
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
		  AND wp.network_namespace != ''
		ORDER BY wp.peer_name
	`)
}

// ListOpenVPNExitsRows -- getOpenVPNExits. SQL preserved verbatim.
func (r *HealthCheckSQL) ListOpenVPNExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			id,
			COALESCE(exit_name, '') as peer_name,
			COALESCE(network_namespace, '') as namespace,
			COALESCE(health_status, 'unknown') as health_status,
			is_active
		FROM openvpn_overlay_exits
		WHERE network_namespace IS NOT NULL
		  AND network_namespace != ''
		ORDER BY exit_name
	`)
}

// ListIPSecExitsRows -- getIPSecExits. SQL preserved verbatim.
func (r *HealthCheckSQL) ListIPSecExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			id,
			COALESCE(exit_name, '') as peer_name,
			COALESCE(network_namespace, '') as namespace,
			COALESCE(health_status, 'unknown') as health_status,
			is_active
		FROM ipsec_overlay_exits
		WHERE network_namespace IS NOT NULL
		  AND network_namespace != ''
		ORDER BY exit_name
	`)
}

// UpdateWireGuardExitHealth -- updateExitHealth wireguard branch.
func (r *HealthCheckSQL) UpdateWireGuardExitHealth(ctx context.Context, status string, isConnected bool, id int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET health_status = $1,
		    is_connected = $2,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE id = $3
	`, status, isConnected, id)
	return err
}

// UpdateIPSecExitHealth -- updateExitHealth ipsec branch.
func (r *HealthCheckSQL) UpdateIPSecExitHealth(ctx context.Context, status string, id int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_overlay_exits
		SET health_status = $1,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE id = $2
	`, status, id)
	return err
}

// UpdateOpenVPNExitHealth -- updateExitHealth default (openvpn) branch.
func (r *HealthCheckSQL) UpdateOpenVPNExitHealth(ctx context.Context, status string, id int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE openvpn_overlay_exits
		SET health_status = $1,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE id = $2
	`, status, id)
	return err
}

// GetWireGuardHealthStatsRow -- GetHealthStats wgQuery.
func (r *HealthCheckSQL) GetWireGuardHealthStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE health_status = 'healthy') as healthy,
			COUNT(*) FILTER (WHERE health_status = 'offline' OR health_status = 'unhealthy') as offline
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
	`)
}

// GetOpenVPNHealthStatsRow -- GetHealthStats ovpnQuery.
func (r *HealthCheckSQL) GetOpenVPNHealthStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE health_status = 'healthy') as healthy,
			COUNT(*) FILTER (WHERE health_status = 'offline' OR health_status = 'unhealthy') as offline
		FROM openvpn_overlay_exits
		WHERE network_namespace IS NOT NULL
	`)
}

// GetIPSecHealthStatsRow -- GetHealthStats ipsecQuery.
func (r *HealthCheckSQL) GetIPSecHealthStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE health_status = 'healthy') as healthy,
			COUNT(*) FILTER (WHERE health_status = 'offline' OR health_status = 'unhealthy') as offline
		FROM ipsec_overlay_exits
		WHERE network_namespace IS NOT NULL
	`)
}
