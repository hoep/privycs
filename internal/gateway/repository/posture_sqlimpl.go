package repository

import (
	"context"
	"database/sql"
)

// PostureSQL is the production *sql.DB-backed PostureRepository.
type PostureSQL struct {
	db *sql.DB
}

// NewPostureSQL returns a PostureSQL bound to the given *sql.DB.
func NewPostureSQL(db *sql.DB) *PostureSQL {
	return &PostureSQL{db: db}
}

// GetPostureReportStateRow migrated from
// cmd/gateway/posture_report_handler.go's HandlePostureReport
// previous-state load. SQL preserved verbatim.
func (r *PostureSQL) GetPostureReportStateRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT compliance_status, consecutive_non_compliant, last_enforcement_at
		FROM posture_reports WHERE agent_id = $1
	`, agentID)
}

// UpsertDegradedPostureReport migrated from
// cmd/gateway/posture_report_handler.go's degraded-report branch.
// SQL preserved verbatim including the literal 'degraded' status,
// '[]' violations, and the consecutive_errors increment via
// posture_reports.consecutive_errors + 1.
func (r *PostureSQL) UpsertDegradedPostureReport(ctx context.Context, agentID string, reportJSON []byte) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO posture_reports
			(agent_id, report_data, compliance_status, violations, last_checked, updated_at,
			 consecutive_non_compliant, consecutive_errors)
		VALUES ($1, $2, 'degraded', '[]', NOW(), NOW(), 0, 1)
		ON CONFLICT (agent_id) DO UPDATE SET
			report_data               = EXCLUDED.report_data,
			last_checked              = NOW(),
			updated_at                = NOW(),
			consecutive_non_compliant = 0,
			consecutive_errors        = posture_reports.consecutive_errors + 1
	`, agentID, reportJSON)
	return err
}

// InsertPostureHistory migrated from two near-identical sites in
// cmd/gateway/posture_report_handler.go (degraded-entry transition +
// general status-change transition). SQL shape preserved verbatim;
// the source's literal 'degraded' / '[]' values are now passed as
// parameters by the degraded caller (parameter-substitution-only).
func (r *PostureSQL) InsertPostureHistory(ctx context.Context, agentID, complianceStatus string, violationsJSON, reportJSON []byte) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO posture_report_history (time, agent_id, compliance_status, violations, report_data)
		VALUES (NOW(), $1, $2, $3, $4)
	`, agentID, complianceStatus, violationsJSON, reportJSON)
	return err
}

// UpsertPostureReport migrated from
// cmd/gateway/posture_report_handler.go's healthy-report branch.
// SQL preserved verbatim including the
// COALESCE(EXCLUDED.last_compliant_at, posture_reports.last_compliant_at)
// preserve-on-non-compliant trick.
func (r *PostureSQL) UpsertPostureReport(ctx context.Context, agentID string, reportJSON []byte, complianceStatus string, violationsJSON []byte, consecutiveNonCompliant int, lastCompliantAt interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO posture_reports
			(agent_id, report_data, compliance_status, violations, last_checked, updated_at,
			 consecutive_non_compliant, consecutive_errors, last_compliant_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW(), $5, 0, $6)
		ON CONFLICT (agent_id) DO UPDATE SET
			report_data               = EXCLUDED.report_data,
			compliance_status         = EXCLUDED.compliance_status,
			violations                = EXCLUDED.violations,
			last_checked              = NOW(),
			updated_at                = NOW(),
			consecutive_non_compliant = EXCLUDED.consecutive_non_compliant,
			consecutive_errors        = 0,
			last_compliant_at         = COALESCE(EXCLUDED.last_compliant_at, posture_reports.last_compliant_at)
	`, agentID, reportJSON, complianceStatus, violationsJSON, consecutiveNonCompliant, lastCompliantAt)
	return err
}

// SetPostureEnforcement migrated from three sites in
// cmd/gateway/posture_report_handler.go (cooldown lift, normal lift,
// enforce). The two lift sites had a literal
// last_enforcement_action = 'none'; passing "none" as the action
// parameter collapses all three onto this single method
// (parameter-substitution-only).
func (r *PostureSQL) SetPostureEnforcement(ctx context.Context, agentID, action string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE posture_reports SET last_enforcement_at = NOW(), last_enforcement_action = $2 WHERE agent_id = $1`,
		agentID, action)
	return err
}

// ListActivePostureRulesRows migrated from
// cmd/gateway/posture_report_handler.go's getActiveRules cache
// loader. SQL preserved verbatim including the JOIN to
// posture_policy_rules and ORDER BY p.priority DESC.
func (r *PostureSQL) ListActivePostureRulesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT p.id, p.name, p.action, r.check_type, r.operator, r.expected_value
		 FROM posture_policies p
		 JOIN posture_policy_rules r ON r.policy_id = p.id
		 WHERE p.enabled = true
		 ORDER BY p.priority DESC`)
}
