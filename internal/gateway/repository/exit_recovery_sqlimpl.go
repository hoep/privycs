package repository

import (
	"context"
	"database/sql"
)

// ExitRecoverySQL is the production *sql.DB-backed ExitRecoveryRepository.
type ExitRecoverySQL struct {
	db *sql.DB
}

// NewExitRecoverySQL returns an ExitRecoverySQL bound to the given *sql.DB.
func NewExitRecoverySQL(db *sql.DB) *ExitRecoverySQL {
	return &ExitRecoverySQL{db: db}
}

// GetOpenVPNExitConfigRow -- restartOpenVPNExit config load. SQL preserved
// verbatim.
func (r *ExitRecoverySQL) GetOpenVPNExitConfigRow(ctx context.Context, exitName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(extra_config, ''),
			server_hostname,
			port,
			protocol
		FROM openvpn_overlay_exits
		WHERE exit_name = $1
	`, exitName)
}

// ListOfflineWireGuardExitsRows -- getOfflineWireGuardExits. SQL preserved
// verbatim.
func (r *ExitRecoverySQL) ListOfflineWireGuardExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT wp.id, wp.peer_name, wp.network_namespace, wp.health_status, wp.is_connected
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
		  AND wp.health_status IN ('offline', 'unhealthy')
		ORDER BY wp.updated_at ASC
		LIMIT 10
	`)
}

// ListOfflineOpenVPNExitsRows -- getOfflineOpenVPNExits. SQL preserved verbatim.
func (r *ExitRecoverySQL) ListOfflineOpenVPNExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, exit_name, network_namespace, health_status, is_active
		FROM openvpn_overlay_exits
		WHERE network_namespace IS NOT NULL
		  AND health_status IN ('offline', 'unhealthy')
		ORDER BY updated_at ASC
		LIMIT 10
	`)
}
