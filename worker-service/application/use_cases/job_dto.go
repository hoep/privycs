package use_cases

import (
	"encoding/json"
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// Job Use Case Request DTOs

// CreateJobRequest represents a request to create a new job
type CreateJobRequest struct {
	Type        entities.JobType       `json:"type" validate:"required"`
	Name        string                 `json:"name" validate:"required,min=1,max=255"`
	Description string                 `json:"description" validate:"max=1000"`
	Payload     json.RawMessage        `json:"payload" validate:"required"`
	Priority    entities.JobPriority   `json:"priority" validate:"required,min=1,max=5"`
	MaxRetries  int                    `json:"max_retries" validate:"min=0,max=10"`
	RetryDelay  time.Duration          `json:"retry_delay" validate:"min=0"`
	Timeout     time.Duration          `json:"timeout" validate:"required,min=1s"`
	ScheduledAt *time.Time             `json:"scheduled_at"`
	QueueName   string                 `json:"queue_name" validate:"required,min=1,max=100"`
	CreatedBy   string                 `json:"created_by" validate:"required,min=1,max=100"`
	Tags        []string               `json:"tags"`
	Context     map[string]interface{} `json:"context"`
}

// GetJobRequest represents a request to get a job
type GetJobRequest struct {
	JobID entities.JobID `json:"job_id" validate:"required"`
}

// UpdateJobRequest represents a request to update a job
type UpdateJobRequest struct {
	JobID       entities.JobID         `json:"job_id" validate:"required"`
	Name        *string                `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string                `json:"description" validate:"omitempty,max=1000"`
	Priority    *entities.JobPriority  `json:"priority" validate:"omitempty,min=1,max=5"`
	ScheduledAt *time.Time             `json:"scheduled_at"`
	Tags        []string               `json:"tags"`
	Context     map[string]interface{} `json:"context"`
	UpdatedBy   string                 `json:"updated_by" validate:"required,min=1,max=100"`
}

// DeleteJobRequest represents a request to delete a job
type DeleteJobRequest struct {
	JobID     entities.JobID `json:"job_id" validate:"required"`
	DeletedBy string         `json:"deleted_by" validate:"required,min=1,max=100"`
	Reason    string         `json:"reason" validate:"max=500"`
}

// StartJobRequest represents a request to start a job
type StartJobRequest struct {
	JobID    entities.JobID `json:"job_id" validate:"required"`
	WorkerID string         `json:"worker_id" validate:"required,min=1,max=100"`
}

// CompleteJobRequest represents a request to complete a job
type CompleteJobRequest struct {
	JobID        entities.JobID       `json:"job_id" validate:"required"`
	Result       json.RawMessage      `json:"result"`
	CreateResult bool                 `json:"create_result"`
	ResultType   entities.ResultType  `json:"result_type"`
	ScheduleID   *entities.ScheduleID `json:"schedule_id"`
}

// FailJobRequest represents a request to fail a job
type FailJobRequest struct {
	JobID        entities.JobID       `json:"job_id" validate:"required"`
	ErrorMessage string               `json:"error_message" validate:"required,min=1,max=1000"`
	ErrorCode    string               `json:"error_code" validate:"required,min=1,max=50"`
	CreateResult bool                 `json:"create_result"`
	ScheduleID   *entities.ScheduleID `json:"schedule_id"`
}

// CancelJobRequest represents a request to cancel a job
type CancelJobRequest struct {
	JobID       entities.JobID `json:"job_id" validate:"required"`
	CancelledBy string         `json:"cancelled_by" validate:"required,min=1,max=100"`
	Reason      string         `json:"reason" validate:"required,min=1,max=500"`
}

// UpdateJobProgressRequest represents a request to update job progress
type UpdateJobProgressRequest struct {
	JobID    entities.JobID `json:"job_id" validate:"required"`
	Progress int            `json:"progress" validate:"min=0,max=100"`
}

// GetJobStatusRequest represents a request to get job status
type GetJobStatusRequest struct {
	JobID entities.JobID `json:"job_id" validate:"required"`
}

// GetJobHistoryRequest represents a request to get job history
type GetJobHistoryRequest struct {
	JobID entities.JobID `json:"job_id" validate:"required"`
	Limit int            `json:"limit" validate:"min=1,max=100"`
}

// RetryJobRequest represents a request to retry a job
type RetryJobRequest struct {
	JobID entities.JobID `json:"job_id" validate:"required"`
}

// ScheduleRetryRequest represents a request to schedule a job retry
type ScheduleRetryRequest struct {
	JobID   entities.JobID `json:"job_id" validate:"required"`
	RetryAt time.Time      `json:"retry_at" validate:"required"`
}

// GetRetryableJobsRequest represents a request to get retryable jobs
type GetRetryableJobsRequest struct {
	QueueName string `json:"queue_name"`
	Limit     int    `json:"limit" validate:"min=1,max=1000"`
	Offset    int    `json:"offset" validate:"min=0"`
}

// EnqueueJobRequest represents a request to enqueue a job
type EnqueueJobRequest struct {
	JobID     entities.JobID `json:"job_id" validate:"required"`
	QueueName string         `json:"queue_name" validate:"required,min=1,max=100"`
}

// DequeueJobRequest represents a request to dequeue a job
type DequeueJobRequest struct {
	QueueName string `json:"queue_name" validate:"required,min=1,max=100"`
	WorkerID  string `json:"worker_id" validate:"required,min=1,max=100"`
	Count     int    `json:"count" validate:"min=1,max=10"`
}

// RequeueJobRequest represents a request to requeue a job
type RequeueJobRequest struct {
	JobID  entities.JobID `json:"job_id" validate:"required"`
	Reason string         `json:"reason" validate:"max=500"`
}

// CreateJobBatchRequest represents a request to create multiple jobs
type CreateJobBatchRequest struct {
	Jobs      []CreateJobRequest `json:"jobs" validate:"required,min=1,max=100"`
	CreatedBy string             `json:"created_by" validate:"required,min=1,max=100"`
}

// ProcessJobBatchRequest represents a request to process a batch of jobs
type ProcessJobBatchRequest struct {
	JobIDs    []entities.JobID `json:"job_ids" validate:"required,min=1,max=100"`
	WorkerID  string           `json:"worker_id" validate:"required,min=1,max=100"`
	BatchSize int              `json:"batch_size" validate:"min=1,max=10"`
}

// ListJobsRequest represents a request to list jobs
type ListJobsRequest struct {
	Status      *entities.JobStatus   `json:"status"`
	Type        *entities.JobType     `json:"type"`
	Priority    *entities.JobPriority `json:"priority"`
	QueueName   string                `json:"queue_name"`
	WorkerID    string                `json:"worker_id"`
	CreatedFrom *time.Time            `json:"created_from"`
	CreatedTo   *time.Time            `json:"created_to"`
	Limit       int                   `json:"limit" validate:"min=1,max=1000"`
	Offset      int                   `json:"offset" validate:"min=0"`
	SortBy      string                `json:"sort_by"`
	SortOrder   string                `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// SearchJobsRequest represents a request to search jobs
type SearchJobsRequest struct {
	Query       string                 `json:"query" validate:"required,min=1,max=255"`
	Status      []entities.JobStatus   `json:"status"`
	Type        []entities.JobType     `json:"type"`
	Priority    []entities.JobPriority `json:"priority"`
	QueueNames  []string               `json:"queue_names"`
	WorkerIDs   []string               `json:"worker_ids"`
	CreatedFrom *time.Time             `json:"created_from"`
	CreatedTo   *time.Time             `json:"created_to"`
	StartedFrom *time.Time             `json:"started_from"`
	StartedTo   *time.Time             `json:"started_to"`
	Tags        []string               `json:"tags"`
	HasErrors   *bool                  `json:"has_errors"`
	Limit       int                    `json:"limit" validate:"min=1,max=1000"`
	Offset      int                    `json:"offset" validate:"min=0"`
	SortBy      string                 `json:"sort_by"`
	SortOrder   string                 `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// GetJobsByQueueRequest represents a request to get jobs by queue
type GetJobsByQueueRequest struct {
	QueueName string `json:"queue_name" validate:"required,min=1,max=100"`
	Limit     int    `json:"limit" validate:"min=1,max=1000"`
	Offset    int    `json:"offset" validate:"min=0"`
}

// GetJobsByStatusRequest represents a request to get jobs by status
type GetJobsByStatusRequest struct {
	Status entities.JobStatus `json:"status" validate:"required"`
	Limit  int                `json:"limit" validate:"min=1,max=1000"`
	Offset int                `json:"offset" validate:"min=0"`
}

// GetJobStatsRequest represents a request to get job statistics
type GetJobStatsRequest struct {
	From      time.Time         `json:"from" validate:"required"`
	To        time.Time         `json:"to" validate:"required"`
	QueueName string            `json:"queue_name"`
	JobType   *entities.JobType `json:"job_type"`
}

// GetJobMetricsRequest represents a request to get job metrics
type GetJobMetricsRequest struct {
	JobID entities.JobID `json:"job_id" validate:"required"`
}

// GetWorkerStatsRequest represents a request to get worker statistics
type GetWorkerStatsRequest struct {
	WorkerID string    `json:"worker_id" validate:"required,min=1,max=100"`
	From     time.Time `json:"from" validate:"required"`
	To       time.Time `json:"to" validate:"required"`
}

// CleanupJobsRequest represents a request to cleanup jobs
type CleanupJobsRequest struct {
	Status    entities.JobStatus `json:"status" validate:"required"`
	OlderThan time.Time          `json:"older_than" validate:"required"`
	DryRun    bool               `json:"dry_run"`
	Limit     int                `json:"limit" validate:"min=1,max=10000"`
}

// ArchiveJobsRequest represents a request to archive jobs
type ArchiveJobsRequest struct {
	OlderThan time.Time `json:"older_than" validate:"required"`
	DryRun    bool      `json:"dry_run"`
	Limit     int       `json:"limit" validate:"min=1,max=10000"`
}

// PurgeJobsRequest represents a request to purge jobs
type PurgeJobsRequest struct {
	QueueName string    `json:"queue_name" validate:"required,min=1,max=100"`
	OlderThan time.Time `json:"older_than" validate:"required"`
	DryRun    bool      `json:"dry_run"`
}

// Job Use Case Response DTOs

// CreateJobResponse represents the response from creating a job
type CreateJobResponse struct {
	Job *entities.Job `json:"job"`
}

// GetJobResponse represents the response from getting a job
type GetJobResponse struct {
	Job *entities.Job `json:"job"`
}

// UpdateJobResponse represents the response from updating a job
type UpdateJobResponse struct {
	Job *entities.Job `json:"job"`
}

// DeleteJobResponse represents the response from deleting a job
type DeleteJobResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// StartJobResponse represents the response from starting a job
type StartJobResponse struct {
	Job *entities.Job `json:"job"`
}

// CompleteJobResponse represents the response from completing a job
type CompleteJobResponse struct {
	Job       *entities.Job       `json:"job"`
	JobResult *entities.JobResult `json:"job_result,omitempty"`
}

// FailJobResponse represents the response from failing a job
type FailJobResponse struct {
	Job       *entities.Job       `json:"job"`
	JobResult *entities.JobResult `json:"job_result,omitempty"`
	WillRetry bool                `json:"will_retry"`
}

// CancelJobResponse represents the response from cancelling a job
type CancelJobResponse struct {
	Job     *entities.Job `json:"job"`
	Success bool          `json:"success"`
	Message string        `json:"message"`
}

// UpdateJobProgressResponse represents the response from updating job progress
type UpdateJobProgressResponse struct {
	Job *entities.Job `json:"job"`
}

// GetJobStatusResponse represents the response from getting job status
type GetJobStatusResponse struct {
	JobID               entities.JobID     `json:"job_id"`
	Status              entities.JobStatus `json:"status"`
	Progress            int                `json:"progress"`
	CurrentAttempt      int                `json:"current_attempt"`
	StartedAt           *time.Time         `json:"started_at,omitempty"`
	EstimatedCompletion *time.Time         `json:"estimated_completion,omitempty"`
	ExecutionDuration   time.Duration      `json:"execution_duration"`
	WorkerID            string             `json:"worker_id,omitempty"`
	ErrorMessage        string             `json:"error_message,omitempty"`
}

// GetJobHistoryResponse represents the response from getting job history
type GetJobHistoryResponse struct {
	JobID   entities.JobID     `json:"job_id"`
	History []*JobHistoryEntry `json:"history"`
	Total   int64              `json:"total"`
}

// JobHistoryEntry represents a single entry in job history
type JobHistoryEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Status    entities.JobStatus     `json:"status"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
	WorkerID  string                 `json:"worker_id,omitempty"`
	Attempt   int                    `json:"attempt,omitempty"`
}

// RetryJobResponse represents the response from retrying a job
type RetryJobResponse struct {
	Job *entities.Job `json:"job"`
}

// ScheduleRetryResponse represents the response from scheduling a retry
type ScheduleRetryResponse struct {
	Job     *entities.Job `json:"job"`
	Success bool          `json:"success"`
	Message string        `json:"message"`
}

// GetRetryableJobsResponse represents the response from getting retryable jobs
type GetRetryableJobsResponse struct {
	Jobs    []*entities.Job `json:"jobs"`
	Total   int64           `json:"total"`
	HasMore bool            `json:"has_more"`
}

// EnqueueJobResponse represents the response from enqueuing a job
type EnqueueJobResponse struct {
	Job      *entities.Job `json:"job"`
	Position int           `json:"position"` // Position in queue
	Success  bool          `json:"success"`
}

// DequeueJobResponse represents the response from dequeuing jobs
type DequeueJobResponse struct {
	Jobs      []*entities.Job `json:"jobs"`
	Count     int             `json:"count"`
	QueueName string          `json:"queue_name"`
}

// RequeueJobResponse represents the response from requeuing a job
type RequeueJobResponse struct {
	Job     *entities.Job `json:"job"`
	Success bool          `json:"success"`
	Message string        `json:"message"`
}

// CreateJobBatchResponse represents the response from creating job batch
type CreateJobBatchResponse struct {
	Jobs    []*entities.Job `json:"jobs"`
	Success int             `json:"success"`
	Failed  int             `json:"failed"`
	Errors  []BatchError    `json:"errors,omitempty"`
}

// BatchError represents an error in batch processing
type BatchError struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// ProcessJobBatchResponse represents the response from processing job batch
type ProcessJobBatchResponse struct {
	ProcessedJobs []*entities.Job `json:"processed_jobs"`
	Success       int             `json:"success"`
	Failed        int             `json:"failed"`
	Errors        []BatchError    `json:"errors,omitempty"`
}

// ListJobsResponse represents the response from listing jobs
type ListJobsResponse struct {
	Jobs       []*entities.Job `json:"jobs"`
	Total      int64           `json:"total"`
	Limit      int             `json:"limit"`
	Offset     int             `json:"offset"`
	HasMore    bool            `json:"has_more"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

// SearchJobsResponse represents the response from searching jobs
type SearchJobsResponse struct {
	Jobs       []*entities.Job `json:"jobs"`
	Total      int64           `json:"total"`
	Limit      int             `json:"limit"`
	Offset     int             `json:"offset"`
	HasMore    bool            `json:"has_more"`
	NextCursor string          `json:"next_cursor,omitempty"`
	Query      string          `json:"query"`
}

// GetJobsByQueueResponse represents the response from getting jobs by queue
type GetJobsByQueueResponse struct {
	QueueName string          `json:"queue_name"`
	Jobs      []*entities.Job `json:"jobs"`
	Total     int64           `json:"total"`
	HasMore   bool            `json:"has_more"`
}

// GetJobsByStatusResponse represents the response from getting jobs by status
type GetJobsByStatusResponse struct {
	Status  entities.JobStatus `json:"status"`
	Jobs    []*entities.Job    `json:"jobs"`
	Total   int64              `json:"total"`
	HasMore bool               `json:"has_more"`
}

// GetJobStatsResponse represents the response from getting job statistics
type GetJobStatsResponse struct {
	TimeRange         TimeRange                      `json:"time_range"`
	TotalJobs         int64                          `json:"total_jobs"`
	JobsByStatus      map[entities.JobStatus]int64   `json:"jobs_by_status"`
	JobsByType        map[entities.JobType]int64     `json:"jobs_by_type"`
	JobsByPriority    map[entities.JobPriority]int64 `json:"jobs_by_priority"`
	JobsByQueue       map[string]int64               `json:"jobs_by_queue"`
	AvgProcessTime    time.Duration                  `json:"avg_process_time"`
	AvgWaitTime       time.Duration                  `json:"avg_wait_time"`
	TotalProcessTime  time.Duration                  `json:"total_process_time"`
	SuccessRate       float64                        `json:"success_rate"`
	FailureRate       float64                        `json:"failure_rate"`
	RetryRate         float64                        `json:"retry_rate"`
	ThroughputPerHour float64                        `json:"throughput_per_hour"`
	CreatedToday      int64                          `json:"created_today"`
	CompletedToday    int64                          `json:"completed_today"`
	FailedToday       int64                          `json:"failed_today"`
}

// GetJobMetricsResponse represents the response from getting job metrics
type GetJobMetricsResponse struct {
	JobID               entities.JobID     `json:"job_id"`
	ExecutionTime       time.Duration      `json:"execution_time"`
	WaitTime            time.Duration      `json:"wait_time"`
	Progress            int                `json:"progress"`
	Status              entities.JobStatus `json:"status"`
	Attempts            int                `json:"attempts"`
	EstimatedCompletion *time.Time         `json:"estimated_completion,omitempty"`
	ResourceUsage       ResourceUsage      `json:"resource_usage"`
	PerformanceScore    float64            `json:"performance_score"`
}

// GetWorkerStatsResponse represents the response from getting worker statistics
type GetWorkerStatsResponse struct {
	WorkerID         string                         `json:"worker_id"`
	TimeRange        TimeRange                      `json:"time_range"`
	TotalJobs        int64                          `json:"total_jobs"`
	CompletedJobs    int64                          `json:"completed_jobs"`
	FailedJobs       int64                          `json:"failed_jobs"`
	CurrentJobs      int64                          `json:"current_jobs"`
	JobsByType       map[entities.JobType]int64     `json:"jobs_by_type"`
	JobsByPriority   map[entities.JobPriority]int64 `json:"jobs_by_priority"`
	AvgProcessTime   time.Duration                  `json:"avg_process_time"`
	TotalProcessTime time.Duration                  `json:"total_process_time"`
	SuccessRate      float64                        `json:"success_rate"`
	LastJobAt        *time.Time                     `json:"last_job_at,omitempty"`
	ActiveSince      time.Time                      `json:"active_since"`
	Status           string                         `json:"status"`
}

// CleanupJobsResponse represents the response from cleaning up jobs
type CleanupJobsResponse struct {
	DeletedCount int64    `json:"deleted_count"`
	DryRun       bool     `json:"dry_run"`
	Errors       []string `json:"errors,omitempty"`
	Message      string   `json:"message"`
}

// ArchiveJobsResponse represents the response from archiving jobs
type ArchiveJobsResponse struct {
	ArchivedCount int64    `json:"archived_count"`
	DryRun        bool     `json:"dry_run"`
	Errors        []string `json:"errors,omitempty"`
	Message       string   `json:"message"`
}

// PurgeJobsResponse represents the response from purging jobs
type PurgeJobsResponse struct {
	PurgedCount int64    `json:"purged_count"`
	DryRun      bool     `json:"dry_run"`
	Errors      []string `json:"errors,omitempty"`
	Message     string   `json:"message"`
}

// TimeRange represents a time range for queries
type TimeRange struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// ResourceUsage represents resource usage metrics
type ResourceUsage struct {
	CPUUsage    float64 `json:"cpu_usage"`
	MemoryUsage int64   `json:"memory_usage"`
	DiskIO      int64   `json:"disk_io"`
	NetworkIO   int64   `json:"network_io"`
}

// Helper method for UpdateJobRequest
func (r *UpdateJobRequest) getChanges() map[string]interface{} {
	changes := make(map[string]interface{})

	if r.Name != nil {
		changes["name"] = *r.Name
	}
	if r.Description != nil {
		changes["description"] = *r.Description
	}
	if r.Priority != nil {
		changes["priority"] = *r.Priority
	}
	if r.ScheduledAt != nil {
		changes["scheduled_at"] = *r.ScheduledAt
	}
	if r.Tags != nil {
		changes["tags"] = r.Tags
	}
	if r.Context != nil {
		changes["context"] = r.Context
	}

	return changes
}
