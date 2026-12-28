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

// ListOfflineWireGuardExitsRows -- getOfflineWireGuardExits. An exit without
// autostart is switched off, not broken.
func (r *ExitRecoverySQL) ListOfflineWireGuardExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT wp.id, wp.peer_name, wp.network_namespace, wp.health_status, wp.is_connected, wi.agent_id
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wi.interface_role = 'overlay_providers'
		  AND wp.network_namespace IS NOT NULL
		  AND wp.overlay_autostart
		  AND wp.health_status IN ('offline', 'unhealthy')
		ORDER BY wp.updated_at ASC
		LIMIT 10
	`)
}

// ListOfflineOpenVPNExitsRows -- getOfflineOpenVPNExits. An exit without
// autostart is switched off, not broken; is_active is not a sign for either.
func (r *ExitRecoverySQL) ListOfflineOpenVPNExitsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT e.id, e.exit_name, e.network_namespace, e.health_status, COALESCE(e.is_active, false), p.agent_id
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON p.id = e.provider_id
		WHERE e.network_namespace IS NOT NULL
		  AND e.autostart
		  AND e.health_status IN ('offline', 'unhealthy')
		ORDER BY e.updated_at ASC
		LIMIT 10
	`)
}
