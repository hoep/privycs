package repository

import "context"

// ComplianceMonitorRepository records compliance violations detected by the
// agent compliance monitor.
type ComplianceMonitorRepository interface {
	// RecordViolation inserts a compliance_violations row stamped NOW().
	RecordViolation(ctx context.Context, agentID, violationType, description string) error
}
