package use_cases

import (
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// Schedule Use Case Request DTOs

// CreateScheduleRequest represents a request to create a new schedule
type CreateScheduleRequest struct {
	Name           string                `json:"name" validate:"required,min=1,max=255"`
	Description    string                `json:"description" validate:"max=1000"`
	Type           entities.ScheduleType `json:"type" validate:"required"`
	JobType        entities.JobType      `json:"job_type" validate:"required"`
	CronExpression string                `json:"cron_expression"`
	Interval       time.Duration         `json:"interval"`
	StartTime      *time.Time            `json:"start_time"`
	EndTime        *time.Time            `json:"end_time"`
	MaxRuns        int                   `json:"max_runs" validate:"min=0"`
	JobTemplate    *ScheduleJobTemplate  `json:"job_template" validate:"required"`
	MaxFailures    int                   `json:"max_failures" validate:"min=1,max=10"`
	CreatedBy      string                `json:"created_by" validate:"required,min=1,max=100"`
}

// ScheduleJobTemplate represents a job template within a schedule
type ScheduleJobTemplate struct {
	Name        string                 `json:"name" validate:"required,min=1,max=255"`
	Description string                 `json:"description" validate:"max=1000"`
	Payload     []byte                 `json:"payload" validate:"required"`
	Priority    entities.JobPriority   `json:"priority" validate:"required,min=1,max=5"`
	MaxRetries  int                    `json:"max_retries" validate:"min=0,max=10"`
	RetryDelay  time.Duration          `json:"retry_delay" validate:"min=0"`
	Timeout     time.Duration          `json:"timeout" validate:"required,min=1s"`
	QueueName   string                 `json:"queue_name" validate:"required,min=1,max=100"`
	Tags        []string               `json:"tags"`
	Context     map[string]interface{} `json:"context"`
}

// GetScheduleRequest represents a request to get a schedule
type GetScheduleRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
}

// UpdateScheduleRequest represents a request to update a schedule
type UpdateScheduleRequest struct {
	ScheduleID     entities.ScheduleID  `json:"schedule_id" validate:"required"`
	Name           *string              `json:"name" validate:"omitempty,min=1,max=255"`
	Description    *string              `json:"description" validate:"omitempty,max=1000"`
	CronExpression *string              `json:"cron_expression"`
	Interval       *time.Duration       `json:"interval"`
	StartTime      *time.Time           `json:"start_time"`
	EndTime        *time.Time           `json:"end_time"`
	MaxRuns        *int                 `json:"max_runs" validate:"omitempty,min=0"`
	MaxFailures    *int                 `json:"max_failures" validate:"omitempty,min=1,max=10"`
	JobTemplate    *ScheduleJobTemplate `json:"job_template"`
	UpdatedBy      string               `json:"updated_by" validate:"required,min=1,max=100"`
}

// DeleteScheduleRequest represents a request to delete a schedule
type DeleteScheduleRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	DeletedBy  string              `json:"deleted_by" validate:"required,min=1,max=100"`
	Reason     string              `json:"reason" validate:"max=500"`
}

// ActivateScheduleRequest represents a request to activate a schedule
type ActivateScheduleRequest struct {
	ScheduleID  entities.ScheduleID `json:"schedule_id" validate:"required"`
	ActivatedBy string              `json:"activated_by" validate:"required,min=1,max=100"`
}

// DeactivateScheduleRequest represents a request to deactivate a schedule
type DeactivateScheduleRequest struct {
	ScheduleID    entities.ScheduleID `json:"schedule_id" validate:"required"`
	DeactivatedBy string              `json:"deactivated_by" validate:"required,min=1,max=100"`
	Reason        string              `json:"reason" validate:"max=500"`
}

// PauseScheduleRequest represents a request to pause a schedule
type PauseScheduleRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	PausedBy   string              `json:"paused_by" validate:"required,min=1,max=100"`
	Reason     string              `json:"reason" validate:"max=500"`
}

// ResumeScheduleRequest represents a request to resume a schedule
type ResumeScheduleRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	ResumedBy  string              `json:"resumed_by" validate:"required,min=1,max=100"`
}

// GetRunnableSchedulesRequest represents a request to get runnable schedules
type GetRunnableSchedulesRequest struct {
	Limit int `json:"limit" validate:"min=1,max=1000"`
}

// ExecuteScheduleRequest represents a request to execute a schedule
type ExecuteScheduleRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	ExecutedBy string              `json:"executed_by" validate:"required,min=1,max=100"`
	Force      bool                `json:"force"` // Force execution even if not runnable
}

// RecordScheduleExecutionRequest represents a request to record schedule execution
type RecordScheduleExecutionRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	JobID      entities.JobID      `json:"job_id" validate:"required"`
	Success    bool                `json:"success"`
	Duration   time.Duration       `json:"duration"`
	Error      string              `json:"error"`
}

// ListSchedulesRequest represents a request to list schedules
type ListSchedulesRequest struct {
	Status      *entities.ScheduleStatus `json:"status"`
	Type        *entities.ScheduleType   `json:"type"`
	JobType     *entities.JobType        `json:"job_type"`
	CreatedFrom *time.Time               `json:"created_from"`
	CreatedTo   *time.Time               `json:"created_to"`
	Active      *bool                    `json:"active"`
	Runnable    *bool                    `json:"runnable"`
	Limit       int                      `json:"limit" validate:"min=1,max=1000"`
	Offset      int                      `json:"offset" validate:"min=0"`
	SortBy      string                   `json:"sort_by"`
	SortOrder   string                   `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// SearchSchedulesRequest represents a request to search schedules
type SearchSchedulesRequest struct {
	Query       string                    `json:"query" validate:"required,min=1,max=255"`
	Status      []entities.ScheduleStatus `json:"status"`
	Type        []entities.ScheduleType   `json:"type"`
	JobTypes    []entities.JobType        `json:"job_types"`
	CreatedFrom *time.Time                `json:"created_from"`
	CreatedTo   *time.Time                `json:"created_to"`
	LastRunFrom *time.Time                `json:"last_run_from"`
	LastRunTo   *time.Time                `json:"last_run_to"`
	NextRunFrom *time.Time                `json:"next_run_from"`
	NextRunTo   *time.Time                `json:"next_run_to"`
	HasErrors   *bool                     `json:"has_errors"`
	Limit       int                       `json:"limit" validate:"min=1,max=1000"`
	Offset      int                       `json:"offset" validate:"min=0"`
	SortBy      string                    `json:"sort_by"`
	SortOrder   string                    `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// GetSchedulesByTypeRequest represents a request to get schedules by type
type GetSchedulesByTypeRequest struct {
	Type   entities.ScheduleType `json:"type" validate:"required"`
	Limit  int                   `json:"limit" validate:"min=1,max=1000"`
	Offset int                   `json:"offset" validate:"min=0"`
}

// GetSchedulesByJobTypeRequest represents a request to get schedules by job type
type GetSchedulesByJobTypeRequest struct {
	JobType entities.JobType `json:"job_type" validate:"required"`
	Limit   int              `json:"limit" validate:"min=1,max=1000"`
	Offset  int              `json:"offset" validate:"min=0"`
}

// GetScheduleStatsRequest represents a request to get schedule statistics
type GetScheduleStatsRequest struct {
	From    time.Time              `json:"from" validate:"required"`
	To      time.Time              `json:"to" validate:"required"`
	Type    *entities.ScheduleType `json:"type"`
	JobType *entities.JobType      `json:"job_type"`
}

// GetScheduleHistoryRequest represents a request to get schedule history
type GetScheduleHistoryRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	Limit      int                 `json:"limit" validate:"min=1,max=1000"`
	Offset     int                 `json:"offset" validate:"min=0"`
}

// GetSchedulePerformanceRequest represents a request to get schedule performance
type GetSchedulePerformanceRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	From       time.Time           `json:"from" validate:"required"`
	To         time.Time           `json:"to" validate:"required"`
}

// CleanupExpiredSchedulesRequest represents a request to cleanup expired schedules
type CleanupExpiredSchedulesRequest struct {
	DryRun bool `json:"dry_run"`
	Limit  int  `json:"limit" validate:"min=1,max=10000"`
}

// UpdateStaleSchedulesRequest represents a request to update stale schedules
type UpdateStaleSchedulesRequest struct {
	StaleDuration time.Duration `json:"stale_duration" validate:"required,min=1h"`
	DryRun        bool          `json:"dry_run"`
	Limit         int           `json:"limit" validate:"min=1,max=10000"`
}

// ValidateScheduleRequest represents a request to validate a schedule
type ValidateScheduleRequest struct {
	Name           string                `json:"name" validate:"required,min=1,max=255"`
	Type           entities.ScheduleType `json:"type" validate:"required"`
	JobType        entities.JobType      `json:"job_type" validate:"required"`
	CronExpression string                `json:"cron_expression"`
	Interval       time.Duration         `json:"interval"`
	StartTime      *time.Time            `json:"start_time"`
	EndTime        *time.Time            `json:"end_time"`
	MaxRuns        int                   `json:"max_runs" validate:"min=0"`
	JobTemplate    *ScheduleJobTemplate  `json:"job_template" validate:"required"`
	MaxFailures    int                   `json:"max_failures" validate:"min=1,max=10"`
}

// TestScheduleExecutionRequest represents a request to test schedule execution
type TestScheduleExecutionRequest struct {
	ScheduleID entities.ScheduleID `json:"schedule_id" validate:"required"`
	DryRun     bool                `json:"dry_run"`
}

// Schedule Use Case Response DTOs

// CreateScheduleResponse represents the response from creating a schedule
type CreateScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
}

// GetScheduleResponse represents the response from getting a schedule
type GetScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
}

// UpdateScheduleResponse represents the response from updating a schedule
type UpdateScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
}

// DeleteScheduleResponse represents the response from deleting a schedule
type DeleteScheduleResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ActivateScheduleResponse represents the response from activating a schedule
type ActivateScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
	Success  bool               `json:"success"`
	Message  string             `json:"message"`
}

// DeactivateScheduleResponse represents the response from deactivating a schedule
type DeactivateScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
	Success  bool               `json:"success"`
	Message  string             `json:"message"`
}

// PauseScheduleResponse represents the response from pausing a schedule
type PauseScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
	Success  bool               `json:"success"`
	Message  string             `json:"message"`
}

// ResumeScheduleResponse represents the response from resuming a schedule
type ResumeScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
	Success  bool               `json:"success"`
	Message  string             `json:"message"`
}

// GetRunnableSchedulesResponse represents the response from getting runnable schedules
type GetRunnableSchedulesResponse struct {
	Schedules []*entities.Schedule `json:"schedules"`
	Count     int                  `json:"count"`
	Timestamp time.Time            `json:"timestamp"`
}

// ExecuteScheduleResponse represents the response from executing a schedule
type ExecuteScheduleResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
	Job      *entities.Job      `json:"job"`
	Success  bool               `json:"success"`
	Message  string             `json:"message"`
}

// RecordScheduleExecutionResponse represents the response from recording schedule execution
type RecordScheduleExecutionResponse struct {
	Schedule *entities.Schedule `json:"schedule"`
	Success  bool               `json:"success"`
	Message  string             `json:"message"`
}

// ListSchedulesResponse represents the response from listing schedules
type ListSchedulesResponse struct {
	Schedules  []*entities.Schedule `json:"schedules"`
	Total      int64                `json:"total"`
	Limit      int                  `json:"limit"`
	Offset     int                  `json:"offset"`
	HasMore    bool                 `json:"has_more"`
	NextCursor string               `json:"next_cursor,omitempty"`
}

// SearchSchedulesResponse represents the response from searching schedules
type SearchSchedulesResponse struct {
	Schedules  []*entities.Schedule `json:"schedules"`
	Total      int64                `json:"total"`
	Limit      int                  `json:"limit"`
	Offset     int                  `json:"offset"`
	HasMore    bool                 `json:"has_more"`
	NextCursor string               `json:"next_cursor,omitempty"`
	Query      string               `json:"query"`
}

// GetSchedulesByTypeResponse represents the response from getting schedules by type
type GetSchedulesByTypeResponse struct {
	Type      entities.ScheduleType `json:"type"`
	Schedules []*entities.Schedule  `json:"schedules"`
	Total     int64                 `json:"total"`
	HasMore   bool                  `json:"has_more"`
}

// GetSchedulesByJobTypeResponse represents the response from getting schedules by job type
type GetSchedulesByJobTypeResponse struct {
	JobType   entities.JobType     `json:"job_type"`
	Schedules []*entities.Schedule `json:"schedules"`
	Total     int64                `json:"total"`
	HasMore   bool                 `json:"has_more"`
}

// GetScheduleStatsResponse represents the response from getting schedule statistics
type GetScheduleStatsResponse struct {
	TimeRange            TimeRange                         `json:"time_range"`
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

// GetScheduleHistoryResponse represents the response from getting schedule history
type GetScheduleHistoryResponse struct {
	ScheduleID entities.ScheduleID     `json:"schedule_id"`
	History    []*ScheduleHistoryEntry `json:"history"`
	Total      int64                   `json:"total"`
	HasMore    bool                    `json:"has_more"`
}

// ScheduleHistoryEntry represents a single entry in schedule history
type ScheduleHistoryEntry struct {
	ID          string                 `json:"id"`
	Timestamp   time.Time              `json:"timestamp"`
	Event       string                 `json:"event"` // "executed", "failed", "paused", "resumed", etc.
	JobID       *entities.JobID        `json:"job_id,omitempty"`
	Success     bool                   `json:"success"`
	Duration    time.Duration          `json:"duration"`
	Message     string                 `json:"message,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
	TriggeredBy string                 `json:"triggered_by,omitempty"`
}

// GetSchedulePerformanceResponse represents the response from getting schedule performance
type GetSchedulePerformanceResponse struct {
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

// CleanupExpiredSchedulesResponse represents the response from cleaning up expired schedules
type CleanupExpiredSchedulesResponse struct {
	DeletedCount int64    `json:"deleted_count"`
	DryRun       bool     `json:"dry_run"`
	Errors       []string `json:"errors,omitempty"`
	Message      string   `json:"message"`
}

// UpdateStaleSchedulesResponse represents the response from updating stale schedules
type UpdateStaleSchedulesResponse struct {
	UpdatedCount int64    `json:"updated_count"`
	DryRun       bool     `json:"dry_run"`
	Errors       []string `json:"errors,omitempty"`
	Message      string   `json:"message"`
}

// ValidateScheduleResponse represents the response from validating a schedule
type ValidateScheduleResponse struct {
	Valid    bool                `json:"valid"`
	Errors   []ValidationError   `json:"errors,omitempty"`
	Warnings []ValidationWarning `json:"warnings,omitempty"`
	Message  string              `json:"message"`
}

// TestScheduleExecutionResponse represents the response from testing schedule execution
type TestScheduleExecutionResponse struct {
	ScheduleID       entities.ScheduleID  `json:"schedule_id"`
	CanExecute       bool                 `json:"can_execute"`
	NextExecution    *time.Time           `json:"next_execution,omitempty"`
	ExecutionPlan    ExecutionPlan        `json:"execution_plan"`
	ValidationIssues []ValidationError    `json:"validation_issues,omitempty"`
	DryRun           bool                 `json:"dry_run"`
	TestResults      *TestExecutionResult `json:"test_results,omitempty"`
}

// ExecutionPlan represents the planned execution details
type ExecutionPlan struct {
	ScheduleID           entities.ScheduleID  `json:"schedule_id"`
	NextRun              *time.Time           `json:"next_run,omitempty"`
	EstimatedRuntime     time.Duration        `json:"estimated_runtime"`
	QueueName            string               `json:"queue_name"`
	Priority             entities.JobPriority `json:"priority"`
	ResourceRequirements ResourceRequirements `json:"resource_requirements"`
	Dependencies         []string             `json:"dependencies,omitempty"`
}

// ResourceRequirements represents the resource requirements for execution
type ResourceRequirements struct {
	CPU     float64 `json:"cpu"`     // CPU cores
	Memory  int64   `json:"memory"`  // Memory in bytes
	Disk    int64   `json:"disk"`    // Disk space in bytes
	Network int64   `json:"network"` // Network bandwidth in bytes/sec
}

// TestExecutionResult represents the result of a test execution
type TestExecutionResult struct {
	Success          bool                `json:"success"`
	Duration         time.Duration       `json:"duration"`
	CreatedJob       *entities.Job       `json:"created_job,omitempty"`
	ValidationErrors []ValidationError   `json:"validation_errors,omitempty"`
	Warnings         []ValidationWarning `json:"warnings,omitempty"`
	SimulatedResult  interface{}         `json:"simulated_result,omitempty"`
}

// Helper method for UpdateScheduleRequest
func (r *UpdateScheduleRequest) getChanges() map[string]interface{} {
	changes := make(map[string]interface{})

	if r.Name != nil {
		changes["name"] = *r.Name
	}
	if r.Description != nil {
		changes["description"] = *r.Description
	}
	if r.CronExpression != nil {
		changes["cron_expression"] = *r.CronExpression
	}
	if r.Interval != nil {
		changes["interval"] = *r.Interval
	}
	if r.StartTime != nil {
		changes["start_time"] = *r.StartTime
	}
	if r.EndTime != nil {
		changes["end_time"] = *r.EndTime
	}
	if r.MaxRuns != nil {
		changes["max_runs"] = *r.MaxRuns
	}
	if r.MaxFailures != nil {
		changes["max_failures"] = *r.MaxFailures
	}
	if r.JobTemplate != nil {
		changes["job_template"] = r.JobTemplate
	}

	return changes
}
