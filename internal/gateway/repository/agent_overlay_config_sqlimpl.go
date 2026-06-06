package repository

import (
	"context"
	"database/sql"
)

// AgentOverlayConfigSQL is the production *sql.DB-backed
// AgentOverlayConfigRepository.
type AgentOverlayConfigSQL struct {
	db *sql.DB
}

// NewAgentOverlayConfigSQL returns an AgentOverlayConfigSQL bound to the given
// *sql.DB.
func NewAgentOverlayConfigSQL(db *sql.DB) *AgentOverlayConfigSQL {
	return &AgentOverlayConfigSQL{db: db}
}

// GetOverlayConfigRow -- handleGetAgentOverlayConfig. SQL preserved verbatim.
func (r *AgentOverlayConfigSQL) GetOverlayConfigRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(overlay_veth_base_subnet::text, '10.200.0.0/16'),
			COALESCE(overlay_veth_prefix_length, 30)
		FROM agent_configurations
		WHERE agent_id = $1
	`, agentID)
}

// UpdateOverlayConfig -- handleUpdateAgentOverlayConfig. SQL preserved verbatim
// (3 values variadic: subnet, prefix, agent_id).
func (r *AgentOverlayConfigSQL) UpdateOverlayConfig(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE agent_configurations
		SET
			overlay_veth_base_subnet = $1::cidr,
			overlay_veth_prefix_length = $2,
			updated_at = NOW()
		WHERE agent_id = $3
	`, args...)
}
