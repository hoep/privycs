package repository

import (
	"context"
	"database/sql"
)

// CleanupWorkerRepository abstracts SQL access for the data-retention
// cleanup worker (cmd/gateway/cleanup_worker.go): the data_retention_config
// readers, the data_retention_job_log audit row, and the per-tier
// cleanup_* stored-function invocations.
//
// Scope (Phase 2.54): the 7 inline-SQL sites in cleanup_worker.go.
type CleanupWorkerRepository interface {
	// GetCleanupConfigRow returns cleanup_enabled + cleanup_interval_hours
	// from the active retention config (Pattern-D; ErrNoRows => defaults).
	GetCleanupConfigRow(ctx context.Context) *sql.Row
	// GetLastCleanupJobTimeRow returns the start_time of the most recent
	// cleanup job (Pattern-D; ErrNoRows => zero time).
	GetLastCleanupJobTimeRow(ctx context.Context) *sql.Row
	// GetDryRunRow returns the dry_run flag from the active retention config
	// (Pattern-D).
	GetDryRunRow(ctx context.Context) *sql.Row
	// InsertCleanupJobLogRow inserts a running job-log entry and returns its
	// id (Pattern-D RETURNING; 7 values variadic).
	InsertCleanupJobLogRow(ctx context.Context, args ...interface{}) *sql.Row
	// UpdateCleanupJobLog finalizes a job-log entry (end_time, duration_ms,
	// status, rows_deleted) by id.
	UpdateCleanupJobLog(ctx context.Context, args ...interface{}) error
	// CallCleanupFunctionRow invokes a single cleanup_* stored function and
	// returns its result row (Pattern-D). The caller scans either
	// (rows_deleted, time_taken) for TABLE-returning functions or
	// (rows_deleted) for INTEGER-returning ones. functionName MUST come from
	// the worker's hardcoded cleanup-function allowlist -- it is never user
	// input.
	CallCleanupFunctionRow(ctx context.Context, functionName string) *sql.Row
	// CallCleanupFunctionRolledBack runs a cleanup_* function in a
	// transaction that is always rolled back (test mode) and scans the
	// result row into dest.
	CallCleanupFunctionRolledBack(ctx context.Context, functionName string, dest ...interface{}) error
	// FailInterruptedCleanupJobs marks cleanup job-log rows still "running"
	// as failed. Only one gateway runs the worker, so at its start no earlier
	// run can still be in progress; such rows were cut off by a stop.
	FailInterruptedCleanupJobs(ctx context.Context) (int64, error)
}
