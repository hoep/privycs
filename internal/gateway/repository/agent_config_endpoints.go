package repository

import (
	"context"
	"database/sql"
)

// AgentConfigEndpointsRepository abstracts SQL access for the agent public-
// endpoint configuration API (cmd/gateway/agent_config_endpoints.go): the
// endpoint module desired-state lookup, the agent_configurations endpoint/DNS
// write, the agent_config_modules upsert that feeds the config stream, and
// the system_activity_events audit insert.
//
// Scope (Phase 2.69): the 6 inline-SQL sites in agent_config_endpoints.go
// (the report and get handlers share one desired-state lookup).
type AgentConfigEndpointsRepository interface {
	// GetEndpointModuleDesiredStateRow returns the desired_state JSON of an
	// agent's 'endpoint' config module (Pattern-D; ErrNoRows => unmanaged).
	GetEndpointModuleDesiredStateRow(ctx context.Context, agentID string) *sql.Row
	// EnsureAgentConfiguration inserts an agent_configurations row if absent
	// (ON CONFLICT DO NOTHING).
	EnsureAgentConfiguration(ctx context.Context, agentID string) error
	// UpdateAgentEndpoints writes the public endpoint + DNS columns on
	// agent_configurations (9 values variadic).
	UpdateAgentEndpoints(ctx context.Context, args ...interface{}) error
	// UpsertEndpointConfigModule writes the 'endpoint' module desired_state
	// (status=pending) for the config stream.
	UpsertEndpointConfigModule(ctx context.Context, agentID, desiredState string) error
	// ReleaseEndpointAdminLock sets managed_by_gateway=false on the endpoint
	// module, so the site's next address report is stored again.
	ReleaseEndpointAdminLock(ctx context.Context, agentID string) error
	// InsertSystemActivityEvent appends one system_activity_events audit row
	// (12 values variadic).
	InsertSystemActivityEvent(ctx context.Context, args ...interface{}) error

	// ListConfigModulesWithAppliedStateRows returns (module_name, applied_state)
	// for every config module of an agent that has a non-NULL applied_state --
	// the baselines the agent-manager replays on reconnect. Pattern-D
	// row-handoff. Distinct from GetEndpointModuleDesiredStateRow (single named
	// module, desired_state).
	ListConfigModulesWithAppliedStateRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
