package repository

import (
	"context"
	"database/sql"
)

// VPNProviderStatsSQL is the production *sql.DB-backed
// VPNProviderStatsRepository.
type VPNProviderStatsSQL struct {
	db *sql.DB
}

// NewVPNProviderStatsSQL returns a VPNProviderStatsSQL bound to the given
// *sql.DB.
func NewVPNProviderStatsSQL(db *sql.DB) *VPNProviderStatsSQL {
	return &VPNProviderStatsSQL{db: db}
}

// GetVPNProviderPeerStatsRow -- GetVPNProviderPeerStats. SQL preserved
// verbatim including the overlay_provider_interfaces CTE.
func (r *VPNProviderStatsSQL) GetVPNProviderPeerStatsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		WITH overlay_provider_interfaces AS (
			-- Get all overlay provider interface IDs (interface_role = 'overlay_providers')
			SELECT id
			FROM wireguard_interfaces
			WHERE interface_role = 'overlay_providers'
		)
		-- Overlay exit peers carry their live state in network_namespace (the agent
		-- sets it when the exit's tunnel is up inside its namespace), NOT in
		-- is_connected -- which the agent does not maintain for overlay-provider
		-- peers (it stays false even while the exit handshakes, e.g. all of
		-- agent-privycs-us's exits). Gating on is_connected made every WG overlay
		-- exit count as 0. Use network_namespace, the predicate the OpenVPN/IPSec
		-- overlay-exit counts already use.
		SELECT
			COALESCE(COUNT(*) FILTER (WHERE network_namespace IS NOT NULL AND network_namespace <> ''), 0) as connected_peers,
			COALESCE(COUNT(*) FILTER (WHERE network_namespace IS NOT NULL AND network_namespace <> '' AND health_status = 'healthy'), 0) as healthy_peers
		FROM wireguard_peers
		WHERE interface_id IN (SELECT id FROM overlay_provider_interfaces)
	`)
}
