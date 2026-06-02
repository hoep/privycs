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

// ListAgentVersionsRows -- dashboard-updates agent version table. SQL
// preserved verbatim.
func (r *DashboardSQL) ListAgentVersionsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT agent_id, COALESCE(agent_hostname, agent_id) as display_name,
		       COALESCE(agent_version, '') as agent_version
		FROM agent_configurations ORDER BY agent_id
	`)
}

// GetAgentDisplayNameRow -- resolveAgentDisplayName. SQL preserved verbatim.
func (r *DashboardSQL) GetAgentDisplayNameRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT COALESCE(agent_hostname, $1) FROM agent_configurations WHERE agent_id = $1", agentID)
}
