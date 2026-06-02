package repository

import (
	"context"
	"database/sql"
)

// AgentConfigEndpointsSQL is the production *sql.DB-backed
// AgentConfigEndpointsRepository.
type AgentConfigEndpointsSQL struct {
	db *sql.DB
}

// NewAgentConfigEndpointsSQL returns an AgentConfigEndpointsSQL bound to the
// given *sql.DB.
func NewAgentConfigEndpointsSQL(db *sql.DB) *AgentConfigEndpointsSQL {
	return &AgentConfigEndpointsSQL{db: db}
}

// GetEndpointModuleDesiredStateRow -- handleAgentReportPublicEndpoints /
// handleGetEndpointConfig lookup. SQL preserved verbatim.
func (r *AgentConfigEndpointsSQL) GetEndpointModuleDesiredStateRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT desired_state
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = 'endpoint'`, agentID)
}

// EnsureAgentConfiguration -- updateEndpoints existence guard. SQL preserved
// verbatim.
func (r *AgentConfigEndpointsSQL) EnsureAgentConfiguration(ctx context.Context, agentID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_configurations (agent_id, status)
		VALUES ($1, 'active')
		ON CONFLICT (agent_id) DO NOTHING`, agentID)
	return err
}

// UpdateAgentEndpoints -- updateEndpoints public endpoint/DNS write. SQL
// preserved verbatim (9 values variadic).
func (r *AgentConfigEndpointsSQL) UpdateAgentEndpoints(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_configurations
		SET public_ipv4 = $1,
		    public_ipv6 = $2,
		    public_fqdn = $3,
		    endpoint_preference = $4,
		    dns_ipv4_primary = $5,
		    dns_ipv4_secondary = $6,
		    dns_ipv6_primary = $7,
		    dns_ipv6_secondary = $8,
		    updated_at = NOW()
		WHERE agent_id = $9`, args...)
	return err
}

// UpsertEndpointConfigModule -- updateEndpoints config-stream write. SQL
// preserved verbatim.
func (r *AgentConfigEndpointsSQL) UpsertEndpointConfigModule(ctx context.Context, agentID, desiredState string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_config_modules (agent_id, module_name, module_version, desired_state, status, auto_apply)
		VALUES ($1, 'endpoint', 1, $2, 'pending', true)
		ON CONFLICT (agent_id, module_name)
		DO UPDATE SET desired_state = EXCLUDED.desired_state,
		              module_version = 1,
		              status = 'pending',
		              updated_at = NOW()`, agentID, desiredState)
	return err
}

// InsertSystemActivityEvent -- logEndpointConfigurationChange audit insert.
// SQL preserved verbatim (12 values variadic).
func (r *AgentConfigEndpointsSQL) InsertSystemActivityEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_activity_events (
			event_id, event_type, actor_type, actor_id, actor_username,
			target_type, target_id, target_name, details, severity, success, event_timestamp
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW()
		)`, args...)
	return err
}

// ListConfigModulesWithAppliedStateRows -- agent-manager config-baseline replay
// load. SQL preserved verbatim.
func (r *AgentConfigEndpointsSQL) ListConfigModulesWithAppliedStateRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT module_name, applied_state
		FROM agent_config_modules
		WHERE agent_id = $1 AND applied_state IS NOT NULL`,
		agentID,
	)
}
