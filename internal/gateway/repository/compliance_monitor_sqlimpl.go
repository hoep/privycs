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

// RecordViolation -- recordComplianceViolation. SQL preserved verbatim.
func (r *ComplianceMonitorSQL) RecordViolation(ctx context.Context, agentID, violationType, description string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO compliance_violations (agent_id, violation_type, description, timestamp)
		VALUES ($1, $2, $3, NOW())
	`, agentID, violationType, description)
	return err
}
