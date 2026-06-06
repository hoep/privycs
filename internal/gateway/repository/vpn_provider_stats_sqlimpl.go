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
		SELECT
			COALESCE(COUNT(*) FILTER (WHERE is_connected = true), 0) as connected_peers,
			COALESCE(COUNT(*) FILTER (WHERE is_connected = true AND health_status = 'healthy'), 0) as healthy_peers
		FROM wireguard_peers
		WHERE interface_id IN (SELECT id FROM overlay_provider_interfaces)
	`)
}
