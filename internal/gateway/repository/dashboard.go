package repository

import (
	"context"
	"database/sql"
	"time"
)

// DashboardRepository serves the read-only aggregate queries behind the
// dashboard views (geo map, bandwidth charts). All methods hand back raw
// *sql.Rows because the scan target structs live in package main.
type DashboardRepository interface {
	// ListAgentGeoRows returns (agent_id, public_ipv4, public_fqdn) for every
	// configured agent -- the geo-map IP source.
	ListAgentGeoRows(ctx context.Context) (*sql.Rows, error)

	// QueryBandwidthHistoryRows returns the bucketed rx/tx aggregate for a
	// dashboard chart. interval and table are caller-validated allowlist
	// literals (a closed switch that 400s on anything else).
	QueryBandwidthHistoryRows(ctx context.Context, interval, table string, since time.Time) (*sql.Rows, error)
}
