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
}
