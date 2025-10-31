// Package persistence provides database persistence implementations.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// PostgresJobLogRepository implements JobLogRepository.
type PostgresJobLogRepository struct {
	db *sql.DB
}

// NewPostgresJobLogRepository creates a new repository.
func NewPostgresJobLogRepository(db *sql.DB) repositories.JobLogRepository {
	return &PostgresJobLogRepository{db: db}
}

// Create creates a new job log entry.
func (r *PostgresJobLogRepository) Create(ctx context.Context, log *entities.JobLog) error {
	query := `
		INSERT INTO data_retention_job_log (
			job_name, job_type, tier, start_time, status,
			rows_processed, rows_deleted, space_freed_mb,
			triggered_by, triggered_by_user, configuration_snapshot
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at
	`

	var tierStr *string
	if log.Tier != nil {
		t := string(*log.Tier)
		tierStr = &t
	}

	var configJSON interface{}
	if log.ConfigurationSnapshot != nil {
		configBytes, err := json.Marshal(log.ConfigurationSnapshot)
		if err != nil {
			return err
		}
		configJSON = configBytes
	} else {
		configJSON = nil
	}

	return r.db.QueryRowContext(ctx, query,
		log.JobName, log.JobType, tierStr, log.StartTime, log.Status,
		log.Metrics.RowsProcessed, log.Metrics.RowsDeleted, log.Metrics.SpaceFreedMB,
		log.TriggeredBy, log.TriggeredByUser, configJSON,
	).Scan(&log.ID, &log.CreatedAt)
}

// GetByID retrieves a job log by ID.
func (r *PostgresJobLogRepository) GetByID(ctx context.Context, id int64) (*entities.JobLog, error) {
	query := `
		SELECT id, job_name, job_type, tier, start_time, end_time, duration_ms,
		       status, rows_processed, rows_deleted, space_freed_mb,
		       COALESCE(error_message, ''), COALESCE(error_code, ''),
		       triggered_by, COALESCE(triggered_by_user, ''),
		       configuration_snapshot, created_at
		FROM data_retention_job_log
		WHERE id = $1
	`

	return r.scanJobLog(r.db.QueryRowContext(ctx, query, id))
}

// GetRecent retrieves recent job executions.
func (r *PostgresJobLogRepository) GetRecent(ctx context.Context, limit int) ([]*entities.JobLog, error) {
	return r.getJobLogs(ctx, "ORDER BY start_time DESC LIMIT $1", limit)
}

// GetByType retrieves job logs by type.
func (r *PostgresJobLogRepository) GetByType(ctx context.Context, jobType entities.JobType, limit int) ([]*entities.JobLog, error) {
	return r.getJobLogs(ctx, "WHERE job_type = $1 ORDER BY start_time DESC LIMIT $2", string(jobType), limit)
}

// GetByStatus retrieves job logs by status.
func (r *PostgresJobLogRepository) GetByStatus(ctx context.Context, status entities.JobStatus, limit int) ([]*entities.JobLog, error) {
	return r.getJobLogs(ctx, "WHERE status = $1 ORDER BY start_time DESC LIMIT $2", string(status), limit)
}

// GetByTimeRange retrieves job logs within time range.
func (r *PostgresJobLogRepository) GetByTimeRange(ctx context.Context, startTime, endTime time.Time) ([]*entities.JobLog, error) {
	return r.getJobLogs(ctx, "WHERE start_time >= $1 AND start_time <= $2 ORDER BY start_time DESC", startTime, endTime)
}

// GetFailedJobs retrieves failed jobs.
func (r *PostgresJobLogRepository) GetFailedJobs(ctx context.Context, since time.Time, limit int) ([]*entities.JobLog, error) {
	return r.getJobLogs(ctx, "WHERE status = 'failed' AND start_time >= $1 ORDER BY start_time DESC LIMIT $2", since, limit)
}

// GetRunningJobs retrieves running jobs.
func (r *PostgresJobLogRepository) GetRunningJobs(ctx context.Context) ([]*entities.JobLog, error) {
	return r.getJobLogs(ctx, "WHERE status = 'running' ORDER BY start_time DESC")
}

// Update updates job log.
func (r *PostgresJobLogRepository) Update(ctx context.Context, log *entities.JobLog) error {
	query := `
		UPDATE data_retention_job_log
		SET end_time = $1, duration_ms = $2, status = $3,
		    rows_processed = $4, rows_deleted = $5, space_freed_mb = $6,
		    error_message = $7, error_code = $8
		WHERE id = $9
	`

	_, err := r.db.ExecContext(ctx, query,
		log.EndTime, log.Metrics.DurationMS, log.Status,
		log.Metrics.RowsProcessed, log.Metrics.RowsDeleted, log.Metrics.SpaceFreedMB,
		log.Error.ErrorMessage, log.Error.ErrorCode, log.ID,
	)
	return err
}

// GetSuccessRate calculates success rate.
func (r *PostgresJobLogRepository) GetSuccessRate(ctx context.Context, jobType entities.JobType, since time.Time) (float64, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE status = 'succeeded')::float /
			NULLIF(COUNT(*)::float, 0) * 100 as success_rate
		FROM data_retention_job_log
		WHERE job_type = $1 AND start_time >= $2
	`

	var rate sql.NullFloat64
	err := r.db.QueryRowContext(ctx, query, string(jobType), since).Scan(&rate)
	if err != nil {
		return 0, err
	}

	if !rate.Valid {
		return 0, nil
	}

	return rate.Float64, nil
}

// getJobLogs is a helper to retrieve job logs with custom WHERE clause.
func (r *PostgresJobLogRepository) getJobLogs(ctx context.Context, whereClause string, args ...interface{}) ([]*entities.JobLog, error) {
	query := `
		SELECT id, job_name, job_type, tier, start_time, end_time, duration_ms,
		       status, rows_processed, rows_deleted, space_freed_mb,
		       COALESCE(error_message, ''), COALESCE(error_code, ''),
		       triggered_by, COALESCE(triggered_by_user, ''),
		       configuration_snapshot, created_at
		FROM data_retention_job_log
	` + whereClause

	return r.scanJobLogs(r.db.QueryContext(ctx, query, args...))
}

// scanJobLog scans a single job log row.
func (r *PostgresJobLogRepository) scanJobLog(row *sql.Row) (*entities.JobLog, error) {
	log := &entities.JobLog{}
	var tierStr sql.NullString
	var configJSON []byte

	err := row.Scan(
		&log.ID, &log.JobName, &log.JobType, &tierStr, &log.StartTime,
		&log.EndTime, &log.Metrics.DurationMS, &log.Status, &log.Metrics.RowsProcessed,
		&log.Metrics.RowsDeleted, &log.Metrics.SpaceFreedMB, &log.Error.ErrorMessage, &log.Error.ErrorCode,
		&log.TriggeredBy, &log.TriggeredByUser, &configJSON, &log.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	if tierStr.Valid {
		tier := entities.JobTier(tierStr.String)
		log.Tier = &tier
	}

	if len(configJSON) > 0 {
		if err := json.Unmarshal(configJSON, &log.ConfigurationSnapshot); err != nil {
			return nil, fmt.Errorf("failed to unmarshal configuration snapshot: %w", err)
		}
	}

	return log, nil
}

// scanJobLogs scans multiple job log rows.
func (r *PostgresJobLogRepository) scanJobLogs(rows *sql.Rows, err error) ([]*entities.JobLog, error) {
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	var logs []*entities.JobLog

	for rows.Next() {
		log := &entities.JobLog{}
		var tierStr sql.NullString
		var configJSON []byte

		err := rows.Scan(
			&log.ID, &log.JobName, &log.JobType, &tierStr, &log.StartTime,
			&log.EndTime, &log.Metrics.DurationMS, &log.Status, &log.Metrics.RowsProcessed,
			&log.Metrics.RowsDeleted, &log.Metrics.SpaceFreedMB, &log.Error.ErrorMessage, &log.Error.ErrorCode,
			&log.TriggeredBy, &log.TriggeredByUser, &configJSON, &log.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		if tierStr.Valid {
			tier := entities.JobTier(tierStr.String)
			log.Tier = &tier
		}

		if len(configJSON) > 0 {
			if err := json.Unmarshal(configJSON, &log.ConfigurationSnapshot); err != nil {
				return nil, fmt.Errorf("failed to unmarshal configuration snapshot: %w", err)
			}
		}

		logs = append(logs, log)
	}

	return logs, rows.Err()
}
