package repository

import (
	"context"
	"database/sql"
)

// CleanupWorkerSQL is the production *sql.DB-backed CleanupWorkerRepository.
type CleanupWorkerSQL struct {
	db *sql.DB
}

// NewCleanupWorkerSQL returns a CleanupWorkerSQL bound to the given *sql.DB.
func NewCleanupWorkerSQL(db *sql.DB) *CleanupWorkerSQL {
	return &CleanupWorkerSQL{db: db}
}

// GetCleanupConfigRow -- loadConfigFromDatabase. SQL preserved verbatim.
func (r *CleanupWorkerSQL) GetCleanupConfigRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(cleanup_enabled, false) as cleanup_enabled,
			COALESCE(cleanup_interval_hours, 6) as cleanup_interval_hours
		FROM data_retention_config
		WHERE enabled = true
		ORDER BY created_at DESC
		LIMIT 1
	`)
}

// GetLastCleanupJobTimeRow -- getLastCleanupJobTime. SQL preserved verbatim.
func (r *CleanupWorkerSQL) GetLastCleanupJobTimeRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT start_time
		FROM data_retention_job_log
		WHERE job_type = 'cleanup'
		ORDER BY start_time DESC
		LIMIT 1
	`)
}

// GetDryRunRow -- isDryRunEnabled. SQL preserved verbatim.
func (r *CleanupWorkerSQL) GetDryRunRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(dry_run, false) as dry_run
		FROM data_retention_config
		WHERE enabled = true
		ORDER BY created_at DESC
		LIMIT 1
	`)
}

// InsertCleanupJobLogRow -- runCleanup job-log insert. SQL preserved
// verbatim (RETURNING id; 7 values variadic).
func (r *CleanupWorkerSQL) InsertCleanupJobLogRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO data_retention_job_log (
			job_name, job_type, tier, start_time, status,
			triggered_by, is_dry_run
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, args...)
}

// UpdateCleanupJobLog -- runCleanup job-log finalize. SQL preserved verbatim.
func (r *CleanupWorkerSQL) UpdateCleanupJobLog(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE data_retention_job_log
		SET end_time = $1, duration_ms = $2, status = $3,
		    rows_deleted = $4
		WHERE id = $5
	`, args...)
	return err
}

// CallCleanupFunctionRow -- callCleanupFunction. SQL preserved verbatim.
// functionName is concatenated from the worker's hardcoded cleanup-function
// allowlist (never user input), so the dynamic SELECT is safe.
func (r *CleanupWorkerSQL) CallCleanupFunctionRow(ctx context.Context, functionName string) *sql.Row {
	query := "SELECT * FROM " + functionName + "()" // #nosec G201 -- functionName is from a hardcoded allowlist, not user input
	return r.db.QueryRowContext(ctx, query)
}

// FailInterruptedCleanupJobs -- CleanupWorker.Start. Closes job-log rows a
// stopped gateway left in "running".
func (r *CleanupWorkerSQL) FailInterruptedCleanupJobs(ctx context.Context) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE data_retention_job_log
		SET status = 'failed', end_time = NOW(),
		    error_message = 'interrupted: the gateway stopped before the run finished'
		WHERE job_type = 'cleanup' AND status = 'running'
	`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// CallCleanupFunctionRolledBack runs one cleanup_* function inside a
// transaction that is always rolled back and scans its result into dest.
// Test mode (dry_run) uses it: about half the cleanup functions never read
// dry_run and would delete for real, so the worker, not each function,
// guarantees that a test run changes nothing. The counts are still the
// rows the run would have removed.
func (r *CleanupWorkerSQL) CallCleanupFunctionRolledBack(ctx context.Context, functionName string, dest ...interface{}) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	query := "SELECT * FROM " + functionName + "()" // #nosec G201 -- functionName is from a hardcoded allowlist, not user input
	return tx.QueryRowContext(ctx, query).Scan(dest...)
}
