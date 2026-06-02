package repository

import (
	"context"
	"database/sql"
)

// InterfaceMigrationJobSQL is the production *sql.DB-backed
// InterfaceMigrationJobRepository.
type InterfaceMigrationJobSQL struct {
	db *sql.DB
}

// NewInterfaceMigrationJobSQL returns an InterfaceMigrationJobSQL bound to the
// given *sql.DB.
func NewInterfaceMigrationJobSQL(db *sql.DB) *InterfaceMigrationJobSQL {
	return &InterfaceMigrationJobSQL{db: db}
}

// GetStatusAndTargetRow -- finalizeTwinLink poll. SQL preserved verbatim.
func (r *InterfaceMigrationJobSQL) GetStatusAndTargetRow(ctx context.Context, jobID string) *sql.Row {
	return r.db.QueryRowContext(ctx,
		`SELECT COALESCE(status,''), target_interface_id FROM interface_migration_jobs WHERE id = $1`,
		jobID)
}
