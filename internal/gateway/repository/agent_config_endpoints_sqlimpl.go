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

// UpdateAgentEndpoints -- updateEndpoints public endpoint/DNS write (9 values
// variadic). A NULL DNS value keeps the stored one.
func (r *AgentConfigEndpointsSQL) UpdateAgentEndpoints(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_configurations
		SET public_ipv4 = $1,
		    public_ipv6 = $2,
		    public_fqdn = $3,
		    endpoint_preference = $4,
		    dns_ipv4_primary = COALESCE($5, dns_ipv4_primary),
		    dns_ipv4_secondary = COALESCE($6, dns_ipv4_secondary),
		    dns_ipv6_primary = COALESCE($7, dns_ipv6_primary),
		    dns_ipv6_secondary = COALESCE($8, dns_ipv6_secondary),
		    updated_at = NOW()
		WHERE agent_id = $9`, args...)
	return err
}

// UpdateAgentPublicIPs writes only the auto-detected public addresses. An
// empty value keeps the stored one, and FQDN, preference and DNS servers are
// never touched.
func (r *AgentConfigEndpointsSQL) UpdateAgentPublicIPs(ctx context.Context, agentID, ipv4, ipv6 string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_configurations
		SET public_ipv4 = COALESCE(NULLIF($1, ''), public_ipv4),
		    public_ipv6 = COALESCE(NULLIF($2, ''), public_ipv6),
		    updated_at = NOW()
		WHERE agent_id = $3`, ipv4, ipv6, agentID)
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

// ReleaseEndpointAdminLock clears the admin lock on the endpoint module. The
// stored addresses, FQDN, preference and DNS servers stay; only the flag that
// makes the gateway ignore the site's own reports is turned off. Without a
// module row there is no lock and nothing changes.
func (r *AgentConfigEndpointsSQL) ReleaseEndpointAdminLock(ctx context.Context, agentID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_config_modules
		SET desired_state = jsonb_set(desired_state, '{managed_by_gateway}', 'false'::jsonb, true),
		    updated_at = NOW()
		WHERE agent_id = $1 AND module_name = 'endpoint'`, agentID)
	return err
}

// InsertSystemActivityEvent -- logEndpointConfigurationChange audit insert
// (11 values variadic, event_timestamp is server-side).
//
// The migrated INSERT had two defects and every endpoint-configuration change
// therefore lost its audit row:
//
//  1. system_activity_events has no details column -- the free-text payload
//     column is metadata (jsonb). PostgreSQL reported only this one:
//     ERROR: column "details" of relation "system_activity_events" does not
//     exist. The caller passes a human-readable summary string, so it is
//     wrapped with jsonb_build_object rather than cast, which keeps the column
//     valid jsonb and matches the {"agent_name": ...} shape already stored by
//     the other writers.
//  2. event_category is NOT NULL with no default and was omitted, so even
//     after the rename the statement would still have failed at execute time
//     on a not-null violation. This method has exactly one caller
//     (logEndpointConfigurationChange, event_type "endpoint_config_updated"),
//     an agent-lifecycle event, so it is categorised 'service' -- the same
//     category the existing rows use for agent_connected / agent_disconnected.
//     The taxonomy in use is auth / security / service / vpn.
func (r *AgentConfigEndpointsSQL) InsertSystemActivityEvent(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO system_activity_events (
			event_id, event_type, event_category, actor_type, actor_id, actor_username,
			target_type, target_id, target_name, metadata, severity, success, event_timestamp
		) VALUES (
			$1, $2, 'service', $3, $4, $5, $6, $7, $8,
			jsonb_build_object('details', $9::text), $10, $11, NOW()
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
