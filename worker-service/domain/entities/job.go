package entities

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// JobID represents a unique job identifier with strong typing
type JobID string

// JobType represents the type of job to be executed
type JobType string

// JobStatus represents the current status of a job
type JobStatus string

// JobPriority represents the priority level of a job
type JobPriority int

// JobType constants for supported job types
const (
	JobTypeEmailNotification    JobType = "email_notification"
	JobTypeSMSNotification      JobType = "sms_notification"
	JobTypeDataBackup           JobType = "data_backup"
	JobTypeReportGeneration     JobType = "report_generation"
	JobTypeSecurityScan         JobType = "security_scan"
	JobTypeUserCleanup          JobType = "user_cleanup"
	JobTypeSessionCleanup       JobType = "session_cleanup"
	JobTypeAuditLogArchive      JobType = "audit_log_archive"
	JobTypeMetricsAggregation   JobType = "metrics_aggregation"
	JobTypeCertificateRenewal   JobType = "certificate_renewal"
	JobTypeVPNConfigurationSync JobType = "vpn_config_sync"
	JobTypeHealthCheck          JobType = "health_check"
	JobTypeSystemMaintenance    JobType = "system_maintenance"
	JobTypeComplianceReport     JobType = "compliance_report"
	JobTypePasswordPolicyCheck  JobType = "password_policy_check"
)

// JobStatus constants for job execution states
const (
	JobStatusPending   JobStatus = "pending"
	JobStatusQueued    JobStatus = "queued"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusRetrying  JobStatus = "retrying"
	JobStatusCancelled JobStatus = "cancelled"
	JobStatusTimeout   JobStatus = "timeout"
	JobStatusSkipped   JobStatus = "skipped"
)

// JobPriority constants for priority levels
const (
	JobPriorityCritical JobPriority = 1
	JobPriorityHigh     JobPriority = 2
	JobPriorityNormal   JobPriority = 3
	JobPriorityLow      JobPriority = 4
	JobPriorityBulk     JobPriority = 5
)

// Job represents a background job with enterprise-grade features
type Job struct {
	// Identity and Classification
	ID          JobID    `json:"id"`
	Type        JobType  `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags,omitempty"`

	// Execution Configuration
	Payload    json.RawMessage `json:"payload"`
	Priority   JobPriority     `json:"priority"`
	MaxRetries int             `json:"max_retries"`
	RetryDelay time.Duration   `json:"retry_delay"`
	Timeout    time.Duration   `json:"timeout"`

	// Scheduling
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	DelayUntil  *time.Time `json:"delay_until,omitempty"`

	// Status and Progress
	Status         JobStatus `json:"status"`
	Progress       int       `json:"progress"` // 0-100%
	CurrentAttempt int       `json:"current_attempt"`

	// Results and Errors
	Result       json.RawMessage `json:"result,omitempty"`
	ErrorMessage string          `json:"error_message,omitempty"`
	ErrorCode    string          `json:"error_code,omitempty"`

	// Execution Tracking
	StartedAt   *time.Time     `json:"started_at,omitempty"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	Duration    *time.Duration `json:"duration,omitempty"`

	// Metadata and Context
	CreatedBy string                 `json:"created_by"`
	WorkerID  string                 `json:"worker_id,omitempty"`
	QueueName string                 `json:"queue_name"`
	Context   map[string]interface{} `json:"context,omitempty"`

	// Audit Trail
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
}

// JobCreation represents the data needed to create a new job
type JobCreation struct {
	Type        JobType                `json:"type"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Payload     json.RawMessage        `json:"payload"`
	Priority    JobPriority            `json:"priority"`
	MaxRetries  int                    `json:"max_retries"`
	RetryDelay  time.Duration          `json:"retry_delay"`
	Timeout     time.Duration          `json:"timeout"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
	QueueName   string                 `json:"queue_name"`
	CreatedBy   string                 `json:"created_by"`
	Tags        []string               `json:"tags,omitempty"`
	Context     map[string]interface{} `json:"context,omitempty"`
}

// NewJob creates a new job with enterprise validation
func NewJob(creation JobCreation) (*Job, error) {
	// ULTRATHINK: Input validation
	if creation.Type == "" {
		return nil, fmt.Errorf("job type cannot be empty")
	}

	if creation.Name == "" {
		return nil, fmt.Errorf("job name cannot be empty")
	}

	if creation.CreatedBy == "" {
		return nil, fmt.Errorf("created_by cannot be empty")
	}

	if creation.QueueName == "" {
		creation.QueueName = "default"
	}

	if creation.Priority < JobPriorityCritical || creation.Priority > JobPriorityBulk {
		creation.Priority = JobPriorityNormal
	}

	if creation.MaxRetries < 0 {
		creation.MaxRetries = 3
	}

	if creation.RetryDelay <= 0 {
		creation.RetryDelay = 30 * time.Second
	}

	if creation.Timeout <= 0 {
		creation.Timeout = 30 * time.Minute
	}

	// Generate unique ID
	id := JobID(uuid.New().String())
	now := time.Now()

	job := &Job{
		ID:             id,
		Type:           creation.Type,
		Name:           creation.Name,
		Description:    creation.Description,
		Tags:           creation.Tags,
		Payload:        creation.Payload,
		Priority:       creation.Priority,
		MaxRetries:     creation.MaxRetries,
		RetryDelay:     creation.RetryDelay,
		Timeout:        creation.Timeout,
		ScheduledAt:    creation.ScheduledAt,
		Status:         JobStatusPending,
		Progress:       0,
		CurrentAttempt: 0,
		CreatedBy:      creation.CreatedBy,
		QueueName:      creation.QueueName,
		Context:        creation.Context,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}

	return job, nil
}

// Start marks the job as started and records execution metadata
func (j *Job) Start(workerID string) error {
	if j.Status != JobStatusPending && j.Status != JobStatusQueued && j.Status != JobStatusRetrying {
		return fmt.Errorf("job cannot be started in status %s", j.Status)
	}

	now := time.Now()
	j.Status = JobStatusRunning
	j.StartedAt = &now
	j.WorkerID = workerID
	j.CurrentAttempt++
	j.UpdatedAt = now
	j.Version++

	return nil
}

// Complete marks the job as completed with results
func (j *Job) Complete(result json.RawMessage) error {
	if j.Status != JobStatusRunning {
		return fmt.Errorf("job cannot be completed in status %s", j.Status)
	}

	now := time.Now()
	j.Status = JobStatusCompleted
	j.CompletedAt = &now
	j.Progress = 100
	j.Result = result

	if j.StartedAt != nil {
		duration := now.Sub(*j.StartedAt)
		j.Duration = &duration
	}

	j.UpdatedAt = now
	j.Version++

	return nil
}

// Fail marks the job as failed with error information
func (j *Job) Fail(errorMessage, errorCode string) error {
	if j.Status != JobStatusRunning {
		return fmt.Errorf("job cannot be failed in status %s", j.Status)
	}

	now := time.Now()
	j.Status = JobStatusFailed
	j.CompletedAt = &now
	j.ErrorMessage = errorMessage
	j.ErrorCode = errorCode

	if j.StartedAt != nil {
		duration := now.Sub(*j.StartedAt)
		j.Duration = &duration
	}

	j.UpdatedAt = now
	j.Version++

	return nil
}

// Retry prepares the job for retry if attempts are available
func (j *Job) Retry() error {
	if j.Status != JobStatusFailed {
		return fmt.Errorf("job cannot be retried in status %s", j.Status)
	}

	if j.CurrentAttempt >= j.MaxRetries {
		return fmt.Errorf("job has exceeded maximum retry attempts")
	}

	now := time.Now()
	j.Status = JobStatusRetrying
	delayUntil := now.Add(j.RetryDelay)
	j.DelayUntil = &delayUntil
	j.ErrorMessage = ""
	j.ErrorCode = ""
	j.StartedAt = nil
	j.CompletedAt = nil
	j.Duration = nil
	j.UpdatedAt = now
	j.Version++

	return nil
}

// Cancel marks the job as cancelled
func (j *Job) Cancel(reason string) error {
	if j.Status == JobStatusCompleted || j.Status == JobStatusCancelled {
		return fmt.Errorf("job cannot be cancelled in status %s", j.Status)
	}

	now := time.Now()
	j.Status = JobStatusCancelled
	j.ErrorMessage = fmt.Sprintf("Cancelled: %s", reason)
	j.CompletedAt = &now

	if j.StartedAt != nil {
		duration := now.Sub(*j.StartedAt)
		j.Duration = &duration
	}

	j.UpdatedAt = now
	j.Version++

	return nil
}

// UpdateProgress updates the job progress percentage
func (j *Job) UpdateProgress(progress int) error {
	if j.Status != JobStatusRunning {
		return fmt.Errorf("progress can only be updated for running jobs")
	}

	if progress < 0 || progress > 100 {
		return fmt.Errorf("progress must be between 0 and 100")
	}

	j.Progress = progress
	j.UpdatedAt = time.Now()
	j.Version++

	return nil
}

// IsRetryable checks if the job can be retried
func (j *Job) IsRetryable() bool {
	return j.Status == JobStatusFailed && j.CurrentAttempt < j.MaxRetries
}

// IsScheduled checks if the job is scheduled for future execution
func (j *Job) IsScheduled() bool {
	if j.ScheduledAt == nil {
		return false
	}
	return j.ScheduledAt.After(time.Now())
}

// IsDelayed checks if the job is delayed (waiting for retry)
func (j *Job) IsDelayed() bool {
	if j.DelayUntil == nil {
		return false
	}
	return j.DelayUntil.After(time.Now())
}

// IsExecutable checks if the job can be executed now
func (j *Job) IsExecutable() bool {
	if j.Status != JobStatusPending && j.Status != JobStatusQueued && j.Status != JobStatusRetrying {
		return false
	}

	if j.IsScheduled() || j.IsDelayed() {
		return false
	}

	return true
}

// GetExecutionDuration returns the duration of job execution
func (j *Job) GetExecutionDuration() time.Duration {
	if j.Duration != nil {
		return *j.Duration
	}

	if j.StartedAt != nil {
		return time.Since(*j.StartedAt)
	}

	return 0
}

// GetEstimatedCompletion estimates completion time based on progress
func (j *Job) GetEstimatedCompletion() *time.Time {
	if j.Status != JobStatusRunning || j.StartedAt == nil || j.Progress == 0 {
		return nil
	}

	elapsed := time.Since(*j.StartedAt)
	totalEstimate := time.Duration(float64(elapsed) / float64(j.Progress) * 100)
	remaining := totalEstimate - elapsed

	estimated := time.Now().Add(remaining)
	return &estimated
}

// Clone creates a deep copy of the job
func (j *Job) Clone() *Job {
	clone := *j

	// Deep copy slices and maps
	if j.Tags != nil {
		clone.Tags = make([]string, len(j.Tags))
		copy(clone.Tags, j.Tags)
	}

	if j.Context != nil {
		clone.Context = make(map[string]interface{})
		for k, v := range j.Context {
			clone.Context[k] = v
		}
	}

	// Deep copy time pointers
	if j.ScheduledAt != nil {
		scheduledAt := *j.ScheduledAt
		clone.ScheduledAt = &scheduledAt
	}

	if j.DelayUntil != nil {
		delayUntil := *j.DelayUntil
		clone.DelayUntil = &delayUntil
	}

	if j.StartedAt != nil {
		startedAt := *j.StartedAt
		clone.StartedAt = &startedAt
	}

	if j.CompletedAt != nil {
		completedAt := *j.CompletedAt
		clone.CompletedAt = &completedAt
	}

	if j.Duration != nil {
		duration := *j.Duration
		clone.Duration = &duration
	}

	return &clone
}

// Validate performs comprehensive job validation
func (j *Job) Validate() error {
	if j.ID == "" {
		return fmt.Errorf("job ID cannot be empty")
	}

	if j.Type == "" {
		return fmt.Errorf("job type cannot be empty")
	}

	if j.Name == "" {
		return fmt.Errorf("job name cannot be empty")
	}

	if j.CreatedBy == "" {
		return fmt.Errorf("created_by cannot be empty")
	}

	if j.QueueName == "" {
		return fmt.Errorf("queue name cannot be empty")
	}

	if j.Priority < JobPriorityCritical || j.Priority > JobPriorityBulk {
		return fmt.Errorf("invalid job priority: %d", j.Priority)
	}

	if j.MaxRetries < 0 {
		return fmt.Errorf("max_retries cannot be negative")
	}

	if j.RetryDelay < 0 {
		return fmt.Errorf("retry_delay cannot be negative")
	}

	if j.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	if j.Progress < 0 || j.Progress > 100 {
		return fmt.Errorf("progress must be between 0 and 100")
	}

	if j.CurrentAttempt < 0 {
		return fmt.Errorf("current_attempt cannot be negative")
	}

	return nil
}
