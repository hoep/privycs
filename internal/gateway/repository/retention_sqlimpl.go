package repository

import (
	"context"
	"database/sql"
)

// RetentionSQL is the production *sql.DB-backed RetentionRepository.
type RetentionSQL struct {
	db *sql.DB
}

// NewRetentionSQL returns a RetentionSQL bound to the given *sql.DB.
func NewRetentionSQL(db *sql.DB) *RetentionSQL {
	return &RetentionSQL{db: db}
}

// ListRetentionPoliciesRows -- HandleGetRetentionPolicies. SQL preserved
// verbatim.
func (r *RetentionSQL) ListRetentionPoliciesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			id,
			table_name,
			retention_days,
			aggregation_tier,
			enabled,
			COALESCE(description, ''),
			last_cleanup_at,
			created_at,
			updated_at
		FROM data_retention_policies
		ORDER BY
			CASE aggregation_tier
				WHEN 'raw' THEN 1
				WHEN '1min' THEN 2
				WHEN '5min' THEN 3
				WHEN 'hourly' THEN 4
				WHEN 'daily' THEN 5
				WHEN 'weekly' THEN 6
				WHEN 'monthly' THEN 7
			END,
			table_name ASC
	`)
}

// UpdateRetentionPolicyRow -- HandleUpdateRetentionPolicy. SQL preserved
// verbatim (RETURNING id, created_at, updated_at).
func (r *RetentionSQL) UpdateRetentionPolicyRow(ctx context.Context, retentionDays int, enabled bool, description, tableName string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		UPDATE data_retention_policies
		SET
			retention_days = $1,
			enabled = $2,
			description = $3,
			updated_at = NOW()
		WHERE table_name = $4
		RETURNING id, created_at, updated_at
	`, retentionDays, enabled, description, tableName)
}

// ListStorageUsageRows -- HandleGetStorageUsage. SQL preserved verbatim
// (LIMIT 50; distinct from ListTopTablesBySizeRows).
func (r *RetentionSQL) ListStorageUsageRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			schemaname,
			tablename,
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)),
			pg_total_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)),
			pg_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)),
			(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename))
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC
		LIMIT 50
	`)
}

// GetDatabaseSizeRow -- HandleGetStorageOverview total database size. SQL
// preserved verbatim.
func (r *RetentionSQL) GetDatabaseSizeRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `SELECT pg_size_pretty(pg_database_size(current_database())), pg_database_size(current_database())`)
}

// GetTableCountsRow -- HandleGetStorageOverview table counts. SQL
// preserved verbatim.
func (r *RetentionSQL) GetTableCountsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE tablename LIKE '%_timeseries' OR tablename LIKE '%_1min' OR tablename LIKE '%_5min' OR tablename LIKE '%_hourly' OR tablename LIKE '%_daily')
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
	`)
}

// ListTopTablesBySizeRows -- HandleGetStorageOverview top tables. SQL
// preserved verbatim (LIMIT 10; distinct from ListStorageUsageRows).
func (r *RetentionSQL) ListTopTablesBySizeRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			schemaname,
			tablename,
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)),
			pg_total_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)),
			pg_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)),
			(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename))
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC
		LIMIT 10
	`)
}

// ListRetentionComplianceRows -- HandleGetStorageOverview retention
// compliance. SQL preserved verbatim.
func (r *RetentionSQL) ListRetentionComplianceRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			table_name,
			retention_days,
			aggregation_tier,
			total_rows,
			rows_to_cleanup,
			cleanup_percentage,
			oldest_record,
			newest_record,
			last_cleanup_at,
			enabled
		FROM v_retention_policy_compliance
		ORDER BY rows_to_cleanup DESC
	`)
}

// GetLastStorageSnapshotRow -- StorageSnapshotWorker last-snapshot lookup. SQL
// preserved verbatim.
func (r *RetentionSQL) GetLastStorageSnapshotRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT created_at FROM data_retention_storage_history ORDER BY created_at DESC LIMIT 1")
}
