package repository

import (
	"context"
	"database/sql"
)

// InterfaceMigrationJobRepository reads interface_migration_jobs progress for
// the twin-link finalizer poll loop.
type InterfaceMigrationJobRepository interface {
	// GetStatusAndTargetRow returns (COALESCE(status,''), target_interface_id)
	// for a job. The caller scans status into a string and target into a
	// *int. Pattern-D row-handoff.
	GetStatusAndTargetRow(ctx context.Context, jobID string) *sql.Row
}
