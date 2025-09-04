package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// ScheduleRepository defines the contract for schedule data persistence
// ULTRATHINK: Enterprise repository with cron and scheduling management
type ScheduleRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, schedule *entities.Schedule) error
	GetByID(ctx context.Context, id entities.ScheduleID) (*entities.Schedule, error)
	Update(ctx context.Context, schedule *entities.Schedule) error
	Delete(ctx context.Context, id entities.ScheduleID) error

	// Batch operations
	CreateBatch(ctx context.Context, schedules []*entities.Schedule) error
	GetByIDs(ctx context.Context, ids []entities.ScheduleID) ([]*entities.Schedule, error)
	UpdateBatch(ctx context.Context, schedules []*entities.Schedule) error

	// Schedule querying
	GetByName(ctx context.Context, name string) (*entities.Schedule, error)
	GetByJobType(ctx context.Context, jobType entities.JobType) ([]*entities.Schedule, error)
	GetByStatus(ctx context.Context, status entities.ScheduleStatus) ([]*entities.Schedule, error)
	GetByType(ctx context.Context, scheduleType entities.ScheduleType) ([]*entities.Schedule, error)

	// Active schedule management
	GetActiveSchedules(ctx context.Context) ([]*entities.Schedule, error)
	GetRunnableSchedules(ctx context.Context) ([]*entities.Schedule, error)
	GetSchedulesDueForExecution(ctx context.Context, before time.Time) ([]*entities.Schedule, error)
	GetExpiredSchedules(ctx context.Context) ([]*entities.Schedule, error)

	// Schedule execution tracking
	RecordExecution(ctx context.Context, scheduleID entities.ScheduleID, success bool, jobID entities.JobID) error
	UpdateNextRunTime(ctx context.Context, scheduleID entities.ScheduleID, nextRun time.Time) error
	UpdateExecutionStats(ctx context.Context, scheduleID entities.ScheduleID, stats ScheduleExecutionStats) error

	// Schedule lifecycle management
	ActivateSchedule(ctx context.Context, scheduleID entities.ScheduleID) error
	DeactivateSchedule(ctx context.Context, scheduleID entities.ScheduleID) error
	PauseSchedule(ctx context.Context, scheduleID entities.ScheduleID) error
	ResumeSchedule(ctx context.Context, scheduleID entities.ScheduleID) error

	// Error handling
	RecordScheduleError(ctx context.Context, scheduleID entities.ScheduleID, errorMsg string) error
	GetErrorSchedules(ctx context.Context) ([]*entities.Schedule, error)
	ResetScheduleErrors(ctx context.Context, scheduleID entities.ScheduleID) error

	// Search and filtering
	Search(ctx context.Context, opts ScheduleSearchOptions) (*ScheduleSearchResult, error)
	List(ctx context.Context, opts ScheduleListOptions) (*ScheduleListResult, error)
	Count(ctx context.Context, opts ScheduleCountOptions) (int64, error)

	// Maintenance operations
	CleanupCompletedSchedules(ctx context.Context, olderThan time.Time) (int64, error)
	CleanupExpiredSchedules(ctx context.Context) (int64, error)
	UpdateStaleSchedules(ctx context.Context, staleDuration time.Duration) (int64, error)

	// Analytics and reporting
	GetScheduleStats(ctx context.Context, from, to time.Time) (*ScheduleStats, error)
	GetScheduleHistory(ctx context.Context, scheduleID entities.ScheduleID, limit int) ([]*ScheduleExecution, error)
	GetSchedulePerformance(ctx context.Context, scheduleID entities.ScheduleID, from, to time.Time) (*SchedulePerformance, error)

	// Dependency management
	GetSchedulesByDependency(ctx context.Context, dependentScheduleID entities.ScheduleID) ([]*entities.Schedule, error)
	AddScheduleDependency(ctx context.Context, scheduleID, dependsOnScheduleID entities.ScheduleID) error
	RemoveScheduleDependency(ctx context.Context, scheduleID, dependsOnScheduleID entities.ScheduleID) error

	// Lock operations for distributed scheduling
	AcquireScheduleLock(ctx context.Context, scheduleID entities.ScheduleID, schedulerID string, ttl time.Duration) (bool, error)
	ReleaseScheduleLock(ctx context.Context, scheduleID entities.ScheduleID, schedulerID string) error
	RefreshScheduleLock(ctx context.Context, scheduleID entities.ScheduleID, schedulerID string, ttl time.Duration) error
}

// ScheduleExecutionStats contains execution statistics for a schedule
type ScheduleExecutionStats struct {
	RunCount         int           `json:"run_count"`
	SuccessCount     int           `json:"success_count"`
	FailureCount     int           `json:"failure_count"`
	ConsecutiveFails int           `json:"consecutive_fails"`
	LastRun          *time.Time    `json:"last_run,omitempty"`
	LastSuccess      *time.Time    `json:"last_success,omitempty"`
	LastFailure      *time.Time    `json:"last_failure,omitempty"`
	AverageRunTime   time.Duration `json:"average_run_time"`
	TotalRunTime     time.Duration `json:"total_run_time"`
}

// ScheduleSearchOptions defines options for schedule search
type ScheduleSearchOptions struct {
	Query       string                    `json:"query"`
	Status      []entities.ScheduleStatus `json:"status,omitempty"`
	Type        []entities.ScheduleType   `json:"type,omitempty"`
	JobTypes    []entities.JobType        `json:"job_types,omitempty"`
	CreatedFrom *time.Time                `json:"created_from,omitempty"`
	CreatedTo   *time.Time                `json:"created_to,omitempty"`
	LastRunFrom *time.Time                `json:"last_run_from,omitempty"`
	LastRunTo   *time.Time                `json:"last_run_to,omitempty"`
	NextRunFrom *time.Time                `json:"next_run_from,omitempty"`
	NextRunTo   *time.Time                `json:"next_run_to,omitempty"`
	HasErrors   *bool                     `json:"has_errors,omitempty"`
	Limit       int                       `json:"limit"`
	Offset      int                       `json:"offset"`
	SortBy      string                    `json:"sort_by"`
	SortOrder   string                    `json:"sort_order"`
}

// ScheduleSearchResult contains search results
type ScheduleSearchResult struct {
	Schedules  []*entities.Schedule `json:"schedules"`
	Total      int64                `json:"total"`
	Limit      int                  `json:"limit"`
	Offset     int                  `json:"offset"`
	HasMore    bool                 `json:"has_more"`
	NextCursor string               `json:"next_cursor,omitempty"`
}

// ScheduleListOptions defines options for listing schedules
type ScheduleListOptions struct {
	Status      *entities.ScheduleStatus `json:"status,omitempty"`
	Type        *entities.ScheduleType   `json:"type,omitempty"`
	JobType     *entities.JobType        `json:"job_type,omitempty"`
	CreatedFrom *time.Time               `json:"created_from,omitempty"`
	CreatedTo   *time.Time               `json:"created_to,omitempty"`
	Active      *bool                    `json:"active,omitempty"`
	Runnable    *bool                    `json:"runnable,omitempty"`
	Limit       int                      `json:"limit"`
	Offset      int                      `json:"offset"`
	SortBy      string                   `json:"sort_by"`
	SortOrder   string                   `json:"sort_order"`
}

// ScheduleListResult contains paginated schedule results
type ScheduleListResult struct {
	Schedules  []*entities.Schedule `json:"schedules"`
	Total      int64                `json:"total"`
	Limit      int                  `json:"limit"`
	Offset     int                  `json:"offset"`
	HasMore    bool                 `json:"has_more"`
	NextCursor string               `json:"next_cursor,omitempty"`
}

// ScheduleCountOptions defines options for counting schedules
type ScheduleCountOptions struct {
	Status      *entities.ScheduleStatus `json:"status,omitempty"`
	Type        *entities.ScheduleType   `json:"type,omitempty"`
	JobType     *entities.JobType        `json:"job_type,omitempty"`
	CreatedFrom *time.Time               `json:"created_from,omitempty"`
	CreatedTo   *time.Time               `json:"created_to,omitempty"`
	Active      *bool                    `json:"active,omitempty"`
	HasErrors   *bool                    `json:"has_errors,omitempty"`
}

// ScheduleStats contains schedule statistics
type ScheduleStats struct {
	TotalSchedules       int64                             `json:"total_schedules"`
	SchedulesByStatus    map[entities.ScheduleStatus]int64 `json:"schedules_by_status"`
	SchedulesByType      map[entities.ScheduleType]int64   `json:"schedules_by_type"`
	SchedulesByJobType   map[entities.JobType]int64        `json:"schedules_by_job_type"`
	ActiveSchedules      int64                             `json:"active_schedules"`
	InactiveSchedules    int64                             `json:"inactive_schedules"`
	PausedSchedules      int64                             `json:"paused_schedules"`
	ErrorSchedules       int64                             `json:"error_schedules"`
	CompletedSchedules   int64                             `json:"completed_schedules"`
	ExpiredSchedules     int64                             `json:"expired_schedules"`
	TotalExecutions      int64                             `json:"total_executions"`
	SuccessfulExecutions int64                             `json:"successful_executions"`
	FailedExecutions     int64                             `json:"failed_executions"`
	AverageSuccessRate   float64                           `json:"average_success_rate"`
	AverageExecutionTime time.Duration                     `json:"average_execution_time"`
	CreatedToday         int64                             `json:"created_today"`
	ExecutedToday        int64                             `json:"executed_today"`
	NextHourExecutions   int64                             `json:"next_hour_executions"`
}

// ScheduleExecution represents a single execution record
type ScheduleExecution struct {
	ID            string              `json:"id"`
	ScheduleID    entities.ScheduleID `json:"schedule_id"`
	JobID         entities.JobID      `json:"job_id"`
	ExecutedAt    time.Time           `json:"executed_at"`
	CompletedAt   *time.Time          `json:"completed_at,omitempty"`
	Success       bool                `json:"success"`
	Duration      time.Duration       `json:"duration"`
	ErrorMessage  string              `json:"error_message,omitempty"`
	JobStatus     entities.JobStatus  `json:"job_status"`
	AttemptNumber int                 `json:"attempt_number"`
	SchedulerID   string              `json:"scheduler_id"`
}

// SchedulePerformance contains performance metrics for a schedule
type SchedulePerformance struct {
	ScheduleID           entities.ScheduleID  `json:"schedule_id"`
	TimeRange            TimeRange            `json:"time_range"`
	TotalExecutions      int64                `json:"total_executions"`
	SuccessfulExecutions int64                `json:"successful_executions"`
	FailedExecutions     int64                `json:"failed_executions"`
	SuccessRate          float64              `json:"success_rate"`
	FailureRate          float64              `json:"failure_rate"`
	AverageExecutionTime time.Duration        `json:"average_execution_time"`
	MedianExecutionTime  time.Duration        `json:"median_execution_time"`
	MinExecutionTime     time.Duration        `json:"min_execution_time"`
	MaxExecutionTime     time.Duration        `json:"max_execution_time"`
	ExecutionTrend       []ExecutionDataPoint `json:"execution_trend"`
	ReliabilityScore     float64              `json:"reliability_score"`
	PerformanceScore     float64              `json:"performance_score"`
	LastFailureReason    string               `json:"last_failure_reason,omitempty"`
	ConsecutiveFailures  int                  `json:"consecutive_failures"`
	ConsecutiveSuccesses int                  `json:"consecutive_successes"`
}

// ExecutionDataPoint represents a single data point in execution trends
type ExecutionDataPoint struct {
	Timestamp   time.Time     `json:"timestamp"`
	Duration    time.Duration `json:"duration"`
	Success     bool          `json:"success"`
	JobsCreated int           `json:"jobs_created"`
}

// ScheduleDependency represents a dependency between schedules
type ScheduleDependency struct {
	ID                  string              `json:"id"`
	ScheduleID          entities.ScheduleID `json:"schedule_id"`
	DependsOnScheduleID entities.ScheduleID `json:"depends_on_schedule_id"`
	DependencyType      string              `json:"dependency_type"` // "success", "completion", "start"
	CreatedAt           time.Time           `json:"created_at"`
	CreatedBy           string              `json:"created_by"`
}

// ScheduleAlert represents an alert configuration for a schedule
type ScheduleAlert struct {
	ID                  string              `json:"id"`
	ScheduleID          entities.ScheduleID `json:"schedule_id"`
	AlertType           string              `json:"alert_type"` // "failure", "missed", "duration"
	Threshold           time.Duration       `json:"threshold,omitempty"`
	ConsecutiveFailures int                 `json:"consecutive_failures,omitempty"`
	Enabled             bool                `json:"enabled"`
	Recipients          []string            `json:"recipients"`
	LastTriggered       *time.Time          `json:"last_triggered,omitempty"`
	CreatedAt           time.Time           `json:"created_at"`
	UpdatedAt           time.Time           `json:"updated_at"`
}

// ScheduleLock represents a lock on a schedule for distributed scheduling
type ScheduleLock struct {
	ScheduleID   entities.ScheduleID `json:"schedule_id"`
	SchedulerID  string              `json:"scheduler_id"`
	AcquiredAt   time.Time           `json:"acquired_at"`
	ExpiresAt    time.Time           `json:"expires_at"`
	RefreshCount int                 `json:"refresh_count"`
}

// ScheduleMaintenanceInfo contains information about schedule maintenance
type ScheduleMaintenanceInfo struct {
	ScheduleID      entities.ScheduleID `json:"schedule_id"`
	LastMaintenance time.Time           `json:"last_maintenance"`
	NextMaintenance time.Time           `json:"next_maintenance"`
	MaintenanceType string              `json:"maintenance_type"`
	Status          string              `json:"status"`
	Notes           string              `json:"notes,omitempty"`
}
