package repository

import (
	"context"
	"database/sql"
)

// AgentConfigDriftRepository abstracts SQL access for agent config-drift
// tracking (cmd/gateway/agent_config_agent_api_handlers.go): the
// agent_config_drift items, the agent_config_modules state, and the
// agent_apply_actions audit log.
//
// Scope (Phase 2.50): the 8 inline-SQL sites in
// agent_config_agent_api_handlers.go. Drift parsing, JSON marshalling and
// message routing stay in the handlers; only the SQL boundary moves here.
type AgentConfigDriftRepository interface {
	// GetExistingDriftIDRow finds an unresolved drift item matching the
	// (agent, module, type, resource) key (Pattern-D; ErrNoRows => new).
	GetExistingDriftIDRow(ctx context.Context, agentID, moduleName, driftType, resourceType, resourcePath string) *sql.Row
	// InsertDrift appends a new active drift item (8 values, variadic).
	InsertDrift(ctx context.Context, args ...interface{}) error
	// UpdateDriftIfChanged updates an existing drift item only when the
	// expected/actual/status actually diverges (IS DISTINCT guard).
	UpdateDriftIfChanged(ctx context.Context, expectedJSON, actualJSON []byte, detectedAt string, id int64) error
	// MarkDriftsChecking flips an agent/module's unresolved drifts to
	// 'checking' before re-evaluation.
	MarkDriftsChecking(ctx context.Context, agentID, moduleName string) error
	// ResolveCheckingDrifts auto-resolves the still-'checking' drifts
	// (those no longer reported), returning rows affected.
	ResolveCheckingDrifts(ctx context.Context, agentID, moduleName string) (int64, error)
	// MarkModuleDriftDetected flags the module row drift_detected.
	MarkModuleDriftDetected(ctx context.Context, agentID, moduleName string) error
	// UpdateModuleAppliedState records the applied state + status from a
	// config_applied message (7 values, variadic).
	UpdateModuleAppliedState(ctx context.Context, args ...interface{}) error
	// InsertApplyAction appends an agent_apply_actions audit row (10
	// values, variadic).
	InsertApplyAction(ctx context.Context, args ...interface{}) error

	// InsertApplyActionWithError appends an agent_apply_actions audit row in
	// the error_message variant (no module_version column) -- the
	// report-actual-state path. 10 values variadic. Distinct from
	// InsertApplyAction's module_version projection.
	InsertApplyActionWithError(ctx context.Context, args ...interface{}) error

	// UpdateModuleAppliedStateResult is the sql.Result-returning variant of
	// UpdateModuleAppliedState (same verbatim UPDATE) for the report path,
	// which inspects RowsAffected to warn on a missing module. 7 values
	// variadic.
	UpdateModuleAppliedStateResult(ctx context.Context, args ...interface{}) (sql.Result, error)

	// --- agent_config_agent_api.go (sibling handler file) ---

	// GetAgentConfigModuleRow returns the full agent_config_modules row for
	// (agent_id, module_name) -- the agent's desired-state poll (Pattern-D).
	GetAgentConfigModuleRow(ctx context.Context, agentID, moduleName string) *sql.Row
	// TouchAgentLastSeen bumps agent_configurations.last_seen for an agent.
	TouchAgentLastSeen(ctx context.Context, agentID string) error
	// InsertDriftItemBasic appends an agent_config_drift row from the agent's
	// report (8 values variadic). Distinct from InsertDrift: this preserves
	// the sibling handler's 8-column form (no explicit resolved_at/status --
	// it relies on column defaults), so the two SQL texts stay separate.
	InsertDriftItemBasic(ctx context.Context, args ...interface{}) error
	// SetModuleDriftDetectedAt flags the module drift_detected with the
	// agent-reported detection time. Distinct from MarkModuleDriftDetected,
	// which stamps last_drift_check = NOW(); this passes the reported $1.
	SetModuleDriftDetectedAt(ctx context.Context, detectedAt interface{}, agentID, moduleName string) error
}
