package repository

import (
	"context"
	"database/sql"
)

// ComplianceMonitorSQL is the production *sql.DB-backed
// ComplianceMonitorRepository.
type ComplianceMonitorSQL struct {
	db *sql.DB
}

// NewComplianceMonitorSQL returns a ComplianceMonitorSQL bound to the given
// *sql.DB.
func NewComplianceMonitorSQL(db *sql.DB) *ComplianceMonitorSQL {
	return &ComplianceMonitorSQL{db: db}
}

// RecordViolation -- recordComplianceViolation.
//
// The migrated INSERT targeted description and timestamp; compliance_violations
// has neither (its columns are id, agent_id, violation_type, violation_details,
// detected_at, resolved_at, severity), so every insert failed with
// ERROR: column "description" of relation "compliance_violations" does not
// exist and no violation was ever persisted. description -> violation_details,
// timestamp -> detected_at.
func (r *ComplianceMonitorSQL) RecordViolation(ctx context.Context, agentID, violationType, description string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO compliance_violations (agent_id, violation_type, violation_details, detected_at)
		VALUES ($1, $2, $3, NOW())
	`, agentID, violationType, description)
	return err
}
