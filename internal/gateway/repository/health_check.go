package repository

import (
	"context"
	"database/sql"
)

// HealthCheckRepository abstracts SQL access for the DirectHealthChecker
// (cmd/gateway/direct_health_checker.go): listing the overlay exits to
// ping (WireGuard peers in the overlay_providers role, OpenVPN
// overlay-exit rows), writing back the ping result, and the health-stats
// roll-ups. The ping/handshake probing and concurrency stay in the
// checker; only the SQL boundary moves here.
//
// Scope (Phase 2.42): the 9 inline-SQL sites in direct_health_checker.go.
type HealthCheckRepository interface {
	// ListWireGuardExitsRows / ListOpenVPNExitsRows
	// return the namespaced exits to probe (Pattern-D row-handoff; the
	// ExitHealth scan struct lives in package main).
	ListWireGuardExitsRows(ctx context.Context) (*sql.Rows, error)
	ListOpenVPNExitsRows(ctx context.Context) (*sql.Rows, error)

	// UpdateWireGuardExitHealth writes health_status + is_connected +
	// last_health_check for a WG overlay peer (is_active untouched).
	UpdateWireGuardExitHealth(ctx context.Context, status string, isConnected bool, id int) error
	// UpdateOpenVPNExitHealth writes health_status + last_health_check
	// (that table has no per-check is_connected).
	UpdateOpenVPNExitHealth(ctx context.Context, status string, id int) error

	// GetWireGuardHealthStatsRow / GetOpenVPNHealthStatsRow return
	// (healthy, offline) counts (Pattern-D).
	GetWireGuardHealthStatsRow(ctx context.Context) *sql.Row
	GetOpenVPNHealthStatsRow(ctx context.Context) *sql.Row
}
