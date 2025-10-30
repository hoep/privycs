// Package entities contains the domain entities for data retention management.
package entities

import (
	"errors"
	"time"
)

// JobType defines the type of retention job.
type JobType string

const (
	JobTypeAggregation  JobType = "aggregation"
	JobTypeCleanup      JobType = "cleanup"
	JobTypeVerification JobType = "verification"
	JobTypeSnapshot     JobType = "snapshot"
)

// JobStatus defines the execution status of a job.
type JobStatus string

const (
	JobStatusRunning   JobStatus = "running"
	JobStatusSucceeded JobStatus = "succeeded"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// JobTier defines the aggregation tier for the job.
type JobTier string

const (
	JobTierRaw    JobTier = "raw"
	JobTier1Min   JobTier = "1min"
	JobTier5Min   JobTier = "5min"
	JobTierHourly JobTier = "hourly"
	JobTierAll    JobTier = "all"
)

// TriggerSource defines who/what triggered the job.
type TriggerSource string

const (
	TriggerSourceCron   TriggerSource = "cron"
	TriggerSourceManual TriggerSource = "manual"
	TriggerSourceAPI    TriggerSource = "api"
	TriggerSourceSystem TriggerSource = "system"
)

// JobLog represents an audit log entry for retention job execution.
//
// This entity provides complete audit trail for all retention operations
// including aggregation, cleanup, and verification jobs.
//
// COMPLIANCE: SOC 2 / ISO 27001
// - All retention operations must be logged
// - Execution duration tracked for performance monitoring
// - Error messages captured for troubleshooting
// - Trigger source tracked for audit purposes
//
// USE CASES:
// - Monitor job execution success rate
// - Identify performance bottlenecks
// - Troubleshoot failed jobs
// - Audit retention operations for compliance
// JobExecutionMetrics contains job execution performance metrics.
type JobExecutionMetrics struct {
	RowsProcessed int64 `json:"rows_processed"`
	RowsDeleted   int64 `json:"rows_deleted"`
	SpaceFreedMB  int   `json:"space_freed_mb"`
	DurationMS    *int  `json:"duration_ms,omitempty"`
}

// JobError contains error information for failed jobs.
type JobError struct {
	ErrorMessage string `json:"error_message,omitempty"`
	ErrorCode    string `json:"error_code,omitempty"`
}

// JobLog represents a data retention job execution log.
type JobLog struct {
	ID                    int64               `json:"id"`
	JobName               string              `json:"job_name"`
	JobType               JobType             `json:"job_type"`
	Tier                  *JobTier            `json:"tier,omitempty"`
	Status                JobStatus           `json:"status"`
	TriggeredBy           TriggerSource       `json:"triggered_by"`
	TriggeredByUser       string              `json:"triggered_by_user,omitempty"`
	ConfigurationSnapshot interface{}         `json:"configuration_snapshot,omitempty"`
	Metrics               JobExecutionMetrics `json:"metrics"`
	Error                 JobError            `json:"error,omitempty"`
	StartTime             time.Time           `json:"start_time"`
	EndTime               *time.Time          `json:"end_time,omitempty"`
	CreatedAt             time.Time           `json:"created_at"`
}

// JobLogConfig contains configuration for creating a new job log.
type JobLogConfig struct {
	JobName         string
	JobType         JobType
	Tier            *JobTier
	TriggeredBy     TriggerSource
	TriggeredByUser string
}

// NewJobLog creates a new job log entry for a starting job.
//
// Parameters:
//   - config: Job log configuration
//
// Returns:
//   - *JobLog: Valid job log entry
//   - error: Validation error
func NewJobLog(config JobLogConfig) (*JobLog, error) {
	jobName := config.JobName
	jobType := config.JobType
	tier := config.Tier
	triggeredBy := config.TriggeredBy
	triggeredByUser := config.TriggeredByUser
	if jobName == "" {
		return nil, errors.New("job_name is required")
	}

	if err := validateJobType(jobType); err != nil {
		return nil, err
	}

	if err := validateTriggerSource(triggeredBy); err != nil {
		return nil, err
	}

	// Validate triggeredByUser required for manual/API triggers
	if (triggeredBy == TriggerSourceManual || triggeredBy == TriggerSourceAPI) && triggeredByUser == "" {
		return nil, errors.New("triggered_by_user is required for manual/API triggers")
	}

	// Validate tier if provided
	if tier != nil {
		if err := validateJobTier(*tier); err != nil {
			return nil, err
		}
	}

	now := time.Now()
	return &JobLog{
		JobName:         jobName,
		JobType:         jobType,
		Tier:            tier,
		StartTime:       now,
		Status:          JobStatusRunning,
		Metrics:         JobExecutionMetrics{},
		TriggeredBy:     triggeredBy,
		TriggeredByUser: triggeredByUser,
		CreatedAt:       now,
	}, nil
}

// Complete marks the job as successfully completed.
//
// Parameters:
//   - rowsProcessed: Number of rows processed/aggregated
//   - rowsDeleted: Number of rows deleted (for cleanup jobs)
//   - spaceFreedMB: Storage space freed in megabytes
func (jl *JobLog) Complete(rowsProcessed, rowsDeleted int64, spaceFreedMB int) {
	now := time.Now()
	jl.EndTime = &now
	jl.Status = JobStatusSucceeded
	jl.Metrics.RowsProcessed = rowsProcessed
	jl.Metrics.RowsDeleted = rowsDeleted
	jl.Metrics.SpaceFreedMB = spaceFreedMB

	// Calculate duration
	duration := int(now.Sub(jl.StartTime).Milliseconds())
	jl.Metrics.DurationMS = &duration
}

// Fail marks the job as failed with error details.
//
// Parameters:
//   - errorMsg: Human-readable error message
//   - errorCode: Machine-readable error code (optional)
func (jl *JobLog) Fail(errorMsg, errorCode string) {
	now := time.Now()
	jl.EndTime = &now
	jl.Status = JobStatusFailed
	jl.Error.ErrorMessage = errorMsg
	jl.Error.ErrorCode = errorCode

	// Calculate duration
	duration := int(now.Sub(jl.StartTime).Milliseconds())
	jl.Metrics.DurationMS = &duration
}

// Cancel marks the job as cancelled.
//
// Parameters:
//   - reason: Reason for cancellation
func (jl *JobLog) Cancel(reason string) {
	now := time.Now()
	jl.EndTime = &now
	jl.Status = JobStatusCancelled
	jl.Error.ErrorMessage = reason

	// Calculate duration
	duration := int(now.Sub(jl.StartTime).Milliseconds())
	jl.Metrics.DurationMS = &duration
}

// IsRunning checks if the job is currently running.
func (jl *JobLog) IsRunning() bool {
	return jl.Status == JobStatusRunning && jl.EndTime == nil
}

// IsCompleted checks if the job completed successfully.
func (jl *JobLog) IsCompleted() bool {
	return jl.Status == JobStatusSucceeded
}

// IsFailed checks if the job failed.
func (jl *JobLog) IsFailed() bool {
	return jl.Status == JobStatusFailed
}

// GetDuration returns the job execution duration.
//
// Returns:
//   - time.Duration: Execution duration (0 if still running)
func (jl *JobLog) GetDuration() time.Duration {
	if jl.Metrics.DurationMS != nil {
		return time.Duration(*jl.Metrics.DurationMS) * time.Millisecond
	}
	if jl.EndTime != nil {
		return jl.EndTime.Sub(jl.StartTime)
	}
	// Still running
	return time.Since(jl.StartTime)
}

// GetRowsPerSecond calculates processing throughput.
//
// Returns:
//   - float64: Rows processed per second (0 if duration is 0)
func (jl *JobLog) GetRowsPerSecond() float64 {
	duration := jl.GetDuration().Seconds()
	if duration > 0 && jl.Metrics.RowsProcessed > 0 {
		return float64(jl.Metrics.RowsProcessed) / duration
	}
	return 0
}

// SetConfigurationSnapshot captures the retention configuration at job execution time.
//
// This provides audit trail of what configuration was active when the job ran.
//
// Parameters:
//   - config: The active retention configuration (typically RetentionConfig)
func (jl *JobLog) SetConfigurationSnapshot(config interface{}) {
	jl.ConfigurationSnapshot = config
}

// Validate checks if the job log meets business rules.
func (jl *JobLog) Validate() error {
	if jl.JobName == "" {
		return errors.New("job_name is required")
	}

	if err := validateJobType(jl.JobType); err != nil {
		return err
	}

	if err := validateJobStatus(jl.Status); err != nil {
		return err
	}

	if err := validateTriggerSource(jl.TriggeredBy); err != nil {
		return err
	}

	if jl.Tier != nil {
		if err := validateJobTier(*jl.Tier); err != nil {
			return err
		}
	}

	// Validate user required for manual/API triggers
	if (jl.TriggeredBy == TriggerSourceManual || jl.TriggeredBy == TriggerSourceAPI) && jl.TriggeredByUser == "" {
		return errors.New("triggered_by_user is required for manual/API triggers")
	}

	return nil
}

// validateJobType checks if the job type is valid.
func validateJobType(jt JobType) error {
	switch jt {
	case JobTypeAggregation, JobTypeCleanup, JobTypeVerification, JobTypeSnapshot:
		return nil
	default:
		return errors.New("invalid job_type: must be aggregation, cleanup, verification, or snapshot")
	}
}

// validateJobStatus checks if the job status is valid.
func validateJobStatus(js JobStatus) error {
	switch js {
	case JobStatusRunning, JobStatusSucceeded, JobStatusFailed, JobStatusCancelled:
		return nil
	default:
		return errors.New("invalid job_status: must be running, succeeded, failed, or cancelled")
	}
}

// validateJobTier checks if the job tier is valid.
func validateJobTier(jt JobTier) error {
	switch jt {
	case JobTierRaw, JobTier1Min, JobTier5Min, JobTierHourly, JobTierAll:
		return nil
	default:
		return errors.New("invalid job_tier: must be raw, 1min, 5min, hourly, or all")
	}
}

// validateTriggerSource checks if the trigger source is valid.
func validateTriggerSource(ts TriggerSource) error {
	switch ts {
	case TriggerSourceCron, TriggerSourceManual, TriggerSourceAPI, TriggerSourceSystem:
		return nil
	default:
		return errors.New("invalid trigger_source: must be cron, manual, api, or system")
	}
}
