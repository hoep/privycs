package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// QueueRepository defines the contract for queue data persistence
// ULTRATHINK: Enterprise repository with advanced queue management
type QueueRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, queue *entities.Queue) error
	GetByID(ctx context.Context, id entities.QueueID) (*entities.Queue, error)
	GetByName(ctx context.Context, name string) (*entities.Queue, error)
	Update(ctx context.Context, queue *entities.Queue) error
	Delete(ctx context.Context, id entities.QueueID) error

	// Batch operations
	CreateBatch(ctx context.Context, queues []*entities.Queue) error
	GetByIDs(ctx context.Context, ids []entities.QueueID) ([]*entities.Queue, error)
	UpdateBatch(ctx context.Context, queues []*entities.Queue) error

	// Queue listing and filtering
	List(ctx context.Context, opts QueueListOptions) (*QueueListResult, error)
	GetActiveQueues(ctx context.Context) ([]*entities.Queue, error)
	GetQueuesByStatus(ctx context.Context, status entities.QueueStatus) ([]*entities.Queue, error)
	GetQueuesByType(ctx context.Context, queueType entities.QueueType) ([]*entities.Queue, error)

	// Queue state management
	UpdateQueueStatus(ctx context.Context, queueID entities.QueueID, status entities.QueueStatus) error
	UpdateJobCounts(ctx context.Context, queueID entities.QueueID, pending, running, completed, failed, cancelled int64) error
	UpdateWorkerCount(ctx context.Context, queueID entities.QueueID, activeWorkers int) error
	UpdateMetrics(ctx context.Context, queueID entities.QueueID, metrics QueueMetricsUpdate) error

	// Health and monitoring
	UpdateHealthStatus(ctx context.Context, queueID entities.QueueID, status string) error
	GetUnhealthyQueues(ctx context.Context, threshold time.Duration) ([]*entities.Queue, error)
	RecordHealthCheck(ctx context.Context, queueID entities.QueueID, status string, timestamp time.Time) error

	// Capacity and utilization
	GetQueueUtilization(ctx context.Context, queueID entities.QueueID) (*QueueUtilizationMetrics, error)
	GetOverloadedQueues(ctx context.Context, thresholdPercent float64) ([]*entities.Queue, error)
	GetUnderutilizedQueues(ctx context.Context, thresholdPercent float64) ([]*entities.Queue, error)

	// Queue statistics and analytics
	GetQueueStats(ctx context.Context, queueID entities.QueueID, from, to time.Time) (*QueueStatistics, error)
	GetAllQueuesStats(ctx context.Context, from, to time.Time) ([]*QueueStatistics, error)
	GetQueuePerformanceMetrics(ctx context.Context, queueID entities.QueueID, from, to time.Time) (*QueuePerformanceMetrics, error)
	GetQueueTrends(ctx context.Context, queueID entities.QueueID, from, to time.Time, interval time.Duration) ([]*QueueTrendPoint, error)

	// Alert and threshold management
	CheckAlertThresholds(ctx context.Context, queueID entities.QueueID) (map[string]bool, error)
	UpdateAlertThresholds(ctx context.Context, queueID entities.QueueID, thresholds entities.AlertThresholds) error
	GetQueuesExceedingThresholds(ctx context.Context) ([]*QueueAlert, error)
	RecordAlert(ctx context.Context, alert *QueueAlert) error

	// Maintenance operations
	SetMaintenanceWindow(ctx context.Context, queueID entities.QueueID, window *entities.TimeWindow) error
	GetQueuesInMaintenance(ctx context.Context) ([]*entities.Queue, error)
	StartQueueMaintenance(ctx context.Context, queueID entities.QueueID) error
	EndQueueMaintenance(ctx context.Context, queueID entities.QueueID) error

	// Dead letter queue management
	SetDeadLetterQueue(ctx context.Context, queueID, dlqID entities.QueueID) error
	GetDeadLetterQueues(ctx context.Context) ([]*entities.Queue, error)
	GetQueueDeadLetterStats(ctx context.Context, queueID entities.QueueID) (*DeadLetterStats, error)

	// Configuration management
	UpdateConfiguration(ctx context.Context, queueID entities.QueueID, config QueueConfiguration) error
	GetQueueConfiguration(ctx context.Context, queueID entities.QueueID) (*QueueConfiguration, error)
	ValidateConfiguration(ctx context.Context, config QueueConfiguration) error

	// Cleanup and archival
	ArchiveOldQueues(ctx context.Context, inactiveDuration time.Duration) (int64, error)
	CleanupEmptyQueues(ctx context.Context) (int64, error)
	PurgeQueueHistory(ctx context.Context, queueID entities.QueueID, olderThan time.Time) (int64, error)

	// Lock operations for distributed queue management
	AcquireQueueLock(ctx context.Context, queueID entities.QueueID, managerID string, ttl time.Duration) (bool, error)
	ReleaseQueueLock(ctx context.Context, queueID entities.QueueID, managerID string) error
	RefreshQueueLock(ctx context.Context, queueID entities.QueueID, managerID string, ttl time.Duration) error

	// Search and advanced querying
	Search(ctx context.Context, opts QueueSearchOptions) (*QueueSearchResult, error)
	Count(ctx context.Context, opts QueueCountOptions) (int64, error)

	// Monitoring and observability
	GetQueueEvents(ctx context.Context, queueID entities.QueueID, from, to time.Time) ([]*QueueEvent, error)
	RecordQueueEvent(ctx context.Context, event *QueueEvent) error
	GetQueueAuditLog(ctx context.Context, queueID entities.QueueID, limit int) ([]*QueueAuditEntry, error)
}

// QueueListOptions defines options for listing queues
type QueueListOptions struct {
	Status      *entities.QueueStatus `json:"status,omitempty"`
	Type        *entities.QueueType   `json:"type,omitempty"`
	CreatedFrom *time.Time            `json:"created_from,omitempty"`
	CreatedTo   *time.Time            `json:"created_to,omitempty"`
	Active      *bool                 `json:"active,omitempty"`
	Healthy     *bool                 `json:"healthy,omitempty"`
	Limit       int                   `json:"limit"`
	Offset      int                   `json:"offset"`
	SortBy      string                `json:"sort_by"`
	SortOrder   string                `json:"sort_order"`
}

// QueueListResult contains paginated queue results
type QueueListResult struct {
	Queues     []*entities.Queue `json:"queues"`
	Total      int64             `json:"total"`
	Limit      int               `json:"limit"`
	Offset     int               `json:"offset"`
	HasMore    bool              `json:"has_more"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

// QueueSearchOptions defines options for queue search
type QueueSearchOptions struct {
	Query       string                 `json:"query"`
	Status      []entities.QueueStatus `json:"status,omitempty"`
	Type        []entities.QueueType   `json:"type,omitempty"`
	CreatedFrom *time.Time             `json:"created_from,omitempty"`
	CreatedTo   *time.Time             `json:"created_to,omitempty"`
	MinSize     *int                   `json:"min_size,omitempty"`
	MaxSize     *int                   `json:"max_size,omitempty"`
	HasAlerts   *bool                  `json:"has_alerts,omitempty"`
	Limit       int                    `json:"limit"`
	Offset      int                    `json:"offset"`
	SortBy      string                 `json:"sort_by"`
	SortOrder   string                 `json:"sort_order"`
}

// QueueSearchResult contains search results
type QueueSearchResult struct {
	Queues     []*entities.Queue `json:"queues"`
	Total      int64             `json:"total"`
	Limit      int               `json:"limit"`
	Offset     int               `json:"offset"`
	HasMore    bool              `json:"has_more"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

// QueueCountOptions defines options for counting queues
type QueueCountOptions struct {
	Status      *entities.QueueStatus `json:"status,omitempty"`
	Type        *entities.QueueType   `json:"type,omitempty"`
	CreatedFrom *time.Time            `json:"created_from,omitempty"`
	CreatedTo   *time.Time            `json:"created_to,omitempty"`
	Active      *bool                 `json:"active,omitempty"`
	Healthy     *bool                 `json:"healthy,omitempty"`
}

// QueueMetricsUpdate represents metrics updates for a queue
type QueueMetricsUpdate struct {
	AverageProcessTime time.Duration `json:"average_process_time"`
	AverageWaitTime    time.Duration `json:"average_wait_time"`
	ThroughputPerHour  float64       `json:"throughput_per_hour"`
	ErrorRate          float64       `json:"error_rate"`
	LastUpdate         time.Time     `json:"last_update"`
}

// QueueUtilizationMetrics contains utilization metrics for a queue
type QueueUtilizationMetrics struct {
	QueueID               entities.QueueID `json:"queue_id"`
	CapacityUtilization   float64          `json:"capacity_utilization"`   // Percentage of max size used
	WorkerUtilization     float64          `json:"worker_utilization"`     // Percentage of max workers active
	ThroughputUtilization float64          `json:"throughput_utilization"` // Actual vs expected throughput
	MemoryUtilization     float64          `json:"memory_utilization"`     // Memory usage percentage
	CPUUtilization        float64          `json:"cpu_utilization"`        // CPU usage percentage
	NetworkUtilization    float64          `json:"network_utilization"`    // Network bandwidth usage
	DiskUtilization       float64          `json:"disk_utilization"`       // Disk usage percentage
	OverallUtilization    float64          `json:"overall_utilization"`    // Weighted average utilization
}

// QueuePerformanceMetrics contains comprehensive performance metrics
type QueuePerformanceMetrics struct {
	QueueID             entities.QueueID `json:"queue_id"`
	TimeRange           TimeRange        `json:"time_range"`
	JobsProcessed       int64            `json:"jobs_processed"`
	AverageProcessTime  time.Duration    `json:"average_process_time"`
	MedianProcessTime   time.Duration    `json:"median_process_time"`
	P95ProcessTime      time.Duration    `json:"p95_process_time"`
	P99ProcessTime      time.Duration    `json:"p99_process_time"`
	MinProcessTime      time.Duration    `json:"min_process_time"`
	MaxProcessTime      time.Duration    `json:"max_process_time"`
	AverageWaitTime     time.Duration    `json:"average_wait_time"`
	ThroughputPerSecond float64          `json:"throughput_per_second"`
	ThroughputPerMinute float64          `json:"throughput_per_minute"`
	ThroughputPerHour   float64          `json:"throughput_per_hour"`
	SuccessRate         float64          `json:"success_rate"`
	ErrorRate           float64          `json:"error_rate"`
	RetryRate           float64          `json:"retry_rate"`
	CapacityEfficiency  float64          `json:"capacity_efficiency"`
	WorkerEfficiency    float64          `json:"worker_efficiency"`
	ResourceEfficiency  float64          `json:"resource_efficiency"`
	QualityScore        float64          `json:"quality_score"`
	ReliabilityScore    float64          `json:"reliability_score"`
	PerformanceScore    float64          `json:"performance_score"`
}

// QueueTrendPoint represents a data point in queue performance trends
type QueueTrendPoint struct {
	Timestamp           time.Time     `json:"timestamp"`
	JobCount            int64         `json:"job_count"`
	PendingJobs         int64         `json:"pending_jobs"`
	RunningJobs         int64         `json:"running_jobs"`
	CompletedJobs       int64         `json:"completed_jobs"`
	FailedJobs          int64         `json:"failed_jobs"`
	AverageProcessTime  time.Duration `json:"average_process_time"`
	ThroughputRate      float64       `json:"throughput_rate"`
	SuccessRate         float64       `json:"success_rate"`
	ErrorRate           float64       `json:"error_rate"`
	WorkerUtilization   float64       `json:"worker_utilization"`
	CapacityUtilization float64       `json:"capacity_utilization"`
}

// QueueAlert represents an alert for a queue
type QueueAlert struct {
	ID             string           `json:"id"`
	QueueID        entities.QueueID `json:"queue_id"`
	QueueName      string           `json:"queue_name"`
	AlertType      string           `json:"alert_type"` // "queue_size", "error_rate", "process_time", "worker_utilization"
	Severity       string           `json:"severity"`   // "warning", "critical"
	Threshold      float64          `json:"threshold"`
	ActualValue    float64          `json:"actual_value"`
	Message        string           `json:"message"`
	TriggeredAt    time.Time        `json:"triggered_at"`
	ResolvedAt     *time.Time       `json:"resolved_at,omitempty"`
	Status         string           `json:"status"` // "active", "resolved", "acknowledged"
	Acknowledged   bool             `json:"acknowledged"`
	AcknowledgedBy string           `json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time       `json:"acknowledged_at,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

// DeadLetterStats contains statistics for dead letter queues
type DeadLetterStats struct {
	QueueID             entities.QueueID           `json:"queue_id"`
	DeadLetterQueueID   entities.QueueID           `json:"dead_letter_queue_id"`
	TotalDeadLetterJobs int64                      `json:"total_dead_letter_jobs"`
	JobsByReason        map[string]int64           `json:"jobs_by_reason"`
	JobsByType          map[entities.JobType]int64 `json:"jobs_by_type"`
	AverageAge          time.Duration              `json:"average_age"`
	OldestJob           *time.Time                 `json:"oldest_job,omitempty"`
	ReprocessedJobs     int64                      `json:"reprocessed_jobs"`
	PermanentFailures   int64                      `json:"permanent_failures"`
}

// QueueConfiguration represents queue configuration settings
type QueueConfiguration struct {
	QueueID           entities.QueueID             `json:"queue_id"`
	MaxSize           int                          `json:"max_size"`
	MaxWorkers        int                          `json:"max_workers"`
	MaxRetries        int                          `json:"max_retries"`
	DefaultTimeout    time.Duration                `json:"default_timeout"`
	RateLimit         float64                      `json:"rate_limit"`
	BurstSize         int                          `json:"burst_size"`
	RateLimitWindow   time.Duration                `json:"rate_limit_window"`
	EnablePriorities  bool                         `json:"enable_priorities"`
	PriorityMode      entities.PriorityMode        `json:"priority_mode"`
	PriorityWeights   map[entities.JobPriority]int `json:"priority_weights"`
	AlertThresholds   entities.AlertThresholds     `json:"alert_thresholds"`
	MaintenanceWindow *entities.TimeWindow         `json:"maintenance_window,omitempty"`
	DeadLetterQueueID *entities.QueueID            `json:"dead_letter_queue_id,omitempty"`
	MaxDeadLetterJobs int                          `json:"max_dead_letter_jobs"`
	DrainTimeout      time.Duration                `json:"drain_timeout"`
	NotifyOnFailure   bool                         `json:"notify_on_failure"`
	NotifyOnSuccess   bool                         `json:"notify_on_success"`
	ConfigVersion     int                          `json:"config_version"`
	LastUpdated       time.Time                    `json:"last_updated"`
	UpdatedBy         string                       `json:"updated_by"`
}

// QueueEvent represents an event that occurred on a queue
type QueueEvent struct {
	ID          string                 `json:"id"`
	QueueID     entities.QueueID       `json:"queue_id"`
	EventType   string                 `json:"event_type"` // "status_change", "alert", "maintenance", "configuration_change"
	Description string                 `json:"description"`
	Severity    string                 `json:"severity"` // "info", "warning", "error", "critical"
	Data        map[string]interface{} `json:"data,omitempty"`
	TriggeredBy string                 `json:"triggered_by"` // User or system component
	Timestamp   time.Time              `json:"timestamp"`
	Source      string                 `json:"source"` // Source component that generated the event
}

// QueueAuditEntry represents an audit log entry for queue operations
type QueueAuditEntry struct {
	ID          string                 `json:"id"`
	QueueID     entities.QueueID       `json:"queue_id"`
	Operation   string                 `json:"operation"` // "create", "update", "delete", "pause", "resume", etc.
	Details     string                 `json:"details"`
	OldValues   map[string]interface{} `json:"old_values,omitempty"`
	NewValues   map[string]interface{} `json:"new_values,omitempty"`
	PerformedBy string                 `json:"performed_by"`
	Timestamp   time.Time              `json:"timestamp"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	SessionID   string                 `json:"session_id,omitempty"`
}

// QueueLock represents a lock on a queue for distributed management
type QueueLock struct {
	QueueID      entities.QueueID  `json:"queue_id"`
	ManagerID    string            `json:"manager_id"`
	AcquiredAt   time.Time         `json:"acquired_at"`
	ExpiresAt    time.Time         `json:"expires_at"`
	RefreshCount int               `json:"refresh_count"`
	LockType     string            `json:"lock_type"` // "management", "maintenance", "configuration"
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// QueueHealthCheck represents a health check result for a queue
type QueueHealthCheck struct {
	QueueID   entities.QueueID       `json:"queue_id"`
	CheckID   string                 `json:"check_id"`
	CheckType string                 `json:"check_type"` // "capacity", "performance", "worker", "system"
	Status    string                 `json:"status"`     // "healthy", "warning", "critical", "unknown"
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Duration  time.Duration          `json:"duration"`   // Time taken for the check
	CheckerID string                 `json:"checker_id"` // ID of the component performing the check
}

// QueueMaintenanceSchedule represents a scheduled maintenance for a queue
type QueueMaintenanceSchedule struct {
	ID              string            `json:"id"`
	QueueID         entities.QueueID  `json:"queue_id"`
	MaintenanceType string            `json:"maintenance_type"` // "routine", "emergency", "upgrade"
	ScheduledStart  time.Time         `json:"scheduled_start"`
	ScheduledEnd    time.Time         `json:"scheduled_end"`
	ActualStart     *time.Time        `json:"actual_start,omitempty"`
	ActualEnd       *time.Time        `json:"actual_end,omitempty"`
	Status          string            `json:"status"` // "scheduled", "in_progress", "completed", "cancelled"
	Description     string            `json:"description"`
	Tasks           []MaintenanceTask `json:"tasks"`
	Impact          string            `json:"impact"` // "none", "low", "medium", "high"
	CreatedBy       string            `json:"created_by"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// MaintenanceTask represents a specific task within queue maintenance
type MaintenanceTask struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Status      string        `json:"status"` // "pending", "in_progress", "completed", "failed"
	StartedAt   *time.Time    `json:"started_at,omitempty"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	Duration    time.Duration `json:"duration"`
	Result      string        `json:"result,omitempty"`
	Error       string        `json:"error,omitempty"`
	Order       int           `json:"order"` // Execution order
}

// QueueStatistics represents comprehensive queue statistics
type QueueStatistics struct {
	QueueID            entities.QueueID               `json:"queue_id"`
	QueueName          string                         `json:"queue_name"`
	TimeRange          TimeRange                      `json:"time_range"`
	TotalJobs          int64                          `json:"total_jobs"`
	CompletedJobs      int64                          `json:"completed_jobs"`
	FailedJobs         int64                          `json:"failed_jobs"`
	CancelledJobs      int64                          `json:"cancelled_jobs"`
	PendingJobs        int64                          `json:"pending_jobs"`
	RunningJobs        int64                          `json:"running_jobs"`
	AverageWaitTime    time.Duration                  `json:"average_wait_time"`
	AverageProcessTime time.Duration                  `json:"average_process_time"`
	ThroughputPerHour  float64                        `json:"throughput_per_hour"`
	SuccessRate        float64                        `json:"success_rate"`
	ErrorRate          float64                        `json:"error_rate"`
	QueueUtilization   float64                        `json:"queue_utilization"`
	WorkerUtilization  float64                        `json:"worker_utilization"`
	JobsByType         map[entities.JobType]int64     `json:"jobs_by_type"`
	JobsByPriority     map[entities.JobPriority]int64 `json:"jobs_by_priority"`
}
