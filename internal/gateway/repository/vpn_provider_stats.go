package repository

import (
	"context"
	"database/sql"
)

// VPNProviderStatsRepository computes the overlay-provider peer roll-up shown
// on the dashboard (connected / healthy counts across overlay_providers
// interfaces).
type VPNProviderStatsRepository interface {
	// GetVPNProviderPeerStatsRow returns (connected_peers, healthy_peers) for
	// peers on overlay_providers interfaces. Pattern-D row-handoff: the caller
	// scans into its VPNProviderPeerStats struct.
	GetVPNProviderPeerStatsRow(ctx context.Context) *sql.Row
}
