package repository

import "database/sql"

// ToNullString returns a sql.NullString that is invalid (NULL) for the empty
// string and valid otherwise. Relocated verbatim from
// cmd/gateway/audit_logger.go in phase 3.11 (shared-helper consolidation) so
// relocated repositories can use a single exported source.
func ToNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}
