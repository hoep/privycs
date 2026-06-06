package repository

import (
	"context"
	"database/sql"
)

// RollbackManagerRepository abstracts SQL access for the config-snapshot
// rollback manager (cmd/gateway/rollback_manager.go): the config_snapshots
// insert, status update, and load.
//
// Scope (Phase 2.98): the 3 inline-SQL sites in rollback_manager.go.
type RollbackManagerRepository interface {
	// InsertConfigSnapshot stores a config snapshot (13 values variadic).
	InsertConfigSnapshot(ctx context.Context, args ...interface{}) error
	// UpdateConfigSnapshot updates a snapshot's rollback status/timestamps
	// (6 values variadic).
	UpdateConfigSnapshot(ctx context.Context, args ...interface{}) error
	// GetConfigSnapshotRow loads a non-deleted snapshot by id (Pattern-D).
	GetConfigSnapshotRow(ctx context.Context, snapshotID interface{}) *sql.Row
}
