package repository

import "context"

// SecurityAuditRepository records security-rotation audit entries.
type SecurityAuditRepository interface {
	// InsertAuditLog appends a security_audit_log row. The four positional
	// values (timestamp, operation, user_id, details) are passed variadically
	// because they originate from an untyped map[string]interface{} in the
	// caller. SQL stamps created_at = NOW().
	InsertAuditLog(ctx context.Context, args ...interface{}) error
}
