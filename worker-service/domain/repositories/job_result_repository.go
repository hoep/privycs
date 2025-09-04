package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// JobResultRepository defines the contract for job result data persistence
// ULTRATHINK: Enterprise repository with comprehensive result tracking and analytics
type JobResultRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, result *entities.JobResult) error
	GetByID(ctx context.Context, id entities.JobResultID) (*entities.JobResult, error)
	Update(ctx context.Context, result *entities.JobResult) error
	Delete(ctx context.Context, id entities.JobResultID) error

	// Batch operations
	CreateBatch(ctx context.Context, results []*entities.JobResult) error
	GetByIDs(ctx context.Context, ids []entities.JobResultID) ([]*entities.JobResult, error)

	// Job-related queries
	GetByJobID(ctx context.Context, jobID entities.JobID) ([]*entities.JobResult, error)
	GetLatestByJobID(ctx context.Context, jobID entities.JobID) (*entities.JobResult, error)
	GetByJobIDs(ctx context.Context, jobIDs []entities.JobID) ([]*entities.JobResult, error)
	GetJobResultHistory(ctx context.Context, jobID entities.JobID, limit int) ([]*entities.JobResult, error)

	// Worker-related queries
	GetByWorkerID(ctx context.Context, workerID string, limit, offset int) ([]*entities.JobResult, error)
	GetWorkerPerformance(ctx context.Context, workerID string, from, to time.Time) (*WorkerPerformanceMetrics, error)
	GetActiveJobsByWorker(ctx context.Context, workerID string) ([]*entities.JobResult, error)

	// Schedule-related queries
	GetByScheduleID(ctx context.Context, scheduleID entities.ScheduleID, limit, offset int) ([]*entities.JobResult, error)
	GetScheduleExecutionHistory(ctx context.Context, scheduleID entities.ScheduleID, from, to time.Time) ([]*entities.JobResult, error)

	// Status and outcome queries
	GetByStatus(ctx context.Context, status entities.ExecutionStatus, limit, offset int) ([]*entities.JobResult, error)
	GetSuccessfulResults(ctx context.Context, from, to time.Time) ([]*entities.JobResult, error)
	GetFailedResults(ctx context.Context, from, to time.Time) ([]*entities.JobResult, error)
	GetResultsByDuration(ctx context.Context, minDuration, maxDuration time.Duration) ([]*entities.JobResult, error)

	// Search and filtering
	Search(ctx context.Context, opts JobResultSearchOptions) (*JobResultSearchResult, error)
	List(ctx context.Context, opts JobResultListOptions) (*JobResultListResult, error)
	Count(ctx context.Context, opts JobResultCountOptions) (int64, error)

	// Analytics and metrics
	GetExecutionMetrics(ctx context.Context, from, to time.Time) (*ExecutionMetrics, error)
	GetPerformanceMetrics(ctx context.Context, from, to time.Time) (*ResultPerformanceMetrics, error)
	GetResourceUsageMetrics(ctx context.Context, from, to time.Time) (*ResourceUsageMetrics, error)
	GetErrorAnalytics(ctx context.Context, from, to time.Time) (*ErrorAnalytics, error)

	// Aggregated statistics
	GetJobTypeStats(ctx context.Context, from, to time.Time) (map[entities.JobType]*JobTypeStats, error)
	GetQueuePerformanceStats(ctx context.Context, queueName string, from, to time.Time) (*QueuePerformanceStats, error)
	GetHourlyStats(ctx context.Context, from, to time.Time) ([]*HourlyStats, error)
	GetDailyStats(ctx context.Context, from, to time.Time) ([]*DailyStats, error)

	// Quality and reliability metrics
	GetQualityMetrics(ctx context.Context, from, to time.Time) (*QualityMetrics, error)
	GetReliabilityMetrics(ctx context.Context, jobType entities.JobType, from, to time.Time) (*ReliabilityMetrics, error)
	GetSLAMetrics(ctx context.Context, from, to time.Time) (*SLAMetrics, error)

	// Trend analysis
	GetPerformanceTrends(ctx context.Context, from, to time.Time, interval time.Duration) ([]*TrendDataPoint, error)
	GetErrorTrends(ctx context.Context, from, to time.Time, interval time.Duration) ([]*ErrorTrendPoint, error)
	GetResourceTrends(ctx context.Context, from, to time.Time, interval time.Duration) ([]*ResourceTrendPoint, error)

	// File and output management
	GetResultsWithFiles(ctx context.Context, from, to time.Time) ([]*entities.JobResult, error)
	GetFilesByJobResult(ctx context.Context, resultID entities.JobResultID) ([]entities.FileReference, error)
	CleanupOrphanedFiles(ctx context.Context, olderThan time.Time) (int64, error)

	// Cleanup and maintenance
	DeleteOldResults(ctx context.Context, olderThan time.Time) (int64, error)
	ArchiveResults(ctx context.Context, olderThan time.Time) (int64, error)
	CompressOldResults(ctx context.Context, olderThan time.Time) (int64, error)
	PurgeResultsByJob(ctx context.Context, jobID entities.JobID) (int64, error)

	// Notification and alert queries
	GetResultsWithFailedNotifications(ctx context.Context) ([]*entities.JobResult, error)
	GetResultsWithAlerts(ctx context.Context, from, to time.Time) ([]*entities.JobResult, error)
	RetryFailedNotifications(ctx context.Context, resultID entities.JobResultID) error
}

// JobResultSearchOptions defines options for job result search
type JobResultSearchOptions struct {
	Query            string                     `json:"query"`
	JobIDs           []entities.JobID           `json:"job_ids,omitempty"`
	WorkerIDs        []string                   `json:"worker_ids,omitempty"`
	ScheduleIDs      []entities.ScheduleID      `json:"schedule_ids,omitempty"`
	Status           []entities.ExecutionStatus `json:"status,omitempty"`
	ResultTypes      []entities.ResultType      `json:"result_types,omitempty"`
	StartedFrom      *time.Time                 `json:"started_from,omitempty"`
	StartedTo        *time.Time                 `json:"started_to,omitempty"`
	CompletedFrom    *time.Time                 `json:"completed_from,omitempty"`
	CompletedTo      *time.Time                 `json:"completed_to,omitempty"`
	MinDuration      *time.Duration             `json:"min_duration,omitempty"`
	MaxDuration      *time.Duration             `json:"max_duration,omitempty"`
	HasErrors        *bool                      `json:"has_errors,omitempty"`
	HasFiles         *bool                      `json:"has_files,omitempty"`
	HasNotifications *bool                      `json:"has_notifications,omitempty"`
	ErrorCodes       []string                   `json:"error_codes,omitempty"`
	AttemptNumber    *int                       `json:"attempt_number,omitempty"`
	Limit            int                        `json:"limit"`
	Offset           int                        `json:"offset"`
	SortBy           string                     `json:"sort_by"`
	SortOrder        string                     `json:"sort_order"`
}

// JobResultSearchResult contains search results
type JobResultSearchResult struct {
	Results    []*entities.JobResult `json:"results"`
	Total      int64                 `json:"total"`
	Limit      int                   `json:"limit"`
	Offset     int                   `json:"offset"`
	HasMore    bool                  `json:"has_more"`
	NextCursor string                `json:"next_cursor,omitempty"`
}

// JobResultListOptions defines options for listing job results
type JobResultListOptions struct {
	JobID         *entities.JobID           `json:"job_id,omitempty"`
	WorkerID      string                    `json:"worker_id,omitempty"`
	ScheduleID    *entities.ScheduleID      `json:"schedule_id,omitempty"`
	Status        *entities.ExecutionStatus `json:"status,omitempty"`
	ResultType    *entities.ResultType      `json:"result_type,omitempty"`
	StartedFrom   *time.Time                `json:"started_from,omitempty"`
	StartedTo     *time.Time                `json:"started_to,omitempty"`
	CompletedFrom *time.Time                `json:"completed_from,omitempty"`
	CompletedTo   *time.Time                `json:"completed_to,omitempty"`
	Successful    *bool                     `json:"successful,omitempty"`
	Limit         int                       `json:"limit"`
	Offset        int                       `json:"offset"`
	SortBy        string                    `json:"sort_by"`
	SortOrder     string                    `json:"sort_order"`
}

// JobResultListResult contains paginated job result results
type JobResultListResult struct {
	Results    []*entities.JobResult `json:"results"`
	Total      int64                 `json:"total"`
	Limit      int                   `json:"limit"`
	Offset     int                   `json:"offset"`
	HasMore    bool                  `json:"has_more"`
	NextCursor string                `json:"next_cursor,omitempty"`
}

// JobResultCountOptions defines options for counting job results
type JobResultCountOptions struct {
	JobID         *entities.JobID           `json:"job_id,omitempty"`
	WorkerID      string                    `json:"worker_id,omitempty"`
	ScheduleID    *entities.ScheduleID      `json:"schedule_id,omitempty"`
	Status        *entities.ExecutionStatus `json:"status,omitempty"`
	ResultType    *entities.ResultType      `json:"result_type,omitempty"`
	StartedFrom   *time.Time                `json:"started_from,omitempty"`
	StartedTo     *time.Time                `json:"started_to,omitempty"`
	CompletedFrom *time.Time                `json:"completed_from,omitempty"`
	CompletedTo   *time.Time                `json:"completed_to,omitempty"`
	Successful    *bool                     `json:"successful,omitempty"`
	HasErrors     *bool                     `json:"has_errors,omitempty"`
}

// ExecutionMetrics contains execution-related metrics
type ExecutionMetrics struct {
	TimeRange              TimeRange                          `json:"time_range"`
	TotalExecutions        int64                              `json:"total_executions"`
	SuccessfulExecutions   int64                              `json:"successful_executions"`
	FailedExecutions       int64                              `json:"failed_executions"`
	CancelledExecutions    int64                              `json:"cancelled_executions"`
	TimeoutExecutions      int64                              `json:"timeout_executions"`
	PartialExecutions      int64                              `json:"partial_executions"`
	SuccessRate            float64                            `json:"success_rate"`
	FailureRate            float64                            `json:"failure_rate"`
	AverageExecutionTime   time.Duration                      `json:"average_execution_time"`
	MedianExecutionTime    time.Duration                      `json:"median_execution_time"`
	P95ExecutionTime       time.Duration                      `json:"p95_execution_time"`
	P99ExecutionTime       time.Duration                      `json:"p99_execution_time"`
	MinExecutionTime       time.Duration                      `json:"min_execution_time"`
	MaxExecutionTime       time.Duration                      `json:"max_execution_time"`
	ExecutionsByStatus     map[entities.ExecutionStatus]int64 `json:"executions_by_status"`
	ExecutionsByResultType map[entities.ResultType]int64      `json:"executions_by_result_type"`
	ExecutionsByWorker     map[string]int64                   `json:"executions_by_worker"`
}

// WorkerPerformanceMetrics contains worker-specific performance metrics
type WorkerPerformanceMetrics struct {
	WorkerID             string                             `json:"worker_id"`
	TimeRange            TimeRange                          `json:"time_range"`
	TotalJobs            int64                              `json:"total_jobs"`
	CompletedJobs        int64                              `json:"completed_jobs"`
	FailedJobs           int64                              `json:"failed_jobs"`
	SuccessRate          float64                            `json:"success_rate"`
	AverageExecutionTime time.Duration                      `json:"average_execution_time"`
	TotalExecutionTime   time.Duration                      `json:"total_execution_time"`
	JobsByType           map[entities.JobType]int64         `json:"jobs_by_type"`
	JobsByStatus         map[entities.ExecutionStatus]int64 `json:"jobs_by_status"`
	PerformanceScore     float64                            `json:"performance_score"`
	ReliabilityScore     float64                            `json:"reliability_score"`
	EfficiencyMetrics    map[string]float64                 `json:"efficiency_metrics"`
	ResourceUtilization  entities.ResourceUsage             `json:"resource_utilization"`
}

// ResultPerformanceMetrics contains result-specific performance metrics
type ResultPerformanceMetrics struct {
	TimeRange               TimeRange                                `json:"time_range"`
	TotalResults            int64                                    `json:"total_results"`
	AverageQualityScore     float64                                  `json:"average_quality_score"`
	AverageThroughput       float64                                  `json:"average_throughput"`
	TotalBytesProcessed     int64                                    `json:"total_bytes_processed"`
	TotalRecordsProcessed   int64                                    `json:"total_records_processed"`
	AverageTasksPerJob      float64                                  `json:"average_tasks_per_job"`
	TaskCompletionRate      float64                                  `json:"task_completion_rate"`
	NetworkRequestMetrics   NetworkMetrics                           `json:"network_request_metrics"`
	FileOutputMetrics       FileMetrics                              `json:"file_output_metrics"`
	NotificationMetrics     NotificationMetrics                      `json:"notification_metrics"`
	PerformanceByResultType map[entities.ResultType]*TypePerformance `json:"performance_by_result_type"`
}

// NetworkMetrics contains network-related metrics
type NetworkMetrics struct {
	TotalRequests      int64         `json:"total_requests"`
	SuccessfulRequests int64         `json:"successful_requests"`
	FailedRequests     int64         `json:"failed_requests"`
	AverageLatency     time.Duration `json:"average_latency"`
	TotalBytesReceived int64         `json:"total_bytes_received"`
	TotalBytesSent     int64         `json:"total_bytes_sent"`
}

// FileMetrics contains file-related metrics
type FileMetrics struct {
	TotalFiles       int64            `json:"total_files"`
	TotalFileSize    int64            `json:"total_file_size"`
	AverageFileSize  float64          `json:"average_file_size"`
	FilesByType      map[string]int64 `json:"files_by_type"`
	LargestFileSize  int64            `json:"largest_file_size"`
	SmallestFileSize int64            `json:"smallest_file_size"`
}

// NotificationMetrics contains notification-related metrics
type NotificationMetrics struct {
	TotalNotifications      int64            `json:"total_notifications"`
	SuccessfulNotifications int64            `json:"successful_notifications"`
	FailedNotifications     int64            `json:"failed_notifications"`
	NotificationsByType     map[string]int64 `json:"notifications_by_type"`
	AlertsSent              int64            `json:"alerts_sent"`
	AlertsSuccessful        int64            `json:"alerts_successful"`
}

// TypePerformance contains performance metrics for a specific type
type TypePerformance struct {
	Type                 entities.ResultType `json:"type"`
	Count                int64               `json:"count"`
	SuccessRate          float64             `json:"success_rate"`
	AverageExecutionTime time.Duration       `json:"average_execution_time"`
	AverageQualityScore  float64             `json:"average_quality_score"`
	AverageThroughput    float64             `json:"average_throughput"`
}

// ResourceUsageMetrics contains system resource usage metrics
type ResourceUsageMetrics struct {
	TimeRange                 TimeRange                               `json:"time_range"`
	AverageCPUUsage           float64                                 `json:"average_cpu_usage"`
	PeakCPUUsage              float64                                 `json:"peak_cpu_usage"`
	AverageMemoryUsage        int64                                   `json:"average_memory_usage"`
	PeakMemoryUsage           int64                                   `json:"peak_memory_usage"`
	TotalDiskBytesRead        int64                                   `json:"total_disk_bytes_read"`
	TotalDiskBytesWritten     int64                                   `json:"total_disk_bytes_written"`
	TotalNetworkBytesReceived int64                                   `json:"total_network_bytes_received"`
	TotalNetworkBytesSent     int64                                   `json:"total_network_bytes_sent"`
	ResourceEfficiency        map[string]float64                      `json:"resource_efficiency"`
	UsageByJobType            map[entities.JobType]*ResourceTypeUsage `json:"usage_by_job_type"`
}

// ResourceTypeUsage contains resource usage for a specific job type
type ResourceTypeUsage struct {
	JobType            entities.JobType `json:"job_type"`
	AverageCPUUsage    float64          `json:"average_cpu_usage"`
	AverageMemoryUsage int64            `json:"average_memory_usage"`
	AverageDiskIO      int64            `json:"average_disk_io"`
	AverageNetworkIO   int64            `json:"average_network_io"`
	EfficiencyScore    float64          `json:"efficiency_score"`
}

// ErrorAnalytics contains error analysis metrics
type ErrorAnalytics struct {
	TimeRange        TimeRange                  `json:"time_range"`
	TotalErrors      int64                      `json:"total_errors"`
	UniqueErrorCodes int64                      `json:"unique_error_codes"`
	ErrorsByCode     map[string]int64           `json:"errors_by_code"`
	ErrorsByType     map[entities.JobType]int64 `json:"errors_by_type"`
	ErrorsByWorker   map[string]int64           `json:"errors_by_worker"`
	MostCommonErrors []ErrorFrequency           `json:"most_common_errors"`
	ErrorTrend       []ErrorTrendPoint          `json:"error_trend"`
	RecurringErrors  []RecurringError           `json:"recurring_errors"`
	CriticalErrors   []CriticalError            `json:"critical_errors"`
}

// ErrorFrequency represents frequency of a specific error
type ErrorFrequency struct {
	ErrorCode  string    `json:"error_code"`
	Message    string    `json:"message"`
	Count      int64     `json:"count"`
	Percentage float64   `json:"percentage"`
	FirstSeen  time.Time `json:"first_seen"`
	LastSeen   time.Time `json:"last_seen"`
}

// RecurringError represents an error that occurs repeatedly
type RecurringError struct {
	ErrorCode       string             `json:"error_code"`
	Message         string             `json:"message"`
	Occurrences     int64              `json:"occurrences"`
	JobTypes        []entities.JobType `json:"job_types"`
	Workers         []string           `json:"workers"`
	Pattern         string             `json:"pattern"`
	FirstOccurrence time.Time          `json:"first_occurrence"`
	LastOccurrence  time.Time          `json:"last_occurrence"`
}

// CriticalError represents a critical system error
type CriticalError struct {
	ErrorCode  string         `json:"error_code"`
	Message    string         `json:"message"`
	JobID      entities.JobID `json:"job_id"`
	WorkerID   string         `json:"worker_id"`
	Timestamp  time.Time      `json:"timestamp"`
	Severity   string         `json:"severity"`
	Impact     string         `json:"impact"`
	Resolution string         `json:"resolution,omitempty"`
}

// JobTypeStats contains statistics for a specific job type
type JobTypeStats struct {
	JobType              entities.JobType `json:"job_type"`
	TotalJobs            int64            `json:"total_jobs"`
	SuccessfulJobs       int64            `json:"successful_jobs"`
	FailedJobs           int64            `json:"failed_jobs"`
	SuccessRate          float64          `json:"success_rate"`
	AverageExecutionTime time.Duration    `json:"average_execution_time"`
	AverageQualityScore  float64          `json:"average_quality_score"`
	TotalProcessingTime  time.Duration    `json:"total_processing_time"`
	AverageThroughput    float64          `json:"average_throughput"`
	ResourceEfficiency   float64          `json:"resource_efficiency"`
}

// QueuePerformanceStats contains performance statistics for a queue
type QueuePerformanceStats struct {
	QueueName          string        `json:"queue_name"`
	TimeRange          TimeRange     `json:"time_range"`
	TotalJobs          int64         `json:"total_jobs"`
	CompletedJobs      int64         `json:"completed_jobs"`
	FailedJobs         int64         `json:"failed_jobs"`
	AverageWaitTime    time.Duration `json:"average_wait_time"`
	AverageProcessTime time.Duration `json:"average_process_time"`
	ThroughputPerHour  float64       `json:"throughput_per_hour"`
	SuccessRate        float64       `json:"success_rate"`
	QueueUtilization   float64       `json:"queue_utilization"`
	WorkerUtilization  float64       `json:"worker_utilization"`
}

// HourlyStats contains hourly aggregated statistics
type HourlyStats struct {
	Hour                 time.Time     `json:"hour"`
	TotalJobs            int64         `json:"total_jobs"`
	CompletedJobs        int64         `json:"completed_jobs"`
	FailedJobs           int64         `json:"failed_jobs"`
	AverageExecutionTime time.Duration `json:"average_execution_time"`
	ThroughputPerHour    float64       `json:"throughput_per_hour"`
	SuccessRate          float64       `json:"success_rate"`
	ErrorRate            float64       `json:"error_rate"`
}

// DailyStats contains daily aggregated statistics
type DailyStats struct {
	Date                 time.Time                  `json:"date"`
	TotalJobs            int64                      `json:"total_jobs"`
	CompletedJobs        int64                      `json:"completed_jobs"`
	FailedJobs           int64                      `json:"failed_jobs"`
	AverageExecutionTime time.Duration              `json:"average_execution_time"`
	ThroughputPerDay     float64                    `json:"throughput_per_day"`
	SuccessRate          float64                    `json:"success_rate"`
	ErrorRate            float64                    `json:"error_rate"`
	UniqueWorkers        int64                      `json:"unique_workers"`
	JobTypeDistribution  map[entities.JobType]int64 `json:"job_type_distribution"`
}

// QualityMetrics contains job execution quality metrics
type QualityMetrics struct {
	TimeRange                TimeRange                    `json:"time_range"`
	AverageQualityScore      float64                      `json:"average_quality_score"`
	MedianQualityScore       float64                      `json:"median_quality_score"`
	QualityScoreDistribution map[string]int64             `json:"quality_score_distribution"`
	HighQualityJobs          int64                        `json:"high_quality_jobs"`   // Score > 80
	MediumQualityJobs        int64                        `json:"medium_quality_jobs"` // Score 60-80
	LowQualityJobs           int64                        `json:"low_quality_jobs"`    // Score < 60
	QualityTrend             []QualityTrendPoint          `json:"quality_trend"`
	QualityByJobType         map[entities.JobType]float64 `json:"quality_by_job_type"`
	QualityByWorker          map[string]float64           `json:"quality_by_worker"`
}

// QualityTrendPoint represents a point in quality trend analysis
type QualityTrendPoint struct {
	Timestamp    time.Time `json:"timestamp"`
	QualityScore float64   `json:"quality_score"`
	JobCount     int64     `json:"job_count"`
}

// ReliabilityMetrics contains reliability metrics for job execution
type ReliabilityMetrics struct {
	JobType          entities.JobType        `json:"job_type"`
	TimeRange        TimeRange               `json:"time_range"`
	MTBF             time.Duration           `json:"mtbf"` // Mean Time Between Failures
	MTTR             time.Duration           `json:"mttr"` // Mean Time To Recovery
	Availability     float64                 `json:"availability"`
	Reliability      float64                 `json:"reliability"`
	ConsistencyScore float64                 `json:"consistency_score"`
	FailureRate      float64                 `json:"failure_rate"`
	RecoveryRate     float64                 `json:"recovery_rate"`
	ReliabilityTrend []ReliabilityTrendPoint `json:"reliability_trend"`
}

// ReliabilityTrendPoint represents a point in reliability trend analysis
type ReliabilityTrendPoint struct {
	Timestamp        time.Time `json:"timestamp"`
	ReliabilityScore float64   `json:"reliability_score"`
	FailureCount     int64     `json:"failure_count"`
	RecoveryCount    int64     `json:"recovery_count"`
}

// SLAMetrics contains Service Level Agreement metrics
type SLAMetrics struct {
	TimeRange       TimeRange              `json:"time_range"`
	SLATargets      map[string]SLATarget   `json:"sla_targets"`
	SLACompliance   map[string]float64     `json:"sla_compliance"`
	SLAViolations   []SLAViolation         `json:"sla_violations"`
	ResponseTimeSLA ResponseTimeSLAMetrics `json:"response_time_sla"`
	AvailabilitySLA AvailabilitySLAMetrics `json:"availability_sla"`
	ThroughputSLA   ThroughputSLAMetrics   `json:"throughput_sla"`
}

// SLATarget represents an SLA target
type SLATarget struct {
	Name      string        `json:"name"`
	Target    float64       `json:"target"`
	Actual    float64       `json:"actual"`
	Met       bool          `json:"met"`
	Threshold time.Duration `json:"threshold,omitempty"`
}

// SLAViolation represents an SLA violation
type SLAViolation struct {
	Type      string         `json:"type"`
	Target    float64        `json:"target"`
	Actual    float64        `json:"actual"`
	Timestamp time.Time      `json:"timestamp"`
	Duration  time.Duration  `json:"duration"`
	Severity  string         `json:"severity"`
	JobID     entities.JobID `json:"job_id,omitempty"`
}

// ResponseTimeSLAMetrics contains response time SLA metrics
type ResponseTimeSLAMetrics struct {
	Target          time.Duration `json:"target"`
	P95ResponseTime time.Duration `json:"p95_response_time"`
	P99ResponseTime time.Duration `json:"p99_response_time"`
	ComplianceRate  float64       `json:"compliance_rate"`
	ViolationCount  int64         `json:"violation_count"`
}

// AvailabilitySLAMetrics contains availability SLA metrics
type AvailabilitySLAMetrics struct {
	Target        float64       `json:"target"`
	Actual        float64       `json:"actual"`
	Uptime        time.Duration `json:"uptime"`
	Downtime      time.Duration `json:"downtime"`
	IncidentCount int64         `json:"incident_count"`
}

// ThroughputSLAMetrics contains throughput SLA metrics
type ThroughputSLAMetrics struct {
	Target         float64 `json:"target"`
	Actual         float64 `json:"actual"`
	PeakThroughput float64 `json:"peak_throughput"`
	MinThroughput  float64 `json:"min_throughput"`
	ComplianceRate float64 `json:"compliance_rate"`
}

// TrendDataPoint represents a data point in performance trends
type TrendDataPoint struct {
	Timestamp      time.Time     `json:"timestamp"`
	ExecutionTime  time.Duration `json:"execution_time"`
	ThroughputRate float64       `json:"throughput_rate"`
	SuccessRate    float64       `json:"success_rate"`
	QualityScore   float64       `json:"quality_score"`
	JobCount       int64         `json:"job_count"`
}

// ErrorTrendPoint represents a data point in error trends
type ErrorTrendPoint struct {
	Timestamp    time.Time `json:"timestamp"`
	ErrorCount   int64     `json:"error_count"`
	ErrorRate    float64   `json:"error_rate"`
	UniqueErrors int64     `json:"unique_errors"`
}

// ResourceTrendPoint represents a data point in resource usage trends
type ResourceTrendPoint struct {
	Timestamp   time.Time `json:"timestamp"`
	CPUUsage    float64   `json:"cpu_usage"`
	MemoryUsage int64     `json:"memory_usage"`
	DiskIO      int64     `json:"disk_io"`
	NetworkIO   int64     `json:"network_io"`
	ActiveJobs  int64     `json:"active_jobs"`
}
