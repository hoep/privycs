package repository

import (
	"context"
	"database/sql"
)

// RetentionRepository abstracts SQL access for the data-retention and
// storage-overview admin API (cmd/gateway/retention_api.go): the
// data_retention_policies table, pg_tables/pg_database_size catalog
// readers, and the v_retention_policy_compliance view.
//
// All readers use Pattern-D row-handoff because the scan targets
// (RetentionPolicy, StorageUsage, RetentionCompliance) live in package
// main alongside the HTTP handlers.
//
// Scope (Phase 2.53): the 7 inline-SQL sites in retention_api.go.
type RetentionRepository interface {
	// ListRetentionPoliciesRows returns all retention policies ordered by
	// aggregation tier then table name (Pattern-D).
	ListRetentionPoliciesRows(ctx context.Context) (*sql.Rows, error)
	// UpdateRetentionPolicyRow updates one policy by table_name and returns
	// id, created_at, updated_at (Pattern-D RETURNING).
	UpdateRetentionPolicyRow(ctx context.Context, retentionDays int, enabled bool, description, tableName string) *sql.Row
	// ListStorageUsageRows returns the top 50 tables by total relation size
	// (Pattern-D). Distinct from ListTopTablesBySizeRows by LIMIT (50).
	ListStorageUsageRows(ctx context.Context) (*sql.Rows, error)
	// GetDatabaseSizeRow returns the current database's pretty + raw byte
	// size (Pattern-D).
	GetDatabaseSizeRow(ctx context.Context) *sql.Row
	// GetTableCountsRow returns total tables and time-series table count
	// (Pattern-D).
	GetTableCountsRow(ctx context.Context) *sql.Row
	// ListTopTablesBySizeRows returns the top 10 tables by total relation
	// size (Pattern-D). Distinct from ListStorageUsageRows by LIMIT (10).
	ListTopTablesBySizeRows(ctx context.Context) (*sql.Rows, error)
	// ListRetentionComplianceRows returns the v_retention_policy_compliance
	// view ordered by rows_to_cleanup (Pattern-D).
	ListRetentionComplianceRows(ctx context.Context) (*sql.Rows, error)

	// GetLastStorageSnapshotRow returns the created_at of the most recent
	// data_retention_storage_history row (Pattern-D row-handoff; the caller
	// scans a *time.Time and treats sql.ErrNoRows as "no prior snapshot").
	GetLastStorageSnapshotRow(ctx context.Context) *sql.Row
}
