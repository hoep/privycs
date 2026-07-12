package repository

import (
	"context"
	"database/sql"
)

// AgentIntervalsSQL is the production *sql.DB-backed AgentIntervalsRepository.
type AgentIntervalsSQL struct {
	db *sql.DB
}

// NewAgentIntervalsSQL returns an AgentIntervalsSQL bound to the given *sql.DB.
func NewAgentIntervalsSQL(db *sql.DB) *AgentIntervalsSQL {
	return &AgentIntervalsSQL{db: db}
}

// GetAgentIntervalsRow -- handleGetAgentIntervals. SQL preserved verbatim.
func (r *AgentIntervalsSQL) GetAgentIntervalsRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(metrics_collection_interval, '5s'),
			COALESCE(vpn_monitor_interval, '5s'),
			COALESCE(crowdsec_report_interval, '5m'),
			COALESCE(firewall_drift_check_interval, '30s'),
			COALESCE(vpn_traffic_metrics_interval, '30s'),
			COALESCE(overlay_health_check_interval, '1m')
		FROM agent_configurations
		WHERE agent_id = $1
	`, agentID)
}

// UpdateAgentIntervals -- handleUpdateAgentIntervals. SQL preserved verbatim
// (7 values variadic: six intervals + agent_id).
func (r *AgentIntervalsSQL) UpdateAgentIntervals(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE agent_configurations
		SET
			metrics_collection_interval = $1,
			vpn_monitor_interval = $2,
			crowdsec_report_interval = $3,
			firewall_drift_check_interval = $4,
			vpn_traffic_metrics_interval = $5,
			overlay_health_check_interval = $6,
			updated_at = NOW()
		WHERE agent_id = $7
	`, args...)
}
