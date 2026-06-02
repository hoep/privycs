package repository

import (
	"context"
	"database/sql"
	"time"
)

// DashboardSQL is the production *sql.DB-backed DashboardRepository.
type DashboardSQL struct {
	db *sql.DB
}

// NewDashboardSQL returns a DashboardSQL bound to the given *sql.DB.
func NewDashboardSQL(db *sql.DB) *DashboardSQL {
	return &DashboardSQL{db: db}
}

// ListAgentGeoRows -- HandleDashboardGeo agent IP source. SQL preserved
// verbatim.
func (r *DashboardSQL) ListAgentGeoRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT agent_id, COALESCE(public_ipv4, ''), COALESCE(public_fqdn, '') FROM agent_configurations`)
}

// QueryBandwidthHistoryRows -- HandleBandwidthHistory. interval and table are
// caller-validated allowlist literals; SQL preserved verbatim.
func (r *DashboardSQL) QueryBandwidthHistoryRows(ctx context.Context, interval, table string, since time.Time) (*sql.Rows, error) {
	// #nosec G202 -- interval and table are hardcoded literals set by a validated switch (invalid range -> HTTP 400)
	query := `SELECT date_trunc('` + interval + `', time) as bucket,
		COALESCE(SUM(rx_bytes), 0) as rx,
		COALESCE(SUM(tx_bytes), 0) as tx
	FROM ` + table + `
	WHERE time > $1
	GROUP BY bucket ORDER BY bucket`
	return r.db.QueryContext(ctx, query, since)
}
