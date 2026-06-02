package repository

import (
	"context"
	"database/sql"
)

// AgentIntervalsRepository reads and writes the per-agent polling-interval
// columns on agent_configurations (metrics/vpn-monitor/crowdsec/firewall-drift/
// vpn-traffic/overlay-health).
type AgentIntervalsRepository interface {
	// GetAgentIntervalsRow returns the six COALESCEd interval columns for an
	// agent. Pattern-D row-handoff: the caller scans into its
	// AgentIntervalsConfig and treats sql.ErrNoRows as "use defaults".
	GetAgentIntervalsRow(ctx context.Context, agentID string) *sql.Row

	// UpdateAgentIntervals writes all six interval columns for an agent and
	// returns sql.Result (the caller inspects RowsAffected). The seven values
	// (six intervals + agent_id) are passed variadically.
	UpdateAgentIntervals(ctx context.Context, args ...interface{}) (sql.Result, error)
}
