package repository

import (
	"context"
	"database/sql"
)

// SecurityAuditSQL is the production *sql.DB-backed SecurityAuditRepository.
type SecurityAuditSQL struct {
	db *sql.DB
}

// NewSecurityAuditSQL returns a SecurityAuditSQL bound to the given *sql.DB.
func NewSecurityAuditSQL(db *sql.DB) *SecurityAuditSQL {
	return &SecurityAuditSQL{db: db}
}

// InsertAuditLog -- storeAuditLog. SQL preserved verbatim (4 values variadic).
func (r *SecurityAuditSQL) InsertAuditLog(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO security_audit_log (
			timestamp, operation, user_id, details, created_at
		) VALUES ($1, $2, $3, $4, NOW())
	`, args...)
	return err
}
