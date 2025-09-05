package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/agent-registry-service/domain/entities"
)

// HeartbeatRepository defines the contract for heartbeat data persistence
// ULTRATHINK: Enterprise heartbeat repository with real-time monitoring capabilities
type HeartbeatRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, heartbeat *entities.HeartbeatRecord) error
	GetByID(ctx context.Context, id entities.HeartbeatID) (*entities.HeartbeatRecord, error)
	Update(ctx context.Context, heartbeat *entities.HeartbeatRecord) error
	Delete(ctx context.Context, id entities.HeartbeatID) error

	// Batch operations
	CreateBatch(ctx context.Context, heartbeats []*entities.HeartbeatRecord) error
	GetByIDs(ctx context.Context, ids []entities.HeartbeatID) ([]*entities.HeartbeatRecord, error)
	UpdateBatch(ctx context.Context, heartbeats []*entities.HeartbeatRecord) error
	DeleteBatch(ctx context.Context, ids []entities.HeartbeatID) error

	// Query operations
	List(ctx context.Context, opts HeartbeatListOptions) (*HeartbeatListResult, error)
	Search(ctx context.Context, query string, opts HeartbeatSearchOptions) ([]*entities.HeartbeatRecord, error)
	Count(ctx context.Context, opts HeartbeatCountOptions) (int64, error)

	// Agent-based queries
	GetByAgentID(ctx context.Context, agentID entities.AgentID, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetByAgentIDs(ctx context.Context, agentIDs []entities.AgentID, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetLatestByAgentID(ctx context.Context, agentID entities.AgentID) (*entities.HeartbeatRecord, error)
	GetLatestByAgentIDs(ctx context.Context, agentIDs []entities.AgentID) (map[entities.AgentID]*entities.HeartbeatRecord, error)
	GetRecentByAgentID(ctx context.Context, agentID entities.AgentID, limit int) ([]*entities.HeartbeatRecord, error)
	GetFirstHeartbeat(ctx context.Context, agentID entities.AgentID) (*entities.HeartbeatRecord, error)

	// Status-based queries
	GetByStatus(ctx context.Context, status entities.HeartbeatStatus, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetSuccessfulHeartbeats(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*entities.HeartbeatRecord, error)
	GetFailedHeartbeats(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*entities.HeartbeatRecord, error)
	GetTimeoutHeartbeats(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*entities.HeartbeatRecord, error)
	GetDegradedHeartbeats(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*entities.HeartbeatRecord, error)

	// Time-based queries
	GetByTimeRange(ctx context.Context, from, to time.Time, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetInLastMinutes(ctx context.Context, minutes int, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetInLastHours(ctx context.Context, hours int, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetInLastDays(ctx context.Context, days int, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetOlderThan(ctx context.Context, olderThan time.Time, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)

	// Health and performance queries
	GetByHealthScore(ctx context.Context, minScore, maxScore int, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetHealthyHeartbeats(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*entities.HeartbeatRecord, error)
	GetUnhealthyHeartbeats(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*entities.HeartbeatRecord, error)
	GetCriticalHeartbeats(ctx context.Context, from, to time.Time) ([]*entities.HeartbeatRecord, error)
	GetByResponseTimeRange(ctx context.Context, minMs, maxMs int64, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)

	// Alert and monitoring queries
	GetByAlertLevel(ctx context.Context, alertLevel string, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetWithTriggeredAlerts(ctx context.Context, alertName string, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetWithUnacknowledgedAlerts(ctx context.Context, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetSecurityEvents(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*entities.HeartbeatRecord, error)
	GetConsecutiveFailures(ctx context.Context, agentID entities.AgentID, minConsecutive int) ([]*entities.HeartbeatRecord, error)

	// Environment and location queries
	GetByEnvironment(ctx context.Context, environment string, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetByLocation(ctx context.Context, location string, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetByTag(ctx context.Context, key, value string, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)
	GetByTags(ctx context.Context, tags map[string]string, opts HeartbeatListOptions) ([]*entities.HeartbeatRecord, error)

	// Metrics and analytics queries
	GetMetrics(ctx context.Context, agentID entities.AgentID, metricName string, from, to time.Time) ([]MetricPoint, error)
	GetAggregatedMetrics(ctx context.Context, agentIDs []entities.AgentID, metricName string, from, to time.Time, aggregation string) ([]AggregatedMetricPoint, error)
	GetResourceUtilization(ctx context.Context, agentID entities.AgentID, from, to time.Time) (*ResourceUtilization, error)
	GetPerformanceTrends(ctx context.Context, agentID entities.AgentID, from, to time.Time) (*PerformanceTrends, error)

	// Statistical analysis
	GetHeartbeatStats(ctx context.Context, agentID entities.AgentID, from, to time.Time) (*HeartbeatStats, error)
	GetAggregatedStats(ctx context.Context, agentIDs []entities.AgentID, from, to time.Time) (*AggregatedHeartbeatStats, error)
	GetAvailabilityStats(ctx context.Context, agentID entities.AgentID, from, to time.Time) (*AvailabilityStats, error)
	GetHealthTrends(ctx context.Context, agentID entities.AgentID, from, to time.Time) (*HealthTrends, error)
	GetResponseTimeTrends(ctx context.Context, agentID entities.AgentID, from, to time.Time) (*ResponseTimeTrends, error)

	// Comparison and analysis
	CompareAgentHealth(ctx context.Context, agentID1, agentID2 entities.AgentID, from, to time.Time) (*HealthComparison, error)
	GetTopPerformingAgents(ctx context.Context, limit int, from, to time.Time) ([]*AgentPerformanceRanking, error)
	GetBottomPerformingAgents(ctx context.Context, limit int, from, to time.Time) ([]*AgentPerformanceRanking, error)
	AnalyzeHeartbeatPatterns(ctx context.Context, agentID entities.AgentID, from, to time.Time) (*HeartbeatPatternAnalysis, error)

	// Real-time and streaming
	GetLatestHeartbeats(ctx context.Context, limit int) ([]*entities.HeartbeatRecord, error)
	GetRecentFailures(ctx context.Context, since time.Duration) ([]*entities.HeartbeatRecord, error)
	GetActiveAlerts(ctx context.Context) ([]*entities.HeartbeatRecord, error)
	StreamHeartbeats(ctx context.Context, agentID entities.AgentID) (<-chan *entities.HeartbeatRecord, error)
	StreamHealthChanges(ctx context.Context) (<-chan *HealthChange, error)

	// Data management and cleanup
	CleanupOldHeartbeats(ctx context.Context, olderThan time.Time) (int64, error)
	ArchiveHeartbeats(ctx context.Context, ids []entities.HeartbeatID) error
	CompactHeartbeatData(ctx context.Context, agentID entities.AgentID, olderThan time.Time, interval time.Duration) error
	PurgeHeartbeats(ctx context.Context, ids []entities.HeartbeatID) error

	// GDPR and compliance
	ExportHeartbeatData(ctx context.Context, agentID entities.AgentID) (*HeartbeatDataExport, error)
	AnonymizeHeartbeatData(ctx context.Context, agentID entities.AgentID) error
	GetDataRetentionCandidates(ctx context.Context, policy HeartbeatRetentionPolicy) ([]*entities.HeartbeatRecord, error)
	ApplyRetentionPolicy(ctx context.Context, policy HeartbeatRetentionPolicy) (int64, error)

	// Anomaly detection and alerts
	DetectAnomalies(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*HeartbeatAnomaly, error)
	GetAnomalies(ctx context.Context, agentID entities.AgentID, from, to time.Time) ([]*HeartbeatAnomaly, error)
	CreateAnomalyAlert(ctx context.Context, anomaly *HeartbeatAnomaly) error
	GetSLAViolations(ctx context.Context, agentID entities.AgentID, from, to time.Time, threshold float64) ([]*SLAViolation, error)

	// Forecasting and prediction
	PredictAgentHealth(ctx context.Context, agentID entities.AgentID, forecastDays int) (*HealthForecast, error)
	CalculateHealthScore(ctx context.Context, agentID entities.AgentID, at time.Time) (int, error)
	EstimateDowntime(ctx context.Context, agentID entities.AgentID, from, to time.Time) (time.Duration, error)
}

// HeartbeatListOptions defines options for listing heartbeats
type HeartbeatListOptions struct {
	Limit          int                       `json:"limit"`
	Offset         int                       `json:"offset"`
	SortBy         string                    `json:"sort_by"`
	SortOrder      string                    `json:"sort_order"`
	AgentID        *entities.AgentID         `json:"agent_id,omitempty"`
	Status         *entities.HeartbeatStatus `json:"status,omitempty"`
	HealthScore    *HealthScoreRange         `json:"health_score,omitempty"`
	ResponseTime   *ResponseTimeRange        `json:"response_time,omitempty"`
	AlertLevel     *string                   `json:"alert_level,omitempty"`
	Environment    *string                   `json:"environment,omitempty"`
	Location       *string                   `json:"location,omitempty"`
	Tags           map[string]string         `json:"tags,omitempty"`
	TimestampFrom  *time.Time                `json:"timestamp_from,omitempty"`
	TimestampTo    *time.Time                `json:"timestamp_to,omitempty"`
	IncludeMetrics bool                      `json:"include_metrics"`
	IncludeAlerts  bool                      `json:"include_alerts"`
	Filters        map[string]interface{}    `json:"filters,omitempty"`
}

// HealthScoreRange defines health score filtering range
type HealthScoreRange struct {
	Min *int `json:"min,omitempty"`
	Max *int `json:"max,omitempty"`
}

// ResponseTimeRange defines response time filtering range
type ResponseTimeRange struct {
	MinMs *int64 `json:"min_ms,omitempty"`
	MaxMs *int64 `json:"max_ms,omitempty"`
}

// HeartbeatSearchOptions defines options for heartbeat search
type HeartbeatSearchOptions struct {
	Limit          int      `json:"limit"`
	Offset         int      `json:"offset"`
	Fields         []string `json:"fields,omitempty"` // Fields to search in
	Exact          bool     `json:"exact"`            // Exact match vs fuzzy search
	CaseSensitive  bool     `json:"case_sensitive"`   // Case sensitive search
	IncludeMetrics bool     `json:"include_metrics"`  // Include metrics in search
}

// HeartbeatCountOptions defines options for counting heartbeats
type HeartbeatCountOptions struct {
	AgentID       *entities.AgentID         `json:"agent_id,omitempty"`
	Status        *entities.HeartbeatStatus `json:"status,omitempty"`
	HealthScore   *HealthScoreRange         `json:"health_score,omitempty"`
	ResponseTime  *ResponseTimeRange        `json:"response_time,omitempty"`
	AlertLevel    *string                   `json:"alert_level,omitempty"`
	Environment   *string                   `json:"environment,omitempty"`
	Location      *string                   `json:"location,omitempty"`
	Tags          map[string]string         `json:"tags,omitempty"`
	TimestampFrom *time.Time                `json:"timestamp_from,omitempty"`
	TimestampTo   *time.Time                `json:"timestamp_to,omitempty"`
}

// HeartbeatListResult contains paginated heartbeat results
type HeartbeatListResult struct {
	Heartbeats []*entities.HeartbeatRecord `json:"heartbeats"`
	Total      int64                       `json:"total"`
	Limit      int                         `json:"limit"`
	Offset     int                         `json:"offset"`
	HasMore    bool                        `json:"has_more"`
	NextCursor string                      `json:"next_cursor,omitempty"`
}

// MetricPoint represents a single metric data point
type MetricPoint struct {
	Timestamp time.Time        `json:"timestamp"`
	Value     float64          `json:"value"`
	AgentID   entities.AgentID `json:"agent_id"`
}

// AggregatedMetricPoint represents an aggregated metric data point
type AggregatedMetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Count     int64     `json:"count"`
	Min       float64   `json:"min"`
	Max       float64   `json:"max"`
	StdDev    float64   `json:"std_dev"`
}

// ResourceUtilization represents resource utilization over time
type ResourceUtilization struct {
	AgentID     entities.AgentID `json:"agent_id"`
	Period      Period           `json:"period"`
	CPUUsage    []MetricPoint    `json:"cpu_usage"`
	MemoryUsage []MetricPoint    `json:"memory_usage"`
	DiskUsage   []MetricPoint    `json:"disk_usage"`
	NetworkRx   []MetricPoint    `json:"network_rx"`
	NetworkTx   []MetricPoint    `json:"network_tx"`
	LoadAverage []MetricPoint    `json:"load_average"`
}

// PerformanceTrends represents performance trends over time
type PerformanceTrends struct {
	AgentID        entities.AgentID `json:"agent_id"`
	Period         Period           `json:"period"`
	ResponseTimes  []MetricPoint    `json:"response_times"`
	Throughput     []MetricPoint    `json:"throughput"`
	ErrorRates     []MetricPoint    `json:"error_rates"`
	HealthScores   []MetricPoint    `json:"health_scores"`
	Availability   []MetricPoint    `json:"availability"`
	TrendDirection string           `json:"trend_direction"` // improving, degrading, stable
	Correlation    float64          `json:"correlation"`
}

// HeartbeatStats contains heartbeat statistics for an agent
type HeartbeatStats struct {
	AgentID              entities.AgentID `json:"agent_id"`
	Period               Period           `json:"period"`
	TotalHeartbeats      int64            `json:"total_heartbeats"`
	SuccessfulHeartbeats int64            `json:"successful_heartbeats"`
	FailedHeartbeats     int64            `json:"failed_heartbeats"`
	TimeoutHeartbeats    int64            `json:"timeout_heartbeats"`
	DegradedHeartbeats   int64            `json:"degraded_heartbeats"`
	SuccessRate          float64          `json:"success_rate_percent"`
	FailureRate          float64          `json:"failure_rate_percent"`
	AverageResponseTime  float64          `json:"average_response_time_ms"`
	MedianResponseTime   float64          `json:"median_response_time_ms"`
	P95ResponseTime      float64          `json:"p95_response_time_ms"`
	P99ResponseTime      float64          `json:"p99_response_time_ms"`
	AverageHealthScore   float64          `json:"average_health_score"`
	MinHealthScore       int              `json:"min_health_score"`
	MaxHealthScore       int              `json:"max_health_score"`
	UptimePercentage     float64          `json:"uptime_percentage"`
	TotalDowntime        time.Duration    `json:"total_downtime"`
	LastCalculated       time.Time        `json:"last_calculated"`
}

// AggregatedHeartbeatStats contains aggregated statistics across multiple agents
type AggregatedHeartbeatStats struct {
	AgentIDs             []entities.AgentID `json:"agent_ids"`
	Period               Period             `json:"period"`
	TotalAgents          int                `json:"total_agents"`
	ActiveAgents         int                `json:"active_agents"`
	TotalHeartbeats      int64              `json:"total_heartbeats"`
	SuccessfulHeartbeats int64              `json:"successful_heartbeats"`
	FailedHeartbeats     int64              `json:"failed_heartbeats"`
	AverageSuccessRate   float64            `json:"average_success_rate_percent"`
	AverageResponseTime  float64            `json:"average_response_time_ms"`
	AverageHealthScore   float64            `json:"average_health_score"`
	AverageUptime        float64            `json:"average_uptime_percentage"`
	HealthyAgents        int                `json:"healthy_agents"`
	UnhealthyAgents      int                `json:"unhealthy_agents"`
	CriticalAgents       int                `json:"critical_agents"`
	LastCalculated       time.Time          `json:"last_calculated"`
}

// AvailabilityStats contains availability statistics
type AvailabilityStats struct {
	AgentID             entities.AgentID `json:"agent_id"`
	Period              Period           `json:"period"`
	TotalTime           time.Duration    `json:"total_time"`
	Uptime              time.Duration    `json:"uptime"`
	Downtime            time.Duration    `json:"downtime"`
	AvailabilityPercent float64          `json:"availability_percent"`
	MTBF                time.Duration    `json:"mtbf"` // Mean Time Between Failures
	MTTR                time.Duration    `json:"mttr"` // Mean Time To Recovery
	OutageCount         int              `json:"outage_count"`
	SLATarget           float64          `json:"sla_target_percent"`
	SLAAchieved         bool             `json:"sla_achieved"`
	SLAViolations       int              `json:"sla_violations"`
}

// HealthTrends contains health trend analysis
type HealthTrends struct {
	AgentID         entities.AgentID `json:"agent_id"`
	Period          Period           `json:"period"`
	HealthScores    []MetricPoint    `json:"health_scores"`
	TrendDirection  string           `json:"trend_direction"` // improving, degrading, stable
	TrendSlope      float64          `json:"trend_slope"`
	Volatility      float64          `json:"volatility"`
	PredictedHealth int              `json:"predicted_health_score"`
	ConfidenceLevel float64          `json:"confidence_level"`
	AlertsTriggered int              `json:"alerts_triggered"`
	RecoveryTime    time.Duration    `json:"average_recovery_time"`
}

// ResponseTimeTrends contains response time trend analysis
type ResponseTimeTrends struct {
	AgentID         entities.AgentID `json:"agent_id"`
	Period          Period           `json:"period"`
	ResponseTimes   []MetricPoint    `json:"response_times"`
	AverageResponse float64          `json:"average_response_time_ms"`
	MedianResponse  float64          `json:"median_response_time_ms"`
	P95Response     float64          `json:"p95_response_time_ms"`
	P99Response     float64          `json:"p99_response_time_ms"`
	TrendDirection  string           `json:"trend_direction"`
	TrendSlope      float64          `json:"trend_slope"`
	Volatility      float64          `json:"volatility"`
	SLAThreshold    float64          `json:"sla_threshold_ms"`
	SLAViolations   int              `json:"sla_violations"`
}

// HealthComparison contains comparison between two agents' health
type HealthComparison struct {
	Agent1ID         entities.AgentID `json:"agent1_id"`
	Agent2ID         entities.AgentID `json:"agent2_id"`
	Period           Period           `json:"period"`
	Agent1Stats      HeartbeatStats   `json:"agent1_stats"`
	Agent2Stats      HeartbeatStats   `json:"agent2_stats"`
	HealthScoreDiff  float64          `json:"health_score_difference"`
	UptimeDiff       float64          `json:"uptime_difference_percent"`
	ResponseTimeDiff float64          `json:"response_time_difference_ms"`
	ReliabilityScore float64          `json:"reliability_score"`
	Recommendation   string           `json:"recommendation"`
}

// AgentPerformanceRanking represents an agent's performance ranking
type AgentPerformanceRanking struct {
	Rank             int              `json:"rank"`
	AgentID          entities.AgentID `json:"agent_id"`
	AgentName        string           `json:"agent_name"`
	HealthScore      float64          `json:"health_score"`
	UptimePercent    float64          `json:"uptime_percent"`
	ResponseTimeMs   float64          `json:"response_time_ms"`
	SuccessRate      float64          `json:"success_rate_percent"`
	PerformanceScore float64          `json:"performance_score"`
}

// HeartbeatPatternAnalysis contains pattern analysis results
type HeartbeatPatternAnalysis struct {
	AgentID          entities.AgentID   `json:"agent_id"`
	Period           Period             `json:"period"`
	Pattern          string             `json:"pattern"` // regular, irregular, cyclical, declining
	Regularity       float64            `json:"regularity_score"`
	Seasonality      []SeasonalPattern  `json:"seasonality"`
	Anomalies        []HeartbeatAnomaly `json:"anomalies"`
	PredictedPattern string             `json:"predicted_pattern"`
	Confidence       float64            `json:"confidence_level"`
}

// SeasonalPattern represents a seasonal pattern in heartbeats
type SeasonalPattern struct {
	Type        string    `json:"type"`        // daily, weekly, monthly
	Strength    float64   `json:"strength"`    // Pattern strength 0-1
	Peak        time.Time `json:"peak_time"`   // Peak time
	Trough      time.Time `json:"trough_time"` // Trough time
	Description string    `json:"description"`
}

// HealthChange represents a health status change event
type HealthChange struct {
	AgentID       entities.AgentID `json:"agent_id"`
	Timestamp     time.Time        `json:"timestamp"`
	OldScore      int              `json:"old_health_score"`
	NewScore      int              `json:"new_health_score"`
	ChangeType    string           `json:"change_type"` // improvement, degradation
	Severity      string           `json:"severity"`    // minor, major, critical
	Reason        string           `json:"reason"`
	AlertRequired bool             `json:"alert_required"`
}

// HeartbeatDataExport contains all heartbeat data for GDPR export
type HeartbeatDataExport struct {
	AgentID          entities.AgentID            `json:"agent_id"`
	HeartbeatRecords []*entities.HeartbeatRecord `json:"heartbeat_records"`
	Statistics       HeartbeatStats              `json:"statistics"`
	Trends           PerformanceTrends           `json:"trends"`
	Anomalies        []HeartbeatAnomaly          `json:"anomalies"`
	Alerts           []HeartbeatAlert            `json:"alerts"`
	ExportedAt       time.Time                   `json:"exported_at"`
	RequestedBy      string                      `json:"requested_by"`
	Period           Period                      `json:"period"`
}

// HeartbeatRetentionPolicy defines retention rules for heartbeat data
type HeartbeatRetentionPolicy struct {
	RealTimeRetention time.Duration `json:"real_time_retention"` // Keep detailed data
	HourlyRetention   time.Duration `json:"hourly_retention"`    // Keep hourly aggregates
	DailyRetention    time.Duration `json:"daily_retention"`     // Keep daily aggregates
	MonthlyRetention  time.Duration `json:"monthly_retention"`   // Keep monthly aggregates
	FailureRetention  time.Duration `json:"failure_retention"`   // Keep failures longer
	AlertRetention    time.Duration `json:"alert_retention"`     // Keep alert data
	MetricsRetention  time.Duration `json:"metrics_retention"`   // Keep detailed metrics
	AnonymizeAfter    time.Duration `json:"anonymize_after"`     // Anonymize personal data
	HardDeleteAfter   time.Duration `json:"hard_delete_after"`   // Hard delete everything
}

// HeartbeatAnomaly represents an anomaly detected in heartbeat data
type HeartbeatAnomaly struct {
	ID            string           `json:"id"`
	AgentID       entities.AgentID `json:"agent_id"`
	DetectedAt    time.Time        `json:"detected_at"`
	AnomalyType   string           `json:"anomaly_type"` // spike, drop, outlier, pattern_break
	Severity      string           `json:"severity"`     // low, medium, high, critical
	Description   string           `json:"description"`
	Value         float64          `json:"value"`
	ExpectedValue float64          `json:"expected_value"`
	Deviation     float64          `json:"deviation"`
	Duration      time.Duration    `json:"duration"`
	Resolved      bool             `json:"resolved"`
	ResolvedAt    *time.Time       `json:"resolved_at,omitempty"`
	ActionTaken   string           `json:"action_taken,omitempty"`
}

// SLAViolation represents an SLA violation
type SLAViolation struct {
	ID          string           `json:"id"`
	AgentID     entities.AgentID `json:"agent_id"`
	ViolatedAt  time.Time        `json:"violated_at"`
	SLAType     string           `json:"sla_type"` // availability, response_time, health_score
	Threshold   float64          `json:"threshold"`
	ActualValue float64          `json:"actual_value"`
	Severity    string           `json:"severity"`
	Duration    time.Duration    `json:"duration"`
	Impact      string           `json:"impact"`
	Resolved    bool             `json:"resolved"`
	ResolvedAt  *time.Time       `json:"resolved_at,omitempty"`
}

// HealthForecast represents a health forecast prediction
type HealthForecast struct {
	AgentID          entities.AgentID `json:"agent_id"`
	ForecastDate     time.Time        `json:"forecast_date"`
	ForecastDays     int              `json:"forecast_days"`
	PredictedHealth  []MetricPoint    `json:"predicted_health_scores"`
	ConfidenceBands  []ConfidenceBand `json:"confidence_bands"`
	TrendDirection   string           `json:"trend_direction"`
	RiskLevel        string           `json:"risk_level"`
	Recommendations  []string         `json:"recommendations"`
	ModelAccuracy    float64          `json:"model_accuracy"`
	LastTrainingDate time.Time        `json:"last_training_date"`
}

// ConfidenceBand represents confidence intervals for predictions
type ConfidenceBand struct {
	Timestamp time.Time `json:"timestamp"`
	Lower     float64   `json:"lower_bound"`
	Upper     float64   `json:"upper_bound"`
	Width     float64   `json:"band_width"`
}

// HeartbeatAlert represents an alert generated from heartbeat data
type HeartbeatAlert struct {
	ID              string                 `json:"id"`
	AgentID         entities.AgentID       `json:"agent_id"`
	AlertType       string                 `json:"alert_type"`
	Severity        string                 `json:"severity"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	TriggeredAt     time.Time              `json:"triggered_at"`
	Acknowledged    bool                   `json:"acknowledged"`
	AcknowledgedAt  *time.Time             `json:"acknowledged_at,omitempty"`
	AcknowledgedBy  string                 `json:"acknowledged_by,omitempty"`
	Resolved        bool                   `json:"resolved"`
	ResolvedAt      *time.Time             `json:"resolved_at,omitempty"`
	Resolution      string                 `json:"resolution,omitempty"`
	EscalationLevel int                    `json:"escalation_level"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}
