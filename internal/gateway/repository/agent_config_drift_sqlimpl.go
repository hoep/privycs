package repository

import (
	"context"
	"database/sql"
)

// AgentConfigDriftSQL is the production *sql.DB-backed
// AgentConfigDriftRepository.
type AgentConfigDriftSQL struct {
	db *sql.DB
}

// NewAgentConfigDriftSQL returns an AgentConfigDriftSQL bound to the given
// *sql.DB.
func NewAgentConfigDriftSQL(db *sql.DB) *AgentConfigDriftSQL {
	return &AgentConfigDriftSQL{db: db}
}

// GetExistingDriftIDRow -- upsertDriftItem lookup. SQL preserved verbatim.
func (r *AgentConfigDriftSQL) GetExistingDriftIDRow(ctx context.Context, agentID, moduleName, driftType, resourceType, resourcePath string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id FROM agent_config_drift
		WHERE agent_id = $1 AND module_name = $2 AND drift_type = $3
		  AND resource_type = $4 AND resource_path = $5 AND resolved_at IS NULL
		LIMIT 1`,
		agentID, moduleName, driftType, resourceType, resourcePath)
}

// IsDriftDismissed reports whether the same drift (same resource, same actual
// value) was resolved as ignored or accepted. Without this check the next
// detection inserted it again, so Ignore and Accept never lasted.
func (r *AgentConfigDriftSQL) IsDriftDismissed(ctx context.Context, agentID, moduleName, driftType, resourceType, resourcePath string, actualJSON []byte) (bool, error) {
	var dismissed bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM agent_config_drift
			WHERE agent_id = $1 AND module_name = $2 AND drift_type = $3
			  AND resource_type = $4 AND resource_path = $5
			  AND resolved_at IS NOT NULL
			  AND (resolution = 'ignored' OR resolution LIKE 'accepted%')
			  AND actual_value IS NOT DISTINCT FROM $6::jsonb
		)`, agentID, moduleName, driftType, resourceType, resourcePath, actualJSON).Scan(&dismissed)
	return dismissed, err
}

// InsertDrift -- upsertDriftItem insert branch. SQL preserved verbatim
// (resolved_at NULL, status 'active'; 8 values variadic).
func (r *AgentConfigDriftSQL) InsertDrift(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_config_drift
		(agent_id, module_name, drift_type, resource_type, resource_path,
		 expected_value, actual_value, detected_at, resolved_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL, 'active')`, args...)
	return err
}

// UpdateDriftIfChanged -- upsertDriftItem conditional update. SQL
// preserved verbatim (IS DISTINCT FROM guard skips no-op writes).
func (r *AgentConfigDriftSQL) UpdateDriftIfChanged(ctx context.Context, expectedJSON, actualJSON []byte, detectedAt string, id int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_config_drift
		SET expected_value = $1, actual_value = $2, detected_at = $3, status = 'active'
		WHERE id = $4
		  AND (expected_value IS DISTINCT FROM $1::jsonb
		    OR actual_value   IS DISTINCT FROM $2::jsonb
		    OR status         <> 'active')`,
		expectedJSON, actualJSON, detectedAt, id)
	return err
}

// MarkDriftsChecking -- handleDriftDetected pre-pass. SQL preserved verbatim.
func (r *AgentConfigDriftSQL) MarkDriftsChecking(ctx context.Context, agentID, moduleName string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE agent_config_drift SET status = 'checking'
		WHERE agent_id = $1 AND module_name = $2 AND resolved_at IS NULL`, agentID, moduleName)
	return err
}

// ResolveCheckingDrifts -- handleDriftDetected auto-resolve. SQL preserved
// verbatim. Returns rows affected.
func (r *AgentConfigDriftSQL) ResolveCheckingDrifts(ctx context.Context, agentID, moduleName string) (int64, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE agent_config_drift SET resolved_at = NOW(),
		resolution = 'auto_resolved', status = 'resolved'
		WHERE agent_id = $1 AND module_name = $2 AND status = 'checking'`, agentID, moduleName)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return n, nil
}

// MarkModuleDriftDetected -- handleDriftDetected module flag. SQL preserved
// verbatim.
func (r *AgentConfigDriftSQL) MarkModuleDriftDetected(ctx context.Context, agentID, moduleName string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE agent_config_modules SET status = 'drift_detected',
		last_drift_check = NOW() WHERE agent_id = $1 AND module_name = $2`, agentID, moduleName)
	return err
}

// UpdateModuleAppliedState -- writeConfigAppliedToDB module update. SQL
// preserved verbatim (7 values variadic).
func (r *AgentConfigDriftSQL) UpdateModuleAppliedState(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `UPDATE agent_config_modules SET applied_state = $1, status = $2,
		apply_status_message = $3, last_applied_at = $4, updated_at = $5
		WHERE agent_id = $6 AND module_name = $7`, args...)
	return err
}

// InsertApplyAction -- writeConfigAppliedToDB audit insert. SQL preserved
// verbatim (10 values variadic).
func (r *AgentConfigDriftSQL) InsertApplyAction(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO agent_apply_actions (agent_id, module_name, module_version,
		action_type, action_status, changes_applied, execution_time_ms, triggered_by,
		started_at, completed_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, args...)
	return err
}

// UpdateModuleAppliedStateResult -- reportActualState module update (returns
// sql.Result for the RowsAffected warning). SQL preserved verbatim (7 values
// variadic; byte-identical to UpdateModuleAppliedState).
func (r *AgentConfigDriftSQL) UpdateModuleAppliedStateResult(ctx context.Context, args ...interface{}) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE agent_config_modules
		SET
			applied_state = $1,
			status = $2,
			apply_status_message = $3,
			last_applied_at = $4,
			updated_at = $5
		WHERE agent_id = $6 AND module_name = $7
	`, args...)
}

// InsertApplyActionWithError -- logAgentApplyAction. SQL preserved verbatim
// (error_message variant, 10 values variadic).
func (r *AgentConfigDriftSQL) InsertApplyActionWithError(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_apply_actions (
			agent_id, module_name, action_type, action_status,
			changes_applied, execution_time_ms, error_message,
			triggered_by, started_at, completed_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
	`, args...)
	return err
}

// --- agent_config_agent_api.go (sibling handler file) ---

// GetAgentConfigModuleRow -- handleGetDesiredState. SQL preserved verbatim.
func (r *AgentConfigDriftSQL) GetAgentConfigModuleRow(ctx context.Context, agentID, moduleName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, agent_id, module_name, module_version, desired_state,
		       status, auto_apply, created_at, updated_at
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`, agentID, moduleName)
}

// GetModuleVersion returns the current integer module_version for an
// agent+module (used to stamp apply-action audit rows with the real version).
func (r *AgentConfigDriftSQL) GetModuleVersion(ctx context.Context, agentID, moduleName string) (int, error) {
	var v int
	err := r.db.QueryRowContext(ctx,
		`SELECT module_version FROM agent_config_modules WHERE agent_id = $1 AND module_name = $2`,
		agentID, moduleName,
	).Scan(&v)
	return v, err
}

// TouchAgentLastSeen -- handleGetDesiredState last_seen bump. SQL preserved
// verbatim.
func (r *AgentConfigDriftSQL) TouchAgentLastSeen(ctx context.Context, agentID string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE agent_configurations SET last_seen = NOW() WHERE agent_id = $1", agentID)
	return err
}

// InsertDriftItemBasic -- handleReportDrift insert. SQL preserved verbatim
// (8-column form; distinct from InsertDrift).
func (r *AgentConfigDriftSQL) InsertDriftItemBasic(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_config_drift
		(agent_id, module_name, drift_type, resource_type, resource_path,
		 expected_value, actual_value, detected_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, args...)
	return err
}

// SetModuleDriftDetectedAt -- handleReportDrift module flag. SQL preserved
// verbatim (agent-reported detection time; distinct from
// MarkModuleDriftDetected).
func (r *AgentConfigDriftSQL) SetModuleDriftDetectedAt(ctx context.Context, detectedAt interface{}, agentID, moduleName string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_config_modules
		SET status = 'drift_detected',
		    last_drift_check = $1
		WHERE agent_id = $2 AND module_name = $3`, detectedAt, agentID, moduleName)
	return err
}
