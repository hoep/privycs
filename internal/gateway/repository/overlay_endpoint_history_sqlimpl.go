package repository

import (
	"context"
	"database/sql"
)

// OverlayEndpointHistorySQL is the production *sql.DB-backed
// OverlayEndpointHistoryRepository.
type OverlayEndpointHistorySQL struct {
	db *sql.DB
}

// NewOverlayEndpointHistorySQL returns an OverlayEndpointHistorySQL bound to the
// given *sql.DB.
func NewOverlayEndpointHistorySQL(db *sql.DB) *OverlayEndpointHistorySQL {
	return &OverlayEndpointHistorySQL{db: db}
}

// GetWireGuardExitDetailsRow -- recordExitHealthChange WireGuard lookup. SQL
// preserved verbatim.
func (r *OverlayEndpointHistorySQL) GetWireGuardExitDetailsRow(ctx context.Context, peerName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT p.id, p.endpoint, COALESCE(p.provider_country_code, p.country_code), i.agent_id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.peer_name = $1
		LIMIT 1
	`, peerName)
}

// GetOpenVPNExitDetailsRow -- recordExitHealthChange OpenVPN lookup. SQL
// preserved verbatim.
func (r *OverlayEndpointHistorySQL) GetOpenVPNExitDetailsRow(ctx context.Context, exitName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT e.id, COALESCE(e.server_ip, e.server_hostname), e.country_code, p.agent_id
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE e.exit_name = $1
		LIMIT 1
	`, exitName)
}

// InsertHealthChangeEvent -- recordExitHealthChange audit insert. SQL preserved
// verbatim.
func (r *OverlayEndpointHistorySQL) InsertHealthChangeEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO overlay_endpoint_history (
			event_type, exit_peer_id, exit_peer_name, exit_endpoint, exit_country,
			old_status, new_status, latency_ms, trigger_reason, agent_id, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
	`, args...)
	return err
}
