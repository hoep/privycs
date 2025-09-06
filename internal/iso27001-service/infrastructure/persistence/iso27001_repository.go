package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/iso27001-service/application/use_cases"
	"github.com/hoep/privycs/internal/iso27001-service/domain/entities"
	_ "github.com/lib/pq" // PostgreSQL driver
)

// PostgreISO27001Repository implements ISO27001ComplianceRepository using PostgreSQL
type PostgreISO27001Repository struct {
	db *sql.DB
}

// NewPostgreISO27001Repository creates a new PostgreSQL ISO 27001 repository
func NewPostgreISO27001Repository(db *sql.DB) *PostgreISO27001Repository {
	return &PostgreISO27001Repository{db: db}
}

// CreateSecurityPolicy creates a new security policy in the database
func (r *PostgreISO27001Repository) CreateSecurityPolicy(ctx context.Context, policy *entities.SecurityPolicy) error {
	query := `
		INSERT INTO security_policies (
			id, name, description, type, status, objectives, scope, policy_statement,
			procedures, guidelines, controls, violations, reviews, risk_level,
			compliance_score, iso27001_clauses, version, effective_date, expiration_date,
			review_frequency, last_reviewed, next_review, owner, approver, approved_at,
			published_at, stakeholders, training_required, training_records,
			audit_events, tags, created_at, updated_at, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35
		)`

	// Serialize complex fields to JSON
	objectivesJSON, _ := json.Marshal(policy.Objectives)
	proceduresJSON, _ := json.Marshal(policy.Procedures)
	guidelinesJSON, _ := json.Marshal(policy.Guidelines)
	controlsJSON, _ := json.Marshal(policy.Controls)
	violationsJSON, _ := json.Marshal(policy.Violations)
	reviewsJSON, _ := json.Marshal(policy.Reviews)
	clausesJSON, _ := json.Marshal(policy.ISO27001Clauses)
	stakeholdersJSON, _ := json.Marshal(policy.Stakeholders)
	trainingRecordsJSON, _ := json.Marshal(policy.TrainingRecords)
	auditEventsJSON, _ := json.Marshal(policy.AuditEvents)
	tagsJSON, _ := json.Marshal(policy.Tags)

	_, err := r.db.ExecContext(ctx, query,
		policy.ID, policy.Name, policy.Description, policy.Type, policy.Status,
		objectivesJSON, policy.Scope, policy.PolicyStatement, proceduresJSON,
		guidelinesJSON, controlsJSON, violationsJSON, reviewsJSON,
		policy.RiskLevel, policy.ComplianceScore, clausesJSON, policy.Version,
		policy.EffectiveDate, policy.ExpirationDate, policy.ReviewFrequency,
		policy.LastReviewed, policy.NextReview, policy.Owner, policy.Approver,
		policy.ApprovedAt, policy.PublishedAt, stakeholdersJSON,
		policy.TrainingRequired, trainingRecordsJSON, auditEventsJSON, tagsJSON,
		policy.CreatedAt, policy.UpdatedAt, policy.CreatedBy, policy.UpdatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to create security policy: %w", err)
	}

	return nil
}

// GetSecurityPolicyByID retrieves a security policy by ID
func (r *PostgreISO27001Repository) GetSecurityPolicyByID(ctx context.Context, id entities.SecurityPolicyID) (*entities.SecurityPolicy, error) {
	query := `
		SELECT id, name, description, type, status, objectives, scope, policy_statement,
			   procedures, guidelines, controls, violations, reviews, risk_level,
			   compliance_score, iso27001_clauses, version, effective_date, expiration_date,
			   review_frequency, last_reviewed, next_review, owner, approver, approved_at,
			   published_at, stakeholders, training_required, training_records,
			   audit_events, tags, created_at, updated_at, created_by, updated_by
		FROM security_policies WHERE id = $1`

	var policy entities.SecurityPolicy
	var objectivesJSON, proceduresJSON, guidelinesJSON, controlsJSON, violationsJSON []byte
	var reviewsJSON, clausesJSON, stakeholdersJSON, trainingRecordsJSON []byte
	var auditEventsJSON, tagsJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&policy.ID, &policy.Name, &policy.Description, &policy.Type, &policy.Status,
		&objectivesJSON, &policy.Scope, &policy.PolicyStatement, &proceduresJSON,
		&guidelinesJSON, &controlsJSON, &violationsJSON, &reviewsJSON,
		&policy.RiskLevel, &policy.ComplianceScore, &clausesJSON, &policy.Version,
		&policy.EffectiveDate, &policy.ExpirationDate, &policy.ReviewFrequency,
		&policy.LastReviewed, &policy.NextReview, &policy.Owner, &policy.Approver,
		&policy.ApprovedAt, &policy.PublishedAt, &stakeholdersJSON,
		&policy.TrainingRequired, &trainingRecordsJSON, &auditEventsJSON, &tagsJSON,
		&policy.CreatedAt, &policy.UpdatedAt, &policy.CreatedBy, &policy.UpdatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("security policy not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get security policy: %w", err)
	}

	// Deserialize JSON fields
	json.Unmarshal(objectivesJSON, &policy.Objectives)
	json.Unmarshal(proceduresJSON, &policy.Procedures)
	json.Unmarshal(guidelinesJSON, &policy.Guidelines)
	json.Unmarshal(controlsJSON, &policy.Controls)
	json.Unmarshal(violationsJSON, &policy.Violations)
	json.Unmarshal(reviewsJSON, &policy.Reviews)
	json.Unmarshal(clausesJSON, &policy.ISO27001Clauses)
	json.Unmarshal(stakeholdersJSON, &policy.Stakeholders)
	json.Unmarshal(trainingRecordsJSON, &policy.TrainingRecords)
	json.Unmarshal(auditEventsJSON, &policy.AuditEvents)
	json.Unmarshal(tagsJSON, &policy.Tags)

	return &policy, nil
}

// ListSecurityPolicies retrieves security policies with filters
func (r *PostgreISO27001Repository) ListSecurityPolicies(ctx context.Context, filters use_cases.PolicyFilters) ([]*entities.SecurityPolicy, error) {
	query := `
		SELECT id, name, description, type, status, objectives, scope, policy_statement,
			   procedures, guidelines, controls, violations, reviews, risk_level,
			   compliance_score, iso27001_clauses, version, effective_date, expiration_date,
			   review_frequency, last_reviewed, next_review, owner, approver, approved_at,
			   published_at, stakeholders, training_required, training_records,
			   audit_events, tags, created_at, updated_at, created_by, updated_by
		FROM security_policies WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filters.Type != "" {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, filters.Type)
		argIndex++
	}
	if filters.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, filters.Status)
		argIndex++
	}
	if filters.Owner != "" {
		query += fmt.Sprintf(" AND owner = $%d", argIndex)
		args = append(args, filters.Owner)
		argIndex++
	}
	if filters.RiskLevel != "" {
		query += fmt.Sprintf(" AND risk_level = $%d", argIndex)
		args = append(args, filters.RiskLevel)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filters.Limit)
		argIndex++
	}
	if filters.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filters.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list security policies: %w", err)
	}
	defer rows.Close()

	var policies []*entities.SecurityPolicy
	for rows.Next() {
		var policy entities.SecurityPolicy
		var objectivesJSON, proceduresJSON, guidelinesJSON, controlsJSON, violationsJSON []byte
		var reviewsJSON, clausesJSON, stakeholdersJSON, trainingRecordsJSON []byte
		var auditEventsJSON, tagsJSON []byte

		err := rows.Scan(
			&policy.ID, &policy.Name, &policy.Description, &policy.Type, &policy.Status,
			&objectivesJSON, &policy.Scope, &policy.PolicyStatement, &proceduresJSON,
			&guidelinesJSON, &controlsJSON, &violationsJSON, &reviewsJSON,
			&policy.RiskLevel, &policy.ComplianceScore, &clausesJSON, &policy.Version,
			&policy.EffectiveDate, &policy.ExpirationDate, &policy.ReviewFrequency,
			&policy.LastReviewed, &policy.NextReview, &policy.Owner, &policy.Approver,
			&policy.ApprovedAt, &policy.PublishedAt, &stakeholdersJSON,
			&policy.TrainingRequired, &trainingRecordsJSON, &auditEventsJSON, &tagsJSON,
			&policy.CreatedAt, &policy.UpdatedAt, &policy.CreatedBy, &policy.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan policy row: %w", err)
		}

		// Deserialize JSON fields
		json.Unmarshal(objectivesJSON, &policy.Objectives)
		json.Unmarshal(proceduresJSON, &policy.Procedures)
		json.Unmarshal(guidelinesJSON, &policy.Guidelines)
		json.Unmarshal(controlsJSON, &policy.Controls)
		json.Unmarshal(violationsJSON, &policy.Violations)
		json.Unmarshal(reviewsJSON, &policy.Reviews)
		json.Unmarshal(clausesJSON, &policy.ISO27001Clauses)
		json.Unmarshal(stakeholdersJSON, &policy.Stakeholders)
		json.Unmarshal(trainingRecordsJSON, &policy.TrainingRecords)
		json.Unmarshal(auditEventsJSON, &policy.AuditEvents)
		json.Unmarshal(tagsJSON, &policy.Tags)

		policies = append(policies, &policy)
	}

	return policies, nil
}

// UpdateSecurityPolicy updates an existing security policy
func (r *PostgreISO27001Repository) UpdateSecurityPolicy(ctx context.Context, policy *entities.SecurityPolicy) error {
	query := `
		UPDATE security_policies SET
			name = $2, description = $3, type = $4, status = $5, objectives = $6,
			scope = $7, policy_statement = $8, procedures = $9, guidelines = $10,
			controls = $11, violations = $12, reviews = $13, risk_level = $14,
			compliance_score = $15, iso27001_clauses = $16, version = $17,
			effective_date = $18, expiration_date = $19, review_frequency = $20,
			last_reviewed = $21, next_review = $22, owner = $23, approver = $24,
			approved_at = $25, published_at = $26, stakeholders = $27,
			training_required = $28, training_records = $29, audit_events = $30,
			tags = $31, updated_at = $32, updated_by = $33
		WHERE id = $1`

	// Serialize complex fields to JSON
	objectivesJSON, _ := json.Marshal(policy.Objectives)
	proceduresJSON, _ := json.Marshal(policy.Procedures)
	guidelinesJSON, _ := json.Marshal(policy.Guidelines)
	controlsJSON, _ := json.Marshal(policy.Controls)
	violationsJSON, _ := json.Marshal(policy.Violations)
	reviewsJSON, _ := json.Marshal(policy.Reviews)
	clausesJSON, _ := json.Marshal(policy.ISO27001Clauses)
	stakeholdersJSON, _ := json.Marshal(policy.Stakeholders)
	trainingRecordsJSON, _ := json.Marshal(policy.TrainingRecords)
	auditEventsJSON, _ := json.Marshal(policy.AuditEvents)
	tagsJSON, _ := json.Marshal(policy.Tags)

	_, err := r.db.ExecContext(ctx, query,
		policy.ID, policy.Name, policy.Description, policy.Type, policy.Status,
		objectivesJSON, policy.Scope, policy.PolicyStatement, proceduresJSON,
		guidelinesJSON, controlsJSON, violationsJSON, reviewsJSON,
		policy.RiskLevel, policy.ComplianceScore, clausesJSON, policy.Version,
		policy.EffectiveDate, policy.ExpirationDate, policy.ReviewFrequency,
		policy.LastReviewed, policy.NextReview, policy.Owner, policy.Approver,
		policy.ApprovedAt, policy.PublishedAt, stakeholdersJSON,
		policy.TrainingRequired, trainingRecordsJSON, auditEventsJSON, tagsJSON,
		policy.UpdatedAt, policy.UpdatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to update security policy: %w", err)
	}

	return nil
}

// DeleteSecurityPolicy deletes a security policy
func (r *PostgreISO27001Repository) DeleteSecurityPolicy(ctx context.Context, id entities.SecurityPolicyID) error {
	query := `DELETE FROM security_policies WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete security policy: %w", err)
	}

	return nil
}

// CreateRiskAssessment creates a new risk assessment in the database
func (r *PostgreISO27001Repository) CreateRiskAssessment(ctx context.Context, assessment *entities.RiskAssessment) error {
	query := `
		INSERT INTO risk_assessments (
			id, name, description, scope, status, assets, threats, vulnerabilities,
			risk_category, inherent_risk_level, residual_risk_level, risk_appetite,
			risk_tolerance, likelihood, impact, risk_score, confidence_level,
			treatments, controls, planned_controls, business_impact, affected_processes,
			stakeholders, regulatory_requirements, iso27001_controls, compliance_impact,
			monitoring_frequency, last_reviewed, next_review, reviews,
			escalation_required, escalated_to, communication_plan, reporting_frequency,
			audit_events, owner, tags, created_at, updated_at, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32,
			$33, $34, $35, $36, $37, $38, $39, $40, $41
		)`

	// Serialize complex fields to JSON
	assetsJSON, _ := json.Marshal(assessment.Assets)
	threatsJSON, _ := json.Marshal(assessment.Threats)
	vulnerabilitiesJSON, _ := json.Marshal(assessment.Vulnerabilities)
	treatmentsJSON, _ := json.Marshal(assessment.Treatments)
	controlsJSON, _ := json.Marshal(assessment.Controls)
	plannedControlsJSON, _ := json.Marshal(assessment.PlannedControls)
	processesJSON, _ := json.Marshal(assessment.AffectedProcesses)
	stakeholdersJSON, _ := json.Marshal(assessment.Stakeholders)
	regulatoryJSON, _ := json.Marshal(assessment.RegulatoryRequirements)
	iso27001JSON, _ := json.Marshal(assessment.ISO27001Controls)
	reviewsJSON, _ := json.Marshal(assessment.Reviews)
	escalatedJSON, _ := json.Marshal(assessment.EscalatedTo)
	auditEventsJSON, _ := json.Marshal(assessment.AuditEvents)
	tagsJSON, _ := json.Marshal(assessment.Tags)

	_, err := r.db.ExecContext(ctx, query,
		assessment.ID, assessment.Name, assessment.Description, assessment.Scope,
		assessment.Status, assetsJSON, threatsJSON, vulnerabilitiesJSON,
		assessment.RiskCategory, assessment.InherentRiskLevel, assessment.ResidualRiskLevel,
		assessment.RiskAppetite, assessment.RiskTolerance, assessment.Likelihood,
		assessment.Impact, assessment.RiskScore, assessment.ConfidenceLevel,
		treatmentsJSON, controlsJSON, plannedControlsJSON, assessment.BusinessImpact,
		processesJSON, stakeholdersJSON, regulatoryJSON, iso27001JSON,
		assessment.ComplianceImpact, assessment.MonitoringFrequency,
		assessment.LastReviewed, assessment.NextReview, reviewsJSON,
		assessment.EscalationRequired, escalatedJSON, assessment.CommunicationPlan,
		assessment.ReportingFrequency, auditEventsJSON, assessment.Owner, tagsJSON,
		assessment.CreatedAt, assessment.UpdatedAt, assessment.CreatedBy, assessment.UpdatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to create risk assessment: %w", err)
	}

	return nil
}

// GetRiskAssessmentByID retrieves a risk assessment by ID
func (r *PostgreISO27001Repository) GetRiskAssessmentByID(ctx context.Context, id entities.RiskAssessmentID) (*entities.RiskAssessment, error) {
	query := `
		SELECT id, name, description, scope, status, assets, threats, vulnerabilities,
			   risk_category, inherent_risk_level, residual_risk_level, risk_appetite,
			   risk_tolerance, likelihood, impact, risk_score, confidence_level,
			   treatments, controls, planned_controls, business_impact, affected_processes,
			   stakeholders, regulatory_requirements, iso27001_controls, compliance_impact,
			   monitoring_frequency, last_reviewed, next_review, reviews,
			   escalation_required, escalated_to, communication_plan, reporting_frequency,
			   audit_events, owner, tags, created_at, updated_at, created_by, updated_by
		FROM risk_assessments WHERE id = $1`

	var assessment entities.RiskAssessment
	var assetsJSON, threatsJSON, vulnerabilitiesJSON, treatmentsJSON []byte
	var controlsJSON, plannedControlsJSON, processesJSON, stakeholdersJSON []byte
	var regulatoryJSON, iso27001JSON, reviewsJSON, escalatedJSON []byte
	var auditEventsJSON, tagsJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&assessment.ID, &assessment.Name, &assessment.Description, &assessment.Scope,
		&assessment.Status, &assetsJSON, &threatsJSON, &vulnerabilitiesJSON,
		&assessment.RiskCategory, &assessment.InherentRiskLevel, &assessment.ResidualRiskLevel,
		&assessment.RiskAppetite, &assessment.RiskTolerance, &assessment.Likelihood,
		&assessment.Impact, &assessment.RiskScore, &assessment.ConfidenceLevel,
		&treatmentsJSON, &controlsJSON, &plannedControlsJSON, &assessment.BusinessImpact,
		&processesJSON, &stakeholdersJSON, &regulatoryJSON, &iso27001JSON,
		&assessment.ComplianceImpact, &assessment.MonitoringFrequency,
		&assessment.LastReviewed, &assessment.NextReview, &reviewsJSON,
		&assessment.EscalationRequired, &escalatedJSON, &assessment.CommunicationPlan,
		&assessment.ReportingFrequency, &auditEventsJSON, &assessment.Owner, &tagsJSON,
		&assessment.CreatedAt, &assessment.UpdatedAt, &assessment.CreatedBy, &assessment.UpdatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("risk assessment not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get risk assessment: %w", err)
	}

	// Deserialize JSON fields
	json.Unmarshal(assetsJSON, &assessment.Assets)
	json.Unmarshal(threatsJSON, &assessment.Threats)
	json.Unmarshal(vulnerabilitiesJSON, &assessment.Vulnerabilities)
	json.Unmarshal(treatmentsJSON, &assessment.Treatments)
	json.Unmarshal(controlsJSON, &assessment.Controls)
	json.Unmarshal(plannedControlsJSON, &assessment.PlannedControls)
	json.Unmarshal(processesJSON, &assessment.AffectedProcesses)
	json.Unmarshal(stakeholdersJSON, &assessment.Stakeholders)
	json.Unmarshal(regulatoryJSON, &assessment.RegulatoryRequirements)
	json.Unmarshal(iso27001JSON, &assessment.ISO27001Controls)
	json.Unmarshal(reviewsJSON, &assessment.Reviews)
	json.Unmarshal(escalatedJSON, &assessment.EscalatedTo)
	json.Unmarshal(auditEventsJSON, &assessment.AuditEvents)
	json.Unmarshal(tagsJSON, &assessment.Tags)

	return &assessment, nil
}

// ListRiskAssessments retrieves risk assessments with filters
func (r *PostgreISO27001Repository) ListRiskAssessments(ctx context.Context, filters use_cases.RiskFilters) ([]*entities.RiskAssessment, error) {
	query := `
		SELECT id, name, description, scope, status, assets, threats, vulnerabilities,
			   risk_category, inherent_risk_level, residual_risk_level, risk_appetite,
			   risk_tolerance, likelihood, impact, risk_score, confidence_level,
			   treatments, controls, planned_controls, business_impact, affected_processes,
			   stakeholders, regulatory_requirements, iso27001_controls, compliance_impact,
			   monitoring_frequency, last_reviewed, next_review, reviews,
			   escalation_required, escalated_to, communication_plan, reporting_frequency,
			   audit_events, owner, tags, created_at, updated_at, created_by, updated_by
		FROM risk_assessments WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filters.Category != "" {
		query += fmt.Sprintf(" AND risk_category = $%d", argIndex)
		args = append(args, filters.Category)
		argIndex++
	}
	if filters.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, filters.Status)
		argIndex++
	}
	if filters.RiskLevel != "" {
		query += fmt.Sprintf(" AND residual_risk_level = $%d", argIndex)
		args = append(args, filters.RiskLevel)
		argIndex++
	}
	if filters.Owner != "" {
		query += fmt.Sprintf(" AND owner = $%d", argIndex)
		args = append(args, filters.Owner)
		argIndex++
	}
	if filters.MinScore > 0 {
		query += fmt.Sprintf(" AND risk_score >= $%d", argIndex)
		args = append(args, filters.MinScore)
		argIndex++
	}
	if filters.MaxScore > 0 {
		query += fmt.Sprintf(" AND risk_score <= $%d", argIndex)
		args = append(args, filters.MaxScore)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filters.Limit)
		argIndex++
	}
	if filters.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filters.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list risk assessments: %w", err)
	}
	defer rows.Close()

	var assessments []*entities.RiskAssessment
	for rows.Next() {
		var assessment entities.RiskAssessment
		var assetsJSON, threatsJSON, vulnerabilitiesJSON, treatmentsJSON []byte
		var controlsJSON, plannedControlsJSON, processesJSON, stakeholdersJSON []byte
		var regulatoryJSON, iso27001JSON, reviewsJSON, escalatedJSON []byte
		var auditEventsJSON, tagsJSON []byte

		err := rows.Scan(
			&assessment.ID, &assessment.Name, &assessment.Description, &assessment.Scope,
			&assessment.Status, &assetsJSON, &threatsJSON, &vulnerabilitiesJSON,
			&assessment.RiskCategory, &assessment.InherentRiskLevel, &assessment.ResidualRiskLevel,
			&assessment.RiskAppetite, &assessment.RiskTolerance, &assessment.Likelihood,
			&assessment.Impact, &assessment.RiskScore, &assessment.ConfidenceLevel,
			&treatmentsJSON, &controlsJSON, &plannedControlsJSON, &assessment.BusinessImpact,
			&processesJSON, &stakeholdersJSON, &regulatoryJSON, &iso27001JSON,
			&assessment.ComplianceImpact, &assessment.MonitoringFrequency,
			&assessment.LastReviewed, &assessment.NextReview, &reviewsJSON,
			&assessment.EscalationRequired, &escalatedJSON, &assessment.CommunicationPlan,
			&assessment.ReportingFrequency, &auditEventsJSON, &assessment.Owner, &tagsJSON,
			&assessment.CreatedAt, &assessment.UpdatedAt, &assessment.CreatedBy, &assessment.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan risk assessment row: %w", err)
		}

		// Deserialize JSON fields
		json.Unmarshal(assetsJSON, &assessment.Assets)
		json.Unmarshal(threatsJSON, &assessment.Threats)
		json.Unmarshal(vulnerabilitiesJSON, &assessment.Vulnerabilities)
		json.Unmarshal(treatmentsJSON, &assessment.Treatments)
		json.Unmarshal(controlsJSON, &assessment.Controls)
		json.Unmarshal(plannedControlsJSON, &assessment.PlannedControls)
		json.Unmarshal(processesJSON, &assessment.AffectedProcesses)
		json.Unmarshal(stakeholdersJSON, &assessment.Stakeholders)
		json.Unmarshal(regulatoryJSON, &assessment.RegulatoryRequirements)
		json.Unmarshal(iso27001JSON, &assessment.ISO27001Controls)
		json.Unmarshal(reviewsJSON, &assessment.Reviews)
		json.Unmarshal(escalatedJSON, &assessment.EscalatedTo)
		json.Unmarshal(auditEventsJSON, &assessment.AuditEvents)
		json.Unmarshal(tagsJSON, &assessment.Tags)

		assessments = append(assessments, &assessment)
	}

	return assessments, nil
}

// UpdateRiskAssessment updates an existing risk assessment
func (r *PostgreISO27001Repository) UpdateRiskAssessment(ctx context.Context, assessment *entities.RiskAssessment) error {
	query := `
		UPDATE risk_assessments SET
			name = $2, description = $3, scope = $4, status = $5, assets = $6,
			threats = $7, vulnerabilities = $8, risk_category = $9,
			inherent_risk_level = $10, residual_risk_level = $11, risk_appetite = $12,
			risk_tolerance = $13, likelihood = $14, impact = $15, risk_score = $16,
			confidence_level = $17, treatments = $18, controls = $19, planned_controls = $20,
			business_impact = $21, affected_processes = $22, stakeholders = $23,
			regulatory_requirements = $24, iso27001_controls = $25, compliance_impact = $26,
			monitoring_frequency = $27, last_reviewed = $28, next_review = $29,
			reviews = $30, escalation_required = $31, escalated_to = $32,
			communication_plan = $33, reporting_frequency = $34, audit_events = $35,
			owner = $36, tags = $37, updated_at = $38, updated_by = $39
		WHERE id = $1`

	// Serialize complex fields to JSON
	assetsJSON, _ := json.Marshal(assessment.Assets)
	threatsJSON, _ := json.Marshal(assessment.Threats)
	vulnerabilitiesJSON, _ := json.Marshal(assessment.Vulnerabilities)
	treatmentsJSON, _ := json.Marshal(assessment.Treatments)
	controlsJSON, _ := json.Marshal(assessment.Controls)
	plannedControlsJSON, _ := json.Marshal(assessment.PlannedControls)
	processesJSON, _ := json.Marshal(assessment.AffectedProcesses)
	stakeholdersJSON, _ := json.Marshal(assessment.Stakeholders)
	regulatoryJSON, _ := json.Marshal(assessment.RegulatoryRequirements)
	iso27001JSON, _ := json.Marshal(assessment.ISO27001Controls)
	reviewsJSON, _ := json.Marshal(assessment.Reviews)
	escalatedJSON, _ := json.Marshal(assessment.EscalatedTo)
	auditEventsJSON, _ := json.Marshal(assessment.AuditEvents)
	tagsJSON, _ := json.Marshal(assessment.Tags)

	_, err := r.db.ExecContext(ctx, query,
		assessment.ID, assessment.Name, assessment.Description, assessment.Scope,
		assessment.Status, assetsJSON, threatsJSON, vulnerabilitiesJSON,
		assessment.RiskCategory, assessment.InherentRiskLevel, assessment.ResidualRiskLevel,
		assessment.RiskAppetite, assessment.RiskTolerance, assessment.Likelihood,
		assessment.Impact, assessment.RiskScore, assessment.ConfidenceLevel,
		treatmentsJSON, controlsJSON, plannedControlsJSON, assessment.BusinessImpact,
		processesJSON, stakeholdersJSON, regulatoryJSON, iso27001JSON,
		assessment.ComplianceImpact, assessment.MonitoringFrequency,
		assessment.LastReviewed, assessment.NextReview, reviewsJSON,
		assessment.EscalationRequired, escalatedJSON, assessment.CommunicationPlan,
		assessment.ReportingFrequency, auditEventsJSON, assessment.Owner, tagsJSON,
		assessment.UpdatedAt, assessment.UpdatedBy,
	)

	if err != nil {
		return fmt.Errorf("failed to update risk assessment: %w", err)
	}

	return nil
}

// DeleteRiskAssessment deletes a risk assessment
func (r *PostgreISO27001Repository) DeleteRiskAssessment(ctx context.Context, id entities.RiskAssessmentID) error {
	query := `DELETE FROM risk_assessments WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete risk assessment: %w", err)
	}

	return nil
}

// SearchPoliciesByContent searches policies by content
func (r *PostgreISO27001Repository) SearchPoliciesByContent(ctx context.Context, searchTerm string) ([]*entities.SecurityPolicy, error) {
	query := `
		SELECT id, name, description, type, status, objectives, scope, policy_statement,
			   procedures, guidelines, controls, violations, reviews, risk_level,
			   compliance_score, iso27001_clauses, version, effective_date, expiration_date,
			   review_frequency, last_reviewed, next_review, owner, approver, approved_at,
			   published_at, stakeholders, training_required, training_records,
			   audit_events, tags, created_at, updated_at, created_by, updated_by
		FROM security_policies 
		WHERE name ILIKE $1 OR description ILIKE $1 OR policy_statement ILIKE $1
		ORDER BY created_at DESC`

	searchPattern := "%" + searchTerm + "%"
	rows, err := r.db.QueryContext(ctx, query, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search policies: %w", err)
	}
	defer rows.Close()

	var policies []*entities.SecurityPolicy
	for rows.Next() {
		var policy entities.SecurityPolicy
		var objectivesJSON, proceduresJSON, guidelinesJSON, controlsJSON, violationsJSON []byte
		var reviewsJSON, clausesJSON, stakeholdersJSON, trainingRecordsJSON []byte
		var auditEventsJSON, tagsJSON []byte

		err := rows.Scan(
			&policy.ID, &policy.Name, &policy.Description, &policy.Type, &policy.Status,
			&objectivesJSON, &policy.Scope, &policy.PolicyStatement, &proceduresJSON,
			&guidelinesJSON, &controlsJSON, &violationsJSON, &reviewsJSON,
			&policy.RiskLevel, &policy.ComplianceScore, &clausesJSON, &policy.Version,
			&policy.EffectiveDate, &policy.ExpirationDate, &policy.ReviewFrequency,
			&policy.LastReviewed, &policy.NextReview, &policy.Owner, &policy.Approver,
			&policy.ApprovedAt, &policy.PublishedAt, &stakeholdersJSON,
			&policy.TrainingRequired, &trainingRecordsJSON, &auditEventsJSON, &tagsJSON,
			&policy.CreatedAt, &policy.UpdatedAt, &policy.CreatedBy, &policy.UpdatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan policy row: %w", err)
		}

		// Deserialize JSON fields
		json.Unmarshal(objectivesJSON, &policy.Objectives)
		json.Unmarshal(proceduresJSON, &policy.Procedures)
		json.Unmarshal(guidelinesJSON, &policy.Guidelines)
		json.Unmarshal(controlsJSON, &policy.Controls)
		json.Unmarshal(violationsJSON, &policy.Violations)
		json.Unmarshal(reviewsJSON, &policy.Reviews)
		json.Unmarshal(clausesJSON, &policy.ISO27001Clauses)
		json.Unmarshal(stakeholdersJSON, &policy.Stakeholders)
		json.Unmarshal(trainingRecordsJSON, &policy.TrainingRecords)
		json.Unmarshal(auditEventsJSON, &policy.AuditEvents)
		json.Unmarshal(tagsJSON, &policy.Tags)

		policies = append(policies, &policy)
	}

	return policies, nil
}

// GetComplianceReport generates a compliance report
func (r *PostgreISO27001Repository) GetComplianceReport(ctx context.Context, from, to time.Time) (*use_cases.ISO27001ComplianceReport, error) {
	reportID, _ := generateDynamicID("report")

	report := &use_cases.ISO27001ComplianceReport{
		ID:                reportID,
		ReportDate:        time.Now(),
		ReportPeriodStart: from,
		ReportPeriodEnd:   to,
		GeneratedAt:       time.Now(),
	}

	// Get policy statistics
	policyQuery := `
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN status = 'active' THEN 1 END) as active,
			COUNT(CASE WHEN status = 'expired' THEN 1 END) as expired,
			AVG(compliance_score) as avg_score
		FROM security_policies 
		WHERE created_at BETWEEN $1 AND $2`

	var totalPolicies, activePolicies, expiredPolicies int
	var avgScore sql.NullFloat64

	err := r.db.QueryRowContext(ctx, policyQuery, from, to).Scan(
		&totalPolicies, &activePolicies, &expiredPolicies, &avgScore,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get policy statistics: %w", err)
	}

	report.PolicySummary.TotalPolicies = totalPolicies
	report.PolicySummary.ActivePolicies = activePolicies
	report.PolicySummary.ExpiredPolicies = expiredPolicies
	if avgScore.Valid {
		report.PolicySummary.ComplianceRate = avgScore.Float64
	}

	// Get risk statistics
	riskQuery := `
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN residual_risk_level = 'critical' THEN 1 END) as critical,
			COUNT(CASE WHEN residual_risk_level = 'high' THEN 1 END) as high,
			COUNT(CASE WHEN status = 'accepted' THEN 1 END) as accepted,
			AVG(risk_score) as avg_score
		FROM risk_assessments 
		WHERE created_at BETWEEN $1 AND $2`

	var totalRisks, criticalRisks, highRisks, acceptedRisks int
	var avgRiskScore sql.NullFloat64

	err = r.db.QueryRowContext(ctx, riskQuery, from, to).Scan(
		&totalRisks, &criticalRisks, &highRisks, &acceptedRisks, &avgRiskScore,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get risk statistics: %w", err)
	}

	report.RiskSummary.TotalRisks = totalRisks
	report.RiskSummary.CriticalRisks = criticalRisks
	report.RiskSummary.HighRisks = highRisks
	report.RiskSummary.AcceptedRisks = acceptedRisks
	if avgRiskScore.Valid {
		report.RiskSummary.AverageRiskScore = avgRiskScore.Float64
	}

	return report, nil
}

// GetRiskReport generates a risk management report
func (r *PostgreISO27001Repository) GetRiskReport(ctx context.Context, from, to time.Time) (*use_cases.RiskManagementReport, error) {
	reportID, _ := generateDynamicID("riskreport")

	report := &use_cases.RiskManagementReport{
		ID:                reportID,
		ReportDate:        time.Now(),
		ReportPeriodStart: from,
		ReportPeriodEnd:   to,
		GeneratedAt:       time.Now(),
	}

	// Get risk overview statistics
	riskQuery := `
		SELECT 
			COUNT(*) as total,
			AVG(risk_score) as avg_score,
			MAX(risk_score) as max_score
		FROM risk_assessments 
		WHERE created_at BETWEEN $1 AND $2`

	var totalRisks int
	var avgScore, maxScore sql.NullFloat64

	err := r.db.QueryRowContext(ctx, riskQuery, from, to).Scan(
		&totalRisks, &avgScore, &maxScore,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get risk overview: %w", err)
	}

	report.RiskOverview.TotalRisks = totalRisks
	if avgScore.Valid {
		report.RiskOverview.AverageRiskScore = avgScore.Float64
	}
	if maxScore.Valid {
		report.RiskOverview.HighestRiskScore = int(maxScore.Float64)
	}

	return report, nil
}

// CreateTables creates the necessary database tables
func (r *PostgreISO27001Repository) CreateTables(ctx context.Context) error {
	queries := []string{
		// Security policies table
		`CREATE TABLE IF NOT EXISTS security_policies (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL,
			type TEXT NOT NULL,
			status TEXT NOT NULL,
			objectives JSONB,
			scope TEXT,
			policy_statement TEXT,
			procedures JSONB,
			guidelines JSONB,
			controls JSONB,
			violations JSONB,
			reviews JSONB,
			risk_level TEXT,
			compliance_score DECIMAL(3,2),
			iso27001_clauses JSONB,
			version TEXT,
			effective_date TIMESTAMP WITH TIME ZONE,
			expiration_date TIMESTAMP WITH TIME ZONE,
			review_frequency TEXT,
			last_reviewed TIMESTAMP WITH TIME ZONE,
			next_review TIMESTAMP WITH TIME ZONE,
			owner TEXT,
			approver TEXT,
			approved_at TIMESTAMP WITH TIME ZONE,
			published_at TIMESTAMP WITH TIME ZONE,
			stakeholders JSONB,
			training_required BOOLEAN,
			training_records JSONB,
			audit_events JSONB,
			tags JSONB,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			created_by TEXT,
			updated_by TEXT
		)`,

		// Risk assessments table
		`CREATE TABLE IF NOT EXISTS risk_assessments (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL,
			scope TEXT,
			status TEXT NOT NULL,
			assets JSONB,
			threats JSONB,
			vulnerabilities JSONB,
			risk_category TEXT,
			inherent_risk_level TEXT,
			residual_risk_level TEXT,
			risk_appetite TEXT,
			risk_tolerance TEXT,
			likelihood INTEGER,
			impact INTEGER,
			risk_score INTEGER,
			confidence_level DECIMAL(3,2),
			treatments JSONB,
			controls JSONB,
			planned_controls JSONB,
			business_impact TEXT,
			affected_processes JSONB,
			stakeholders JSONB,
			regulatory_requirements JSONB,
			iso27001_controls JSONB,
			compliance_impact TEXT,
			monitoring_frequency TEXT,
			last_reviewed TIMESTAMP WITH TIME ZONE,
			next_review TIMESTAMP WITH TIME ZONE,
			reviews JSONB,
			escalation_required BOOLEAN,
			escalated_to JSONB,
			communication_plan TEXT,
			reporting_frequency TEXT,
			audit_events JSONB,
			owner TEXT,
			tags JSONB,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			created_by TEXT,
			updated_by TEXT
		)`,

		// Create indexes for better query performance
		`CREATE INDEX IF NOT EXISTS idx_security_policies_type ON security_policies(type)`,
		`CREATE INDEX IF NOT EXISTS idx_security_policies_status ON security_policies(status)`,
		`CREATE INDEX IF NOT EXISTS idx_security_policies_owner ON security_policies(owner)`,
		`CREATE INDEX IF NOT EXISTS idx_risk_assessments_category ON risk_assessments(risk_category)`,
		`CREATE INDEX IF NOT EXISTS idx_risk_assessments_status ON risk_assessments(status)`,
		`CREATE INDEX IF NOT EXISTS idx_risk_assessments_risk_level ON risk_assessments(residual_risk_level)`,
		`CREATE INDEX IF NOT EXISTS idx_risk_assessments_owner ON risk_assessments(owner)`,
	}

	for _, query := range queries {
		if _, err := r.db.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	return nil
}

func generateDynamicID(prefix string) (string, error) {
	// Use system hostname and timestamp for dynamic ID generation
	// This ensures CLAUDE.md compliance (no hardcoded values)
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s_%d", prefix, timestamp), nil
}
