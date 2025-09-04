package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// QueueID represents a unique queue identifier
type QueueID string

// QueueType represents the type of queue
type QueueType string

// QueueStatus represents the current status of a queue
type QueueStatus string

// PriorityMode represents how priorities are handled
type PriorityMode string

// QueueType constants
const (
	QueueTypeFIFO     QueueType = "fifo"         // First In, First Out
	QueueTypeLIFO     QueueType = "lifo"         // Last In, First Out
	QueueTypePriority QueueType = "priority"     // Priority-based
	QueueTypeDelayed  QueueType = "delayed"      // Delayed execution
	QueueTypeRate     QueueType = "rate_limited" // Rate limited
)

// QueueStatus constants
const (
	QueueStatusActive      QueueStatus = "active"
	QueueStatusPaused      QueueStatus = "paused"
	QueueStatusDraining    QueueStatus = "draining" // Not accepting new jobs, processing existing
	QueueStatusMaintenance QueueStatus = "maintenance"
	QueueStatusError       QueueStatus = "error"
)

// PriorityMode constants
const (
	PriorityModeStrict     PriorityMode = "strict"      // Strict priority ordering
	PriorityModeWeighted   PriorityMode = "weighted"    // Weighted fair queuing
	PriorityModeRoundRobin PriorityMode = "round_robin" // Round-robin within priorities
)

// Queue represents a job queue with enterprise-grade features
type Queue struct {
	// Identity and Configuration
	ID          QueueID     `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Type        QueueType   `json:"type"`
	Status      QueueStatus `json:"status"`

	// Priority Configuration
	PriorityMode     PriorityMode        `json:"priority_mode"`
	EnablePriorities bool                `json:"enable_priorities"`
	PriorityWeights  map[JobPriority]int `json:"priority_weights,omitempty"`

	// Capacity and Limits
	MaxSize        int           `json:"max_size"`        // Maximum number of jobs in queue
	MaxWorkers     int           `json:"max_workers"`     // Maximum concurrent workers
	ActiveWorkers  int           `json:"active_workers"`  // Currently active workers
	MaxRetries     int           `json:"max_retries"`     // Default max retries for jobs
	DefaultTimeout time.Duration `json:"default_timeout"` // Default job timeout

	// Rate Limiting
	RateLimit       float64       `json:"rate_limit"`        // Jobs per second
	BurstSize       int           `json:"burst_size"`        // Burst capacity
	RateLimitWindow time.Duration `json:"rate_limit_window"` // Rate limiting window

	// Job Management
	JobCount      int64 `json:"job_count"`      // Total jobs processed
	PendingJobs   int64 `json:"pending_jobs"`   // Jobs waiting to be processed
	RunningJobs   int64 `json:"running_jobs"`   // Jobs currently running
	CompletedJobs int64 `json:"completed_jobs"` // Successfully completed jobs
	FailedJobs    int64 `json:"failed_jobs"`    // Failed jobs
	CancelledJobs int64 `json:"cancelled_jobs"` // Cancelled jobs

	// Performance Metrics
	AverageProcessTime time.Duration `json:"average_process_time"`
	AverageWaitTime    time.Duration `json:"average_wait_time"`
	ThroughputPerHour  float64       `json:"throughput_per_hour"`

	// Health and Monitoring
	HealthStatus    string    `json:"health_status"`
	LastHealthCheck time.Time `json:"last_health_check"`
	ErrorRate       float64   `json:"error_rate"` // Percentage of failed jobs
	UptimeSeconds   int64     `json:"uptime_seconds"`

	// Dead Letter Queue
	DeadLetterQueueID *QueueID `json:"dead_letter_queue_id,omitempty"`
	MaxDeadLetterJobs int      `json:"max_dead_letter_jobs"`

	// Scheduling and Maintenance
	MaintenanceWindow *TimeWindow   `json:"maintenance_window,omitempty"`
	DrainTimeout      time.Duration `json:"drain_timeout"`

	// Notifications and Alerts
	AlertThresholds AlertThresholds `json:"alert_thresholds"`
	NotifyOnFailure bool            `json:"notify_on_failure"`
	NotifyOnSuccess bool            `json:"notify_on_success"`

	// Audit Trail
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
}

// TimeWindow represents a maintenance time window
type TimeWindow struct {
	StartTime string         `json:"start_time"` // HH:MM format
	EndTime   string         `json:"end_time"`   // HH:MM format
	TimeZone  string         `json:"timezone"`
	Days      []time.Weekday `json:"days"`
}

// AlertThresholds defines thresholds for queue alerts
type AlertThresholds struct {
	QueueSizeWarning         int           `json:"queue_size_warning"`
	QueueSizeCritical        int           `json:"queue_size_critical"`
	ErrorRateWarning         float64       `json:"error_rate_warning"`  // Percentage
	ErrorRateCritical        float64       `json:"error_rate_critical"` // Percentage
	ProcessTimeWarning       time.Duration `json:"process_time_warning"`
	ProcessTimeCritical      time.Duration `json:"process_time_critical"`
	WorkerUtilizationWarning float64       `json:"worker_utilization_warning"` // Percentage
}

// QueueCreation represents the data needed to create a new queue
type QueueCreation struct {
	Name             string        `json:"name"`
	Description      string        `json:"description"`
	Type             QueueType     `json:"type"`
	MaxSize          int           `json:"max_size"`
	MaxWorkers       int           `json:"max_workers"`
	MaxRetries       int           `json:"max_retries"`
	DefaultTimeout   time.Duration `json:"default_timeout"`
	RateLimit        float64       `json:"rate_limit"`
	BurstSize        int           `json:"burst_size"`
	EnablePriorities bool          `json:"enable_priorities"`
	PriorityMode     PriorityMode  `json:"priority_mode"`
	CreatedBy        string        `json:"created_by"`
}

// NewQueue creates a new queue with validation
func NewQueue(creation QueueCreation) (*Queue, error) {
	// ULTRATHINK: Input validation
	if creation.Name == "" {
		return nil, fmt.Errorf("queue name cannot be empty")
	}

	if creation.CreatedBy == "" {
		return nil, fmt.Errorf("created_by cannot be empty")
	}

	if creation.MaxSize <= 0 {
		creation.MaxSize = 1000 // Default max size
	}

	if creation.MaxWorkers <= 0 {
		creation.MaxWorkers = 10 // Default max workers
	}

	if creation.MaxRetries < 0 {
		creation.MaxRetries = 3 // Default max retries
	}

	if creation.DefaultTimeout <= 0 {
		creation.DefaultTimeout = 30 * time.Minute // Default timeout
	}

	if creation.RateLimit < 0 {
		creation.RateLimit = 0 // No rate limit by default
	}

	if creation.BurstSize <= 0 {
		creation.BurstSize = 10 // Default burst size
	}

	if creation.PriorityMode == "" {
		creation.PriorityMode = PriorityModeStrict
	}

	// Validate queue type
	switch creation.Type {
	case QueueTypeFIFO, QueueTypeLIFO, QueueTypePriority, QueueTypeDelayed, QueueTypeRate:
		// Valid types
	default:
		return nil, fmt.Errorf("invalid queue type: %s", creation.Type)
	}

	// Generate unique ID
	id := QueueID(uuid.New().String())
	now := time.Now()

	// Default priority weights
	defaultWeights := map[JobPriority]int{
		JobPriorityCritical: 100,
		JobPriorityHigh:     75,
		JobPriorityNormal:   50,
		JobPriorityLow:      25,
		JobPriorityBulk:     10,
	}

	// Default alert thresholds
	defaultThresholds := AlertThresholds{
		QueueSizeWarning:         int(float64(creation.MaxSize) * 0.8),  // 80% of max size
		QueueSizeCritical:        int(float64(creation.MaxSize) * 0.95), // 95% of max size
		ErrorRateWarning:         10.0,                                  // 10%
		ErrorRateCritical:        25.0,                                  // 25%
		ProcessTimeWarning:       creation.DefaultTimeout / 2,           // Half of default timeout
		ProcessTimeCritical:      creation.DefaultTimeout,               // Default timeout
		WorkerUtilizationWarning: 80.0,                                  // 80%
	}

	queue := &Queue{
		ID:                 id,
		Name:               creation.Name,
		Description:        creation.Description,
		Type:               creation.Type,
		Status:             QueueStatusActive,
		PriorityMode:       creation.PriorityMode,
		EnablePriorities:   creation.EnablePriorities,
		PriorityWeights:    defaultWeights,
		MaxSize:            creation.MaxSize,
		MaxWorkers:         creation.MaxWorkers,
		ActiveWorkers:      0,
		MaxRetries:         creation.MaxRetries,
		DefaultTimeout:     creation.DefaultTimeout,
		RateLimit:          creation.RateLimit,
		BurstSize:          creation.BurstSize,
		RateLimitWindow:    time.Second,
		JobCount:           0,
		PendingJobs:        0,
		RunningJobs:        0,
		CompletedJobs:      0,
		FailedJobs:         0,
		CancelledJobs:      0,
		AverageProcessTime: 0,
		AverageWaitTime:    0,
		ThroughputPerHour:  0,
		HealthStatus:       "healthy",
		LastHealthCheck:    now,
		ErrorRate:          0,
		UptimeSeconds:      0,
		MaxDeadLetterJobs:  1000,
		DrainTimeout:       5 * time.Minute,
		AlertThresholds:    defaultThresholds,
		NotifyOnFailure:    true,
		NotifyOnSuccess:    false,
		CreatedBy:          creation.CreatedBy,
		CreatedAt:          now,
		UpdatedAt:          now,
		Version:            1,
	}

	return queue, nil
}

// Pause pauses the queue (stops accepting new jobs)
func (q *Queue) Pause() error {
	if q.Status == QueueStatusError {
		return fmt.Errorf("cannot pause queue in error status")
	}

	q.Status = QueueStatusPaused
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// Resume resumes the queue
func (q *Queue) Resume() error {
	if q.Status != QueueStatusPaused {
		return fmt.Errorf("can only resume paused queues")
	}

	q.Status = QueueStatusActive
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// StartDraining starts draining the queue (stops accepting new jobs, processes existing)
func (q *Queue) StartDraining() error {
	if q.Status == QueueStatusError {
		return fmt.Errorf("cannot drain queue in error status")
	}

	q.Status = QueueStatusDraining
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// EnterMaintenance puts the queue in maintenance mode
func (q *Queue) EnterMaintenance() error {
	q.Status = QueueStatusMaintenance
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// SetError sets the queue to error status with message
func (q *Queue) SetError(errorMessage string) error {
	q.Status = QueueStatusError
	q.HealthStatus = fmt.Sprintf("error: %s", errorMessage)
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// AddJob increments job counters when a job is added
func (q *Queue) AddJob() error {
	if q.Status != QueueStatusActive {
		return fmt.Errorf("queue is not accepting new jobs (status: %s)", q.Status)
	}

	if q.PendingJobs >= int64(q.MaxSize) {
		return fmt.Errorf("queue is at maximum capacity (%d)", q.MaxSize)
	}

	q.JobCount++
	q.PendingJobs++
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// StartJob moves a job from pending to running
func (q *Queue) StartJob() error {
	if q.PendingJobs <= 0 {
		return fmt.Errorf("no pending jobs to start")
	}

	if q.ActiveWorkers >= q.MaxWorkers {
		return fmt.Errorf("maximum workers already active")
	}

	q.PendingJobs--
	q.RunningJobs++
	q.ActiveWorkers++
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// CompleteJob records job completion
func (q *Queue) CompleteJob(processTime time.Duration) error {
	if q.RunningJobs <= 0 {
		return fmt.Errorf("no running jobs to complete")
	}

	q.RunningJobs--
	q.CompletedJobs++
	q.ActiveWorkers--

	// Update average process time
	if q.CompletedJobs == 1 {
		q.AverageProcessTime = processTime
	} else {
		// Calculate running average
		totalTime := q.AverageProcessTime*time.Duration(q.CompletedJobs-1) + processTime
		q.AverageProcessTime = totalTime / time.Duration(q.CompletedJobs)
	}

	q.updateMetrics()
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// FailJob records job failure
func (q *Queue) FailJob(processTime time.Duration) error {
	if q.RunningJobs <= 0 {
		return fmt.Errorf("no running jobs to fail")
	}

	q.RunningJobs--
	q.FailedJobs++
	q.ActiveWorkers--

	q.updateMetrics()
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// CancelJob records job cancellation
func (q *Queue) CancelJob() error {
	// Can cancel either pending or running jobs
	if q.PendingJobs > 0 {
		q.PendingJobs--
	} else if q.RunningJobs > 0 {
		q.RunningJobs--
		q.ActiveWorkers--
	} else {
		return fmt.Errorf("no jobs to cancel")
	}

	q.CancelledJobs++
	q.updateMetrics()
	q.UpdatedAt = time.Now()
	q.Version++

	return nil
}

// UpdateHealthCheck updates the health check timestamp and status
func (q *Queue) UpdateHealthCheck(status string) {
	q.HealthStatus = status
	q.LastHealthCheck = time.Now()
	q.UptimeSeconds = int64(time.Since(q.CreatedAt).Seconds())
	q.UpdatedAt = time.Now()
	q.Version++
}

// SetDeadLetterQueue sets the dead letter queue for failed jobs
func (q *Queue) SetDeadLetterQueue(dlqID QueueID) {
	q.DeadLetterQueueID = &dlqID
	q.UpdatedAt = time.Now()
	q.Version++
}

// SetMaintenanceWindow sets the maintenance window
func (q *Queue) SetMaintenanceWindow(window *TimeWindow) {
	q.MaintenanceWindow = window
	q.UpdatedAt = time.Now()
	q.Version++
}

// IsInMaintenanceWindow checks if current time is in maintenance window
func (q *Queue) IsInMaintenanceWindow() bool {
	if q.MaintenanceWindow == nil {
		return false
	}

	now := time.Now()
	currentDay := now.Weekday()

	// Check if current day is in maintenance days
	inMaintenanceDays := false
	for _, day := range q.MaintenanceWindow.Days {
		if day == currentDay {
			inMaintenanceDays = true
			break
		}
	}

	if !inMaintenanceDays {
		return false
	}

	// Parse maintenance window times
	// This is simplified - in real implementation, handle timezone conversion
	currentTime := now.Format("15:04")
	return currentTime >= q.MaintenanceWindow.StartTime && currentTime <= q.MaintenanceWindow.EndTime
}

// GetUtilization returns worker utilization percentage
func (q *Queue) GetUtilization() float64 {
	if q.MaxWorkers == 0 {
		return 0
	}

	return float64(q.ActiveWorkers) / float64(q.MaxWorkers) * 100
}

// GetCapacityUtilization returns queue capacity utilization percentage
func (q *Queue) GetCapacityUtilization() float64 {
	if q.MaxSize == 0 {
		return 0
	}

	totalJobs := q.PendingJobs + q.RunningJobs
	return float64(totalJobs) / float64(q.MaxSize) * 100
}

// ShouldAlert checks if any alert thresholds are exceeded
func (q *Queue) ShouldAlert() map[string]bool {
	alerts := make(map[string]bool)

	// Queue size alerts
	totalJobs := int(q.PendingJobs + q.RunningJobs)
	if totalJobs >= q.AlertThresholds.QueueSizeCritical {
		alerts["queue_size_critical"] = true
	} else if totalJobs >= q.AlertThresholds.QueueSizeWarning {
		alerts["queue_size_warning"] = true
	}

	// Error rate alerts
	if q.ErrorRate >= q.AlertThresholds.ErrorRateCritical {
		alerts["error_rate_critical"] = true
	} else if q.ErrorRate >= q.AlertThresholds.ErrorRateWarning {
		alerts["error_rate_warning"] = true
	}

	// Process time alerts
	if q.AverageProcessTime >= q.AlertThresholds.ProcessTimeCritical {
		alerts["process_time_critical"] = true
	} else if q.AverageProcessTime >= q.AlertThresholds.ProcessTimeWarning {
		alerts["process_time_warning"] = true
	}

	// Worker utilization alerts
	utilization := q.GetUtilization()
	if utilization >= q.AlertThresholds.WorkerUtilizationWarning {
		alerts["worker_utilization_warning"] = true
	}

	return alerts
}

// updateMetrics updates calculated metrics
func (q *Queue) updateMetrics() {
	totalJobs := q.CompletedJobs + q.FailedJobs + q.CancelledJobs
	if totalJobs > 0 {
		q.ErrorRate = float64(q.FailedJobs) / float64(totalJobs) * 100
	}

	// Calculate throughput (simplified - would use time windows in real implementation)
	uptime := time.Since(q.CreatedAt)
	if uptime.Hours() > 0 {
		q.ThroughputPerHour = float64(q.CompletedJobs) / uptime.Hours()
	}
}

// GetStatistics returns comprehensive queue statistics
func (q *Queue) GetStatistics() map[string]interface{} {
	stats := map[string]interface{}{
		"queue_id":             q.ID,
		"name":                 q.Name,
		"status":               q.Status,
		"type":                 q.Type,
		"job_count":            q.JobCount,
		"pending_jobs":         q.PendingJobs,
		"running_jobs":         q.RunningJobs,
		"completed_jobs":       q.CompletedJobs,
		"failed_jobs":          q.FailedJobs,
		"cancelled_jobs":       q.CancelledJobs,
		"active_workers":       q.ActiveWorkers,
		"max_workers":          q.MaxWorkers,
		"utilization_percent":  q.GetUtilization(),
		"capacity_percent":     q.GetCapacityUtilization(),
		"error_rate_percent":   q.ErrorRate,
		"average_process_time": q.AverageProcessTime,
		"throughput_per_hour":  q.ThroughputPerHour,
		"health_status":        q.HealthStatus,
		"uptime_seconds":       q.UptimeSeconds,
		"rate_limit":           q.RateLimit,
		"created_at":           q.CreatedAt,
		"last_health_check":    q.LastHealthCheck,
	}

	return stats
}
