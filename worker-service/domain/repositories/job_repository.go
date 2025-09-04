package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// Common repository errors
var (
	ErrNoJobsAvailable = errors.New("no jobs available")
)

// JobRepository defines the contract for job data persistence
// ULTRATHINK: Enterprise repository with job queue management
type JobRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, job *entities.Job) error
	GetByID(ctx context.Context, id entities.JobID) (*entities.Job, error)
	Update(ctx context.Context, job *entities.Job) error
	Delete(ctx context.Context, id entities.JobID) error

	// Batch operations
	CreateBatch(ctx context.Context, jobs []*entities.Job) error
	GetByIDs(ctx context.Context, ids []entities.JobID) ([]*entities.Job, error)
	UpdateBatch(ctx context.Context, jobs []*entities.Job) error

	// Queue operations
	Enqueue(ctx context.Context, queueName string, job *entities.Job) error
	Dequeue(ctx context.Context, queueName string) (*entities.Job, error)
	DequeueMultiple(ctx context.Context, queueName string, count int) ([]*entities.Job, error)
	RequeueJob(ctx context.Context, job *entities.Job) error

	// Job status and filtering
	GetJobsByStatus(ctx context.Context, status entities.JobStatus, limit, offset int) ([]*entities.Job, error)
	GetJobsByType(ctx context.Context, jobType entities.JobType, limit, offset int) ([]*entities.Job, error)
	GetJobsByPriority(ctx context.Context, priority entities.JobPriority, limit, offset int) ([]*entities.Job, error)
	GetJobsByQueue(ctx context.Context, queueName string, limit, offset int) ([]*entities.Job, error)
	GetJobsByWorker(ctx context.Context, workerID string, limit, offset int) ([]*entities.Job, error)

	// Scheduled jobs
	GetScheduledJobs(ctx context.Context, before time.Time) ([]*entities.Job, error)
	GetDelayedJobs(ctx context.Context, before time.Time) ([]*entities.Job, error)
	GetRetryableJobs(ctx context.Context) ([]*entities.Job, error)
	GetTimeoutJobs(ctx context.Context) ([]*entities.Job, error)

	// Job search and filtering
	Search(ctx context.Context, opts JobSearchOptions) (*JobSearchResult, error)
	List(ctx context.Context, opts JobListOptions) (*JobListResult, error)
	Count(ctx context.Context, opts JobCountOptions) (int64, error)

	// Job execution tracking
	MarkJobStarted(ctx context.Context, jobID entities.JobID, workerID string) error
	MarkJobCompleted(ctx context.Context, jobID entities.JobID, result []byte) error
	MarkJobFailed(ctx context.Context, jobID entities.JobID, errorMsg, errorCode string) error
	UpdateJobProgress(ctx context.Context, jobID entities.JobID, progress int) error

	// Retry operations
	GetJobsForRetry(ctx context.Context) ([]*entities.Job, error)
	ScheduleRetry(ctx context.Context, job *entities.Job, retryAt time.Time) error
	IncrementRetryCount(ctx context.Context, jobID entities.JobID) error

	// Dead letter queue operations
	MoveToDeadLetter(ctx context.Context, job *entities.Job, reason string) error
	GetDeadLetterJobs(ctx context.Context, limit, offset int) ([]*entities.Job, error)
	ReprocessFromDeadLetter(ctx context.Context, jobID entities.JobID) error

	// Cleanup operations
	DeleteCompletedJobs(ctx context.Context, olderThan time.Time) (int64, error)
	DeleteFailedJobs(ctx context.Context, olderThan time.Time) (int64, error)
	ArchiveJobs(ctx context.Context, olderThan time.Time) (int64, error)
	PurgeQueue(ctx context.Context, queueName string) (int64, error)

	// Analytics and monitoring
	GetJobStats(ctx context.Context, from, to time.Time) (*JobStats, error)
	GetQueueStats(ctx context.Context, queueName string) (*QueueStats, error)
	GetWorkerStats(ctx context.Context, workerID string) (*WorkerStats, error)
	GetPerformanceMetrics(ctx context.Context, from, to time.Time) (*PerformanceMetrics, error)

	// Lock operations for distributed systems
	AcquireLock(ctx context.Context, jobID entities.JobID, workerID string, ttl time.Duration) (bool, error)
	ReleaseLock(ctx context.Context, jobID entities.JobID, workerID string) error
	RefreshLock(ctx context.Context, jobID entities.JobID, workerID string, ttl time.Duration) error
}

// JobSearchOptions defines options for job search
type JobSearchOptions struct {
	Query       string                 `json:"query"`
	Status      []entities.JobStatus   `json:"status,omitempty"`
	Type        []entities.JobType     `json:"type,omitempty"`
	Priority    []entities.JobPriority `json:"priority,omitempty"`
	QueueNames  []string               `json:"queue_names,omitempty"`
	WorkerIDs   []string               `json:"worker_ids,omitempty"`
	CreatedFrom *time.Time             `json:"created_from,omitempty"`
	CreatedTo   *time.Time             `json:"created_to,omitempty"`
	StartedFrom *time.Time             `json:"started_from,omitempty"`
	StartedTo   *time.Time             `json:"started_to,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	HasErrors   *bool                  `json:"has_errors,omitempty"`
	Limit       int                    `json:"limit"`
	Offset      int                    `json:"offset"`
	SortBy      string                 `json:"sort_by"`
	SortOrder   string                 `json:"sort_order"`
}

// JobSearchResult contains search results
type JobSearchResult struct {
	Jobs       []*entities.Job `json:"jobs"`
	Total      int64           `json:"total"`
	Limit      int             `json:"limit"`
	Offset     int             `json:"offset"`
	HasMore    bool            `json:"has_more"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

// JobListOptions defines options for listing jobs
type JobListOptions struct {
	Status      *entities.JobStatus   `json:"status,omitempty"`
	Type        *entities.JobType     `json:"type,omitempty"`
	Priority    *entities.JobPriority `json:"priority,omitempty"`
	QueueName   string                `json:"queue_name,omitempty"`
	WorkerID    string                `json:"worker_id,omitempty"`
	CreatedFrom *time.Time            `json:"created_from,omitempty"`
	CreatedTo   *time.Time            `json:"created_to,omitempty"`
	Limit       int                   `json:"limit"`
	Offset      int                   `json:"offset"`
	SortBy      string                `json:"sort_by"`
	SortOrder   string                `json:"sort_order"`
}

// JobListResult contains paginated job results
type JobListResult struct {
	Jobs       []*entities.Job `json:"jobs"`
	Total      int64           `json:"total"`
	Limit      int             `json:"limit"`
	Offset     int             `json:"offset"`
	HasMore    bool            `json:"has_more"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

// JobCountOptions defines options for counting jobs
type JobCountOptions struct {
	Status      *entities.JobStatus   `json:"status,omitempty"`
	Type        *entities.JobType     `json:"type,omitempty"`
	Priority    *entities.JobPriority `json:"priority,omitempty"`
	QueueName   string                `json:"queue_name,omitempty"`
	WorkerID    string                `json:"worker_id,omitempty"`
	CreatedFrom *time.Time            `json:"created_from,omitempty"`
	CreatedTo   *time.Time            `json:"created_to,omitempty"`
	HasErrors   *bool                 `json:"has_errors,omitempty"`
}

// JobStats contains job statistics
type JobStats struct {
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

// QueueStats contains queue-specific statistics
type QueueStats struct {
	QueueName         string        `json:"queue_name"`
	TotalJobs         int64         `json:"total_jobs"`
	PendingJobs       int64         `json:"pending_jobs"`
	RunningJobs       int64         `json:"running_jobs"`
	CompletedJobs     int64         `json:"completed_jobs"`
	FailedJobs        int64         `json:"failed_jobs"`
	CancelledJobs     int64         `json:"cancelled_jobs"`
	AvgProcessTime    time.Duration `json:"avg_process_time"`
	AvgWaitTime       time.Duration `json:"avg_wait_time"`
	ThroughputPerHour float64       `json:"throughput_per_hour"`
	ErrorRate         float64       `json:"error_rate"`
	OldestPendingJob  *time.Time    `json:"oldest_pending_job,omitempty"`
}

// WorkerStats contains worker-specific statistics
type WorkerStats struct {
	WorkerID         string                         `json:"worker_id"`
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

// PerformanceMetrics contains system performance metrics
type PerformanceMetrics struct {
	TimeRange         TimeRange           `json:"time_range"`
	TotalJobs         int64               `json:"total_jobs"`
	JobsPerSecond     float64             `json:"jobs_per_second"`
	JobsPerMinute     float64             `json:"jobs_per_minute"`
	JobsPerHour       float64             `json:"jobs_per_hour"`
	AvgProcessTime    time.Duration       `json:"avg_process_time"`
	MedianProcessTime time.Duration       `json:"median_process_time"`
	P95ProcessTime    time.Duration       `json:"p95_process_time"`
	P99ProcessTime    time.Duration       `json:"p99_process_time"`
	SuccessRate       float64             `json:"success_rate"`
	FailureRate       float64             `json:"failure_rate"`
	RetryRate         float64             `json:"retry_rate"`
	QueueUtilization  map[string]float64  `json:"queue_utilization"`
	WorkerUtilization map[string]float64  `json:"worker_utilization"`
	ResourceUsage     SystemResourceUsage `json:"resource_usage"`
}

// TimeRange represents a time range for metrics
type TimeRange struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// SystemResourceUsage contains system resource usage metrics
type SystemResourceUsage struct {
	CPUUsage          float64 `json:"cpu_usage"`
	MemoryUsage       float64 `json:"memory_usage"`
	DiskUsage         float64 `json:"disk_usage"`
	NetworkIO         int64   `json:"network_io"`
	DiskIO            int64   `json:"disk_io"`
	ActiveConnections int     `json:"active_connections"`
}
