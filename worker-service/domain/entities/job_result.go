package entities

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// JobResultID represents a unique job result identifier
type JobResultID string

// ExecutionStatus represents the execution outcome
type ExecutionStatus string

// ResultType represents the type of result data
type ResultType string

// ExecutionStatus constants
const (
	ExecutionStatusSuccess   ExecutionStatus = "success"
	ExecutionStatusFailure   ExecutionStatus = "failure"
	ExecutionStatusTimeout   ExecutionStatus = "timeout"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
	ExecutionStatusPartial   ExecutionStatus = "partial"
)

// ResultType constants
const (
	ResultTypeData         ResultType = "data"
	ResultTypeReport       ResultType = "report"
	ResultTypeNotification ResultType = "notification"
	ResultTypeFile         ResultType = "file"
	ResultTypeMetrics      ResultType = "metrics"
	ResultTypeLog          ResultType = "log"
)

// JobResult represents the complete execution result of a job
type JobResult struct {
	// Identity
	ID    JobResultID `json:"id"`
	JobID JobID       `json:"job_id"`

	// Execution Context
	WorkerID      string     `json:"worker_id"`
	ScheduleID    ScheduleID `json:"schedule_id,omitempty"`
	AttemptNumber int        `json:"attempt_number"`

	// Execution Details
	Status      ExecutionStatus `json:"status"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt time.Time       `json:"completed_at"`
	Duration    time.Duration   `json:"duration"`

	// Result Data
	ResultType  ResultType      `json:"result_type"`
	ResultData  json.RawMessage `json:"result_data,omitempty"`
	OutputFiles []FileReference `json:"output_files,omitempty"`

	// Error Information
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	ErrorStack   string `json:"error_stack,omitempty"`

	// Performance Metrics
	Metrics ExecutionMetrics `json:"metrics"`

	// Resource Usage
	ResourceUsage ResourceUsage `json:"resource_usage"`

	// Logs and Debug Information
	LogEntries []LogEntry `json:"log_entries,omitempty"`
	DebugInfo  DebugInfo  `json:"debug_info,omitempty"`

	// Notification and Alerting
	Notifications []NotificationResult `json:"notifications,omitempty"`
	AlertsSent    []AlertResult        `json:"alerts_sent,omitempty"`

	// Audit Trail
	CreatedAt time.Time `json:"created_at"`
	Version   int       `json:"version"`
}

// FileReference represents a reference to an output file
type FileReference struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	CheckSum string `json:"checksum"`
}

// ExecutionMetrics contains detailed performance metrics
type ExecutionMetrics struct {
	TasksTotal     int `json:"tasks_total"`
	TasksCompleted int `json:"tasks_completed"`
	TasksFailed    int `json:"tasks_failed"`
	TasksSkipped   int `json:"tasks_skipped"`

	// Performance metrics
	ThroughputPerSecond float64       `json:"throughput_per_second"`
	AverageTaskTime     time.Duration `json:"average_task_time"`
	MaxTaskTime         time.Duration `json:"max_task_time"`
	MinTaskTime         time.Duration `json:"min_task_time"`

	// Data metrics
	BytesProcessed   int64 `json:"bytes_processed"`
	RecordsProcessed int64 `json:"records_processed"`

	// Network metrics
	NetworkRequests int64         `json:"network_requests"`
	NetworkErrors   int64         `json:"network_errors"`
	NetworkLatency  time.Duration `json:"network_latency"`
}

// ResourceUsage contains resource consumption data
type ResourceUsage struct {
	// CPU metrics
	CPUTimeUser   time.Duration `json:"cpu_time_user"`
	CPUTimeSystem time.Duration `json:"cpu_time_system"`
	CPUPercent    float64       `json:"cpu_percent"`

	// Memory metrics
	MemoryPeak    int64 `json:"memory_peak_bytes"`
	MemoryAverage int64 `json:"memory_average_bytes"`
	MemoryFinal   int64 `json:"memory_final_bytes"`

	// Disk I/O metrics
	DiskBytesRead    int64 `json:"disk_bytes_read"`
	DiskBytesWritten int64 `json:"disk_bytes_written"`
	DiskIOps         int64 `json:"disk_iops"`

	// Network I/O metrics
	NetworkBytesReceived int64 `json:"network_bytes_received"`
	NetworkBytesSent     int64 `json:"network_bytes_sent"`
	NetworkPackets       int64 `json:"network_packets"`
}

// LogEntry represents a log entry during job execution
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Context   map[string]interface{} `json:"context,omitempty"`
}

// DebugInfo contains debugging information
type DebugInfo struct {
	Environment map[string]string      `json:"environment,omitempty"`
	Arguments   []string               `json:"arguments,omitempty"`
	Config      map[string]interface{} `json:"config,omitempty"`
	Stacktrace  []StackFrame           `json:"stacktrace,omitempty"`
}

// StackFrame represents a stack frame in error traces
type StackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

// NotificationResult represents the result of sending a notification
type NotificationResult struct {
	Type      string    `json:"type"`
	Recipient string    `json:"recipient"`
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	SentAt    time.Time `json:"sent_at"`
}

// AlertResult represents the result of sending an alert
type AlertResult struct {
	AlertType string    `json:"alert_type"`
	Channel   string    `json:"channel"`
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	SentAt    time.Time `json:"sent_at"`
}

// JobResultCreation represents the data needed to create a job result
type JobResultCreation struct {
	JobID         JobID           `json:"job_id"`
	WorkerID      string          `json:"worker_id"`
	ScheduleID    ScheduleID      `json:"schedule_id,omitempty"`
	AttemptNumber int             `json:"attempt_number"`
	Status        ExecutionStatus `json:"status"`
	StartedAt     time.Time       `json:"started_at"`
	CompletedAt   time.Time       `json:"completed_at"`
	ResultType    ResultType      `json:"result_type"`
	ResultData    json.RawMessage `json:"result_data,omitempty"`
	ErrorCode     string          `json:"error_code,omitempty"`
	ErrorMessage  string          `json:"error_message,omitempty"`
	ErrorStack    string          `json:"error_stack,omitempty"`
}

// NewJobResult creates a new job result with validation
func NewJobResult(creation JobResultCreation) (*JobResult, error) {
	// ULTRATHINK: Input validation
	if creation.JobID == "" {
		return nil, fmt.Errorf("job ID cannot be empty")
	}

	if creation.WorkerID == "" {
		return nil, fmt.Errorf("worker ID cannot be empty")
	}

	if creation.AttemptNumber < 1 {
		return nil, fmt.Errorf("attempt number must be positive")
	}

	if creation.StartedAt.IsZero() {
		return nil, fmt.Errorf("started at time cannot be zero")
	}

	if creation.CompletedAt.IsZero() {
		return nil, fmt.Errorf("completed at time cannot be zero")
	}

	if creation.CompletedAt.Before(creation.StartedAt) {
		return nil, fmt.Errorf("completed time cannot be before started time")
	}

	// Generate unique ID
	id := JobResultID(uuid.New().String())
	now := time.Now()

	result := &JobResult{
		ID:            id,
		JobID:         creation.JobID,
		WorkerID:      creation.WorkerID,
		ScheduleID:    creation.ScheduleID,
		AttemptNumber: creation.AttemptNumber,
		Status:        creation.Status,
		StartedAt:     creation.StartedAt,
		CompletedAt:   creation.CompletedAt,
		Duration:      creation.CompletedAt.Sub(creation.StartedAt),
		ResultType:    creation.ResultType,
		ResultData:    creation.ResultData,
		ErrorCode:     creation.ErrorCode,
		ErrorMessage:  creation.ErrorMessage,
		ErrorStack:    creation.ErrorStack,
		Metrics:       ExecutionMetrics{},
		ResourceUsage: ResourceUsage{},
		CreatedAt:     now,
		Version:       1,
	}

	return result, nil
}

// AddOutputFile adds a reference to an output file
func (jr *JobResult) AddOutputFile(name, path, mimeType, checksum string, size int64) {
	fileRef := FileReference{
		Name:     name,
		Path:     path,
		Size:     size,
		MimeType: mimeType,
		CheckSum: checksum,
	}

	jr.OutputFiles = append(jr.OutputFiles, fileRef)
	jr.Version++
}

// AddLogEntry adds a log entry to the result
func (jr *JobResult) AddLogEntry(level, message string, context map[string]interface{}) {
	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Context:   context,
	}

	jr.LogEntries = append(jr.LogEntries, entry)
	jr.Version++
}

// AddNotificationResult adds a notification result
func (jr *JobResult) AddNotificationResult(notifType, recipient string, success bool, message string) {
	result := NotificationResult{
		Type:      notifType,
		Recipient: recipient,
		Success:   success,
		Message:   message,
		SentAt:    time.Now(),
	}

	jr.Notifications = append(jr.Notifications, result)
	jr.Version++
}

// AddAlertResult adds an alert result
func (jr *JobResult) AddAlertResult(alertType, channel string, success bool, message string) {
	result := AlertResult{
		AlertType: alertType,
		Channel:   channel,
		Success:   success,
		Message:   message,
		SentAt:    time.Now(),
	}

	jr.AlertsSent = append(jr.AlertsSent, result)
	jr.Version++
}

// SetMetrics updates the execution metrics
func (jr *JobResult) SetMetrics(metrics ExecutionMetrics) {
	jr.Metrics = metrics
	jr.Version++
}

// SetResourceUsage updates the resource usage information
func (jr *JobResult) SetResourceUsage(usage ResourceUsage) {
	jr.ResourceUsage = usage
	jr.Version++
}

// SetDebugInfo sets debugging information
func (jr *JobResult) SetDebugInfo(info DebugInfo) {
	jr.DebugInfo = info
	jr.Version++
}

// IsSuccess checks if the job execution was successful
func (jr *JobResult) IsSuccess() bool {
	return jr.Status == ExecutionStatusSuccess
}

// IsFailure checks if the job execution failed
func (jr *JobResult) IsFailure() bool {
	return jr.Status == ExecutionStatusFailure ||
		jr.Status == ExecutionStatusTimeout ||
		jr.Status == ExecutionStatusCancelled
}

// GetSuccessRate returns the success rate of tasks if applicable
func (jr *JobResult) GetSuccessRate() float64 {
	if jr.Metrics.TasksTotal == 0 {
		return 0
	}

	return float64(jr.Metrics.TasksCompleted) / float64(jr.Metrics.TasksTotal) * 100
}

// GetFailureRate returns the failure rate of tasks if applicable
func (jr *JobResult) GetFailureRate() float64 {
	if jr.Metrics.TasksTotal == 0 {
		return 0
	}

	return float64(jr.Metrics.TasksFailed) / float64(jr.Metrics.TasksTotal) * 100
}

// GetThroughput calculates the throughput per second
func (jr *JobResult) GetThroughput() float64 {
	if jr.Duration.Seconds() == 0 {
		return 0
	}

	return float64(jr.Metrics.TasksCompleted) / jr.Duration.Seconds()
}

// GetEfficiency calculates resource efficiency
func (jr *JobResult) GetEfficiency() map[string]float64 {
	efficiency := make(map[string]float64)

	if jr.Duration.Seconds() > 0 {
		// CPU efficiency
		totalCPUTime := jr.ResourceUsage.CPUTimeUser + jr.ResourceUsage.CPUTimeSystem
		efficiency["cpu"] = totalCPUTime.Seconds() / jr.Duration.Seconds() * 100

		// Memory efficiency (based on peak vs average)
		if jr.ResourceUsage.MemoryPeak > 0 {
			efficiency["memory"] = float64(jr.ResourceUsage.MemoryAverage) / float64(jr.ResourceUsage.MemoryPeak) * 100
		}

		// I/O efficiency (bytes per second)
		totalBytes := jr.ResourceUsage.DiskBytesRead + jr.ResourceUsage.DiskBytesWritten
		efficiency["io"] = float64(totalBytes) / jr.Duration.Seconds()
	}

	return efficiency
}

// GetQualityScore calculates a quality score based on various metrics
func (jr *JobResult) GetQualityScore() float64 {
	score := 0.0
	factors := 0

	// Success factor (40% weight)
	if jr.IsSuccess() {
		score += 40.0
	} else if jr.Status == ExecutionStatusPartial {
		score += 20.0
	}
	factors++

	// Task completion rate (30% weight)
	if jr.Metrics.TasksTotal > 0 {
		completionRate := float64(jr.Metrics.TasksCompleted) / float64(jr.Metrics.TasksTotal)
		score += completionRate * 30.0
		factors++
	}

	// Performance factor (20% weight)
	if jr.Metrics.ThroughputPerSecond > 0 {
		// Normalized performance score (assuming 100 tasks/sec is excellent)
		performanceScore := jr.Metrics.ThroughputPerSecond / 100.0
		if performanceScore > 1.0 {
			performanceScore = 1.0
		}
		score += performanceScore * 20.0
		factors++
	}

	// Resource efficiency factor (10% weight)
	efficiency := jr.GetEfficiency()
	if cpuEff, exists := efficiency["cpu"]; exists && cpuEff > 0 {
		// Normalize CPU efficiency (80% is considered good)
		effScore := cpuEff / 80.0
		if effScore > 1.0 {
			effScore = 1.0
		}
		score += effScore * 10.0
		factors++
	}

	if factors == 0 {
		return 0
	}

	return score
}

// GetSummary returns a summary of the job result
func (jr *JobResult) GetSummary() map[string]interface{} {
	summary := map[string]interface{}{
		"job_id":          jr.JobID,
		"status":          jr.Status,
		"duration":        jr.Duration,
		"success_rate":    jr.GetSuccessRate(),
		"throughput":      jr.GetThroughput(),
		"quality_score":   jr.GetQualityScore(),
		"tasks_total":     jr.Metrics.TasksTotal,
		"tasks_completed": jr.Metrics.TasksCompleted,
		"bytes_processed": jr.Metrics.BytesProcessed,
		"memory_peak":     jr.ResourceUsage.MemoryPeak,
		"output_files":    len(jr.OutputFiles),
		"notifications":   len(jr.Notifications),
		"alerts":          len(jr.AlertsSent),
	}

	if jr.ErrorMessage != "" {
		summary["error"] = jr.ErrorMessage
	}

	return summary
}

// Clone creates a deep copy of the job result
func (jr *JobResult) Clone() *JobResult {
	clone := *jr

	// Deep copy slices
	if jr.OutputFiles != nil {
		clone.OutputFiles = make([]FileReference, len(jr.OutputFiles))
		copy(clone.OutputFiles, jr.OutputFiles)
	}

	if jr.LogEntries != nil {
		clone.LogEntries = make([]LogEntry, len(jr.LogEntries))
		for i, entry := range jr.LogEntries {
			clone.LogEntries[i] = entry
			if entry.Context != nil {
				clone.LogEntries[i].Context = make(map[string]interface{})
				for k, v := range entry.Context {
					clone.LogEntries[i].Context[k] = v
				}
			}
		}
	}

	if jr.Notifications != nil {
		clone.Notifications = make([]NotificationResult, len(jr.Notifications))
		copy(clone.Notifications, jr.Notifications)
	}

	if jr.AlertsSent != nil {
		clone.AlertsSent = make([]AlertResult, len(jr.AlertsSent))
		copy(clone.AlertsSent, jr.AlertsSent)
	}

	// Deep copy debug info
	if jr.DebugInfo.Environment != nil {
		clone.DebugInfo.Environment = make(map[string]string)
		for k, v := range jr.DebugInfo.Environment {
			clone.DebugInfo.Environment[k] = v
		}
	}

	if jr.DebugInfo.Arguments != nil {
		clone.DebugInfo.Arguments = make([]string, len(jr.DebugInfo.Arguments))
		copy(clone.DebugInfo.Arguments, jr.DebugInfo.Arguments)
	}

	if jr.DebugInfo.Config != nil {
		clone.DebugInfo.Config = make(map[string]interface{})
		for k, v := range jr.DebugInfo.Config {
			clone.DebugInfo.Config[k] = v
		}
	}

	if jr.DebugInfo.Stacktrace != nil {
		clone.DebugInfo.Stacktrace = make([]StackFrame, len(jr.DebugInfo.Stacktrace))
		copy(clone.DebugInfo.Stacktrace, jr.DebugInfo.Stacktrace)
	}

	return &clone
}

// Validate performs comprehensive job result validation
func (jr *JobResult) Validate() error {
	if jr.ID == "" {
		return fmt.Errorf("job result ID cannot be empty")
	}

	if jr.JobID == "" {
		return fmt.Errorf("job ID cannot be empty")
	}

	if jr.WorkerID == "" {
		return fmt.Errorf("worker ID cannot be empty")
	}

	if jr.AttemptNumber < 1 {
		return fmt.Errorf("attempt number must be positive")
	}

	if jr.StartedAt.IsZero() {
		return fmt.Errorf("started at time cannot be zero")
	}

	if jr.CompletedAt.IsZero() {
		return fmt.Errorf("completed at time cannot be zero")
	}

	if jr.CompletedAt.Before(jr.StartedAt) {
		return fmt.Errorf("completed time cannot be before started time")
	}

	if jr.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}

	// Validate metrics consistency
	if jr.Metrics.TasksCompleted < 0 || jr.Metrics.TasksFailed < 0 || jr.Metrics.TasksSkipped < 0 {
		return fmt.Errorf("task counts cannot be negative")
	}

	if jr.Metrics.TasksTotal != jr.Metrics.TasksCompleted+jr.Metrics.TasksFailed+jr.Metrics.TasksSkipped {
		return fmt.Errorf("task counts do not match total")
	}

	// Validate resource usage
	if jr.ResourceUsage.MemoryPeak < 0 || jr.ResourceUsage.MemoryAverage < 0 {
		return fmt.Errorf("memory values cannot be negative")
	}

	if jr.ResourceUsage.MemoryPeak < jr.ResourceUsage.MemoryAverage {
		return fmt.Errorf("peak memory cannot be less than average memory")
	}

	return nil
}
