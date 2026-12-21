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
		SELECT compliance_status, consecutive_non_compliant, last_enforcement_at,
		       COALESCE(last_enforcement_action, 'none')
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

// ---- Policy CRUD (Phase 2.26) ----

// ListPoliciesRows migrated from
// cmd/gateway/posture_policy_api.go's handleListPolicies. SQL
// preserved verbatim.
func (r *PostureSQL) ListPoliciesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT id, name, description, action, enabled, priority, created_at, updated_at
		 FROM posture_policies ORDER BY priority DESC, name ASC`)
}

// CountPolicyRules migrated from
// cmd/gateway/posture_policy_api.go's handleListPolicies per-policy
// rule count. SQL preserved verbatim.
func (r *PostureSQL) CountPolicyRules(ctx context.Context, policyID int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM posture_policy_rules WHERE policy_id = $1", policyID).Scan(&n)
	return n, err
}

// InsertPolicyRow migrated from
// cmd/gateway/posture_policy_api.go's handleCreatePolicy. SQL
// preserved verbatim.
func (r *PostureSQL) InsertPolicyRow(ctx context.Context, name, description, action string, enabled bool, priority int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`INSERT INTO posture_policies (name, description, action, enabled, priority)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		name, description, action, enabled, priority)
}

// GetPolicyRow migrated from
// cmd/gateway/posture_policy_api.go's handleGetPolicy. SQL preserved
// verbatim.
func (r *PostureSQL) GetPolicyRow(ctx context.Context, id int) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT name, description, action, enabled, priority, created_at, updated_at
		 FROM posture_policies WHERE id = $1`, id)
}

// ListPolicyRulesRows migrated from two byte-identical sites in
// cmd/gateway/posture_policy_api.go (handleGetPolicy's rules block +
// handleListPolicyRules). SQL preserved verbatim.
func (r *PostureSQL) ListPolicyRulesRows(ctx context.Context, policyID int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT id, check_type, operator, expected_value, created_at
		 FROM posture_policy_rules WHERE policy_id = $1 ORDER BY id`, policyID)
}

// UpdatePolicy migrated from
// cmd/gateway/posture_policy_api.go's handleUpdatePolicy. SQL
// preserved verbatim including the COALESCE(NULLIF($,”), col)
// partial-update guards.
func (r *PostureSQL) UpdatePolicy(ctx context.Context, name, description, action string, enabled *bool, priority *int, id int) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE posture_policies
		 SET name = COALESCE(NULLIF($1, ''), name),
		     description = COALESCE(NULLIF($2, ''), description),
		     action = COALESCE(NULLIF($3, ''), action),
		     enabled = COALESCE($4, enabled),
		     priority = COALESCE($5, priority),
		     updated_at = NOW()
		 WHERE id = $6`,
		name, description, action, enabled, priority, id)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// DeletePolicy migrated from
// cmd/gateway/posture_policy_api.go's handleDeletePolicy. SQL
// preserved verbatim.
func (r *PostureSQL) DeletePolicy(ctx context.Context, id int) (int64, error) {
	res, err := r.db.ExecContext(ctx, "DELETE FROM posture_policies WHERE id = $1", id)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// InsertPolicyRuleRow migrated from
// cmd/gateway/posture_policy_api.go's handleAddPolicyRule. SQL
// preserved verbatim.
func (r *PostureSQL) InsertPolicyRuleRow(ctx context.Context, policyID int, checkType, operator, expectedValue string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`INSERT INTO posture_policy_rules (policy_id, check_type, operator, expected_value)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		policyID, checkType, operator, expectedValue)
}

// DeletePolicyRule migrated from
// cmd/gateway/posture_policy_api.go's handleDeletePolicyRule. SQL
// preserved verbatim.
func (r *PostureSQL) DeletePolicyRule(ctx context.Context, ruleID int) (int64, error) {
	res, err := r.db.ExecContext(ctx, "DELETE FROM posture_policy_rules WHERE id = $1", ruleID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// DeletePolicyRuleOfPolicy deletes a rule only if it belongs to the policy
// in the path (DeletePolicyRule matches the rule id alone).
func (r *PostureSQL) DeletePolicyRuleOfPolicy(ctx context.Context, policyID, ruleID int) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		"DELETE FROM posture_policy_rules WHERE id = $1 AND policy_id = $2", ruleID, policyID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// SetPolicyDescription sets a policy's description, also to the empty
// string (UpdatePolicy keeps the old one for an empty value).
func (r *PostureSQL) SetPolicyDescription(ctx context.Context, policyID int, description string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE posture_policies SET description = $1, updated_at = NOW() WHERE id = $2", description, policyID)
	return err
}

// PostureRuleInput is one rule of ReplacePolicyRules.
type PostureRuleInput struct {
	CheckType     string
	Operator      string
	ExpectedValue string
}

// ReplacePolicyRules sets all rules of a policy in one transaction: either
// the new set is stored or the old one stays. Returns sql.ErrNoRows for an
// unknown policy.
func (r *PostureSQL) ReplacePolicyRules(ctx context.Context, policyID int, rules []PostureRuleInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var id int
	if err := tx.QueryRowContext(ctx,
		"SELECT id FROM posture_policies WHERE id = $1 FOR UPDATE", policyID).Scan(&id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM posture_policy_rules WHERE policy_id = $1", policyID); err != nil {
		return err
	}
	for _, rule := range rules {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO posture_policy_rules (policy_id, check_type, operator, expected_value) VALUES ($1, $2, $3, $4)`,
			policyID, rule.CheckType, rule.Operator, rule.ExpectedValue); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- Reports + compliance summary ----

// ListPostureReportsRows migrated from
// cmd/gateway/posture_policy_api.go's handleListReports. SQL
// preserved verbatim including the LEFT JOIN for hostname and the
// status-then-recency ORDER BY.
func (r *PostureSQL) ListPostureReportsRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT pr.agent_id, pr.report_data, pr.compliance_status, pr.violations, pr.last_checked,
		        COALESCE(ac.agent_hostname, pr.agent_id) as hostname
		 FROM posture_reports pr
		 LEFT JOIN agent_configurations ac ON ac.agent_id = pr.agent_id
		 ORDER BY pr.compliance_status ASC, pr.last_checked DESC`)
}

// GetAgentPostureReportRow migrated from
// cmd/gateway/posture_policy_api.go's handleGetAgentReport. SQL
// preserved verbatim.
func (r *PostureSQL) GetAgentPostureReportRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT report_data, compliance_status, violations, last_checked
		 FROM posture_reports WHERE agent_id = $1`, agentID)
}

// ListPostureHistoryByAgentRows migrated from
// cmd/gateway/posture_policy_api.go's handleGetAgentReport history
// block. SQL preserved verbatim including the LIMIT 50.
func (r *PostureSQL) ListPostureHistoryByAgentRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx,
		`SELECT time, compliance_status, violations FROM posture_report_history
		 WHERE agent_id = $1 ORDER BY time DESC LIMIT 50`, agentID)
}

// CountPostureReportsByStatus migrated from three literal-status
// COUNT sites in cmd/gateway/posture_policy_api.go's
// handleComplianceSummary. Passing status as a parameter collapses
// them (parameter-substitution-only).
func (r *PostureSQL) CountPostureReportsByStatus(ctx context.Context, status string) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM posture_reports WHERE compliance_status = $1", status).Scan(&n)
	return n, err
}

// CountAgentConfigurations migrated from
// cmd/gateway/posture_policy_api.go's handleComplianceSummary total-
// agents denominator. SQL preserved verbatim.
func (r *PostureSQL) CountAgentConfigurations(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM agent_configurations").Scan(&n)
	return n, err
}
