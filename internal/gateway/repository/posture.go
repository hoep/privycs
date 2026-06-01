package repository

import (
	"context"
	"database/sql"
)

// PostureRepository covers SQL against the device-posture / compliance
// tables: posture_reports (one row per agent, current compliance
// state + hysteresis counters), posture_report_history (append-only
// status-change timeline), and the posture_policies + posture_policy_rules
// pair that drives rule evaluation.
//
// Scope (Phase 2.24): the nine inline-SQL sites in
// cmd/gateway/posture_report_handler.go's HandlePostureReport event
// handler and its getActiveRules cache loader. The hysteresis /
// enforcement-gating business logic stays in the handler; only the
// SQL boundary moves here.
type PostureRepository interface {
	// GetPostureReportStateRow returns *sql.Row with the 3-col
	// projection (compliance_status, consecutive_non_compliant,
	// last_enforcement_at) for an agent's current posture row. Used
	// at the top of HandlePostureReport to load the previous state
	// for hysteresis, history-delta and cooldown decisions.
	// Pattern-D row-handoff: the scan targets mix sql.NullString /
	// int / sql.NullTime and live in package main.
	GetPostureReportStateRow(ctx context.Context, agentID string) *sql.Row

	// UpsertDegradedPostureReport writes the degraded-report branch:
	// INSERT ... ON CONFLICT (agent_id) DO UPDATE that records the
	// report as a signal-of-life with compliance_status='degraded',
	// resets consecutive_non_compliant to 0, and increments
	// consecutive_errors. SQL preserved verbatim including the
	// literal '[]' violations and 'degraded' status.
	UpsertDegradedPostureReport(ctx context.Context, agentID string, reportJSON []byte) error

	// InsertPostureHistory appends a posture_report_history row. Used
	// by two sites: the degraded-entry transition (which passes
	// status="degraded", violations="[]") and the general
	// status-change transition (which passes the computed status +
	// violations JSON). The source had these as two near-identical
	// INSERTs differing only in literal-vs-parameter for status /
	// violations; collapsing them through parameters is a
	// parameter-substitution-only delta from pure-move.
	InsertPostureHistory(ctx context.Context, agentID, complianceStatus string, violationsJSON, reportJSON []byte) error

	// UpsertPostureReport writes the healthy-report branch:
	// INSERT ... ON CONFLICT (agent_id) DO UPDATE with the
	// hysteresis counters. last_compliant_at uses the EXCLUDED +
	// COALESCE trick (caller passes NOW() when compliant, nil
	// otherwise) so the existing value is preserved across
	// non-compliant rows. consecutive_errors is reset to 0 on a
	// non-degraded report. SQL preserved verbatim.
	UpsertPostureReport(ctx context.Context, agentID string, reportJSON []byte, complianceStatus string, violationsJSON []byte, consecutiveNonCompliant int, lastCompliantAt interface{}) error

	// SetPostureEnforcement writes last_enforcement_at = NOW() +
	// last_enforcement_action onto an agent's posture row. Used by
	// three sites: the two 'none' lift-paths (cooldown lift and
	// normal lift) and the enforce-path (which passes the actual
	// action string). The two 'none' sites had a literal
	// last_enforcement_action = 'none'; passing "none" as the
	// parameter collapses all three onto one method
	// (parameter-substitution-only).
	SetPostureEnforcement(ctx context.Context, agentID, action string) error

	// ListActivePostureRulesRows returns *sql.Rows with the 6-col
	// projection (policy id, name, action, rule check_type, operator,
	// expected_value) for all enabled posture policies joined to
	// their rules, ordered by policy priority DESC. Used by
	// getActiveRules to refresh the in-memory rule cache. Pattern-D
	// row-handoff.
	ListActivePostureRulesRows(ctx context.Context) (*sql.Rows, error)
}
