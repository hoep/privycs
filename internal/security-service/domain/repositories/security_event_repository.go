package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/security-service/domain/entities"
)

// SecurityEventRepository defines the interface for security event persistence operations
type SecurityEventRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, event *entities.SecurityEvent) error
	GetByID(ctx context.Context, id entities.SecurityEventID) (*entities.SecurityEvent, error)
	Update(ctx context.Context, event *entities.SecurityEvent) error
	Delete(ctx context.Context, id entities.SecurityEventID) error

	// Batch Operations
	CreateBatch(ctx context.Context, events []*entities.SecurityEvent) error
	GetByIDs(ctx context.Context, ids []entities.SecurityEventID) ([]*entities.SecurityEvent, error)
	UpdateBatch(ctx context.Context, events []*entities.SecurityEvent) error
	DeleteBatch(ctx context.Context, ids []entities.SecurityEventID) error

	// Query Operations
	List(ctx context.Context, opts EventListOptions) (*SecurityEventListResult, error)
	Search(ctx context.Context, query string, opts EventSearchOptions) (*SecurityEventListResult, error)
	Count(ctx context.Context, filters map[string]interface{}) (int64, error)

	// Type and Severity Filtering
	GetByType(ctx context.Context, eventType entities.EventType, opts EventListOptions) (*SecurityEventListResult, error)
	GetBySeverity(ctx context.Context, severity entities.Severity, opts EventListOptions) (*SecurityEventListResult, error)
	GetByThreatLevel(ctx context.Context, threatLevel entities.ThreatLevel, opts EventListOptions) (*SecurityEventListResult, error)
	GetHighPriorityEvents(ctx context.Context, opts EventListOptions) (*SecurityEventListResult, error)
	GetCriticalEvents(ctx context.Context, opts EventListOptions) (*SecurityEventListResult, error)

	// Status and Lifecycle Management
	GetByStatus(ctx context.Context, status entities.EventStatus, opts EventListOptions) (*SecurityEventListResult, error)
	GetActiveEvents(ctx context.Context) ([]*entities.SecurityEvent, error)
	GetUnassignedEvents(ctx context.Context) ([]*entities.SecurityEvent, error)
	GetOverdueEvents(ctx context.Context, overdueThreshold time.Duration) ([]*entities.SecurityEvent, error)
	AssignEvent(ctx context.Context, id entities.SecurityEventID, assignedTo, assignedBy string) error
	AcknowledgeEvent(ctx context.Context, id entities.SecurityEventID, acknowledgedBy string) error
	ResolveEvent(ctx context.Context, id entities.SecurityEventID, resolvedBy, resolution string) error
	CloseEvent(ctx context.Context, id entities.SecurityEventID, closedBy string) error

	// Time-based Filtering
	GetByTimeRange(ctx context.Context, from, to time.Time, opts EventListOptions) (*SecurityEventListResult, error)
	GetRecentEvents(ctx context.Context, duration time.Duration) ([]*entities.SecurityEvent, error)
	GetEventsForToday(ctx context.Context) ([]*entities.SecurityEvent, error)
	GetEventsForPeriod(ctx context.Context, period string) ([]*entities.SecurityEvent, error) // "hour", "day", "week", "month"

	// Source and Target Filtering
	GetBySource(ctx context.Context, source entities.EventSource, opts EventListOptions) (*SecurityEventListResult, error)
	GetBySourceIP(ctx context.Context, sourceIP string, opts EventListOptions) (*SecurityEventListResult, error)
	GetBySourceType(ctx context.Context, sourceType string, opts EventListOptions) (*SecurityEventListResult, error)
	GetByTarget(ctx context.Context, target entities.EventTarget, opts EventListOptions) (*SecurityEventListResult, error)
	GetByUserID(ctx context.Context, userID string, opts EventListOptions) (*SecurityEventListResult, error)

	// Correlation and Grouping
	GetByCorrelationID(ctx context.Context, correlationID string) ([]*entities.SecurityEvent, error)
	GetByGroupID(ctx context.Context, groupID string) ([]*entities.SecurityEvent, error)
	GetChildEvents(ctx context.Context, parentEventID string) ([]*entities.SecurityEvent, error)
	CreateEventGroup(ctx context.Context, groupRequest *EventGroupRequest) (*EventGroup, error)
	UpdateEventGroup(ctx context.Context, groupID string, events []entities.SecurityEventID) error
	GetEventGroups(ctx context.Context, opts EventListOptions) (*EventGroupListResult, error)

	// Threat Intelligence and Analysis
	GetByIOCs(ctx context.Context, iocs []string) ([]*entities.SecurityEvent, error)
	GetByTTPs(ctx context.Context, ttps []string) ([]*entities.SecurityEvent, error)
	GetByCVEs(ctx context.Context, cves []string) ([]*entities.SecurityEvent, error)
	GetByMITREAttack(ctx context.Context, techniques []string) ([]*entities.SecurityEvent, error)
	GetByThreatActor(ctx context.Context, threatActor string) ([]*entities.SecurityEvent, error)
	UpdateThreatIndicators(ctx context.Context, id entities.SecurityEventID, indicators entities.ThreatIndicators) error

	// Risk and Scoring
	GetByRiskScore(ctx context.Context, minScore, maxScore int, opts EventListOptions) (*SecurityEventListResult, error)
	GetByConfidence(ctx context.Context, minConfidence int, opts EventListOptions) (*SecurityEventListResult, error)
	UpdateRiskScore(ctx context.Context, id entities.SecurityEventID, riskScore int, reason string) error
	RecalculateRiskScores(ctx context.Context, criteria *RiskScoringCriteria) (int64, error)

	// Pattern Detection and Analysis
	DetectPatterns(ctx context.Context, criteria *PatternDetectionCriteria) ([]*EventPattern, error)
	GetAnomalousEvents(ctx context.Context, threshold float64) ([]*entities.SecurityEvent, error)
	FindSimilarEvents(ctx context.Context, eventID entities.SecurityEventID, similarity float64) ([]*entities.SecurityEvent, error)
	GetEventSequences(ctx context.Context, sequenceCriteria *SequenceCriteria) ([]*EventSequence, error)

	// Response and Remediation
	AddResponseAction(ctx context.Context, eventID entities.SecurityEventID, action string) error
	GetResponseActions(ctx context.Context, eventID entities.SecurityEventID) ([]string, error)
	AddRemediationStep(ctx context.Context, eventID entities.SecurityEventID, step string) error
	GetRemediationSteps(ctx context.Context, eventID entities.SecurityEventID) ([]string, error)
	RecordAutomatedAction(ctx context.Context, eventID entities.SecurityEventID, action, result string) error

	// Compliance and Regulatory
	GetComplianceViolations(ctx context.Context, from, to time.Time) ([]*entities.SecurityEvent, error)
	GetEventsByRegulation(ctx context.Context, regulation string, opts EventListOptions) (*SecurityEventListResult, error)
	GenerateComplianceReport(ctx context.Context, reportType string, from, to time.Time) (*ComplianceReport, error)
	MarkComplianceReviewed(ctx context.Context, eventID entities.SecurityEventID, reviewedBy string) error

	// Statistics and Metrics
	GetEventStatistics(ctx context.Context, from, to time.Time) (*EventStatistics, error)
	GetTrendAnalysis(ctx context.Context, metric string, period string, duration time.Duration) (*TrendAnalysis, error)
	GetTopEventTypes(ctx context.Context, from, to time.Time, limit int) ([]*EventTypeStat, error)
	GetTopSources(ctx context.Context, from, to time.Time, limit int) ([]*EventSourceStat, error)
	GetResponseTimeMetrics(ctx context.Context, from, to time.Time) (*ResponseTimeMetrics, error)
	GetSeverityDistribution(ctx context.Context, from, to time.Time) (map[entities.Severity]int64, error)

	// Performance and Optimization
	GetPerformanceMetrics(ctx context.Context, from, to time.Time) (*EventPerformanceMetrics, error)
	OptimizeQueries(ctx context.Context) (*QueryOptimizationResult, error)
	GetSlowQueries(ctx context.Context) ([]*SlowQuery, error)

	// Notification and Alerting
	GetNotificationLog(ctx context.Context, eventID entities.SecurityEventID) ([]*entities.NotificationLog, error)
	RecordNotification(ctx context.Context, eventID entities.SecurityEventID, notification entities.NotificationLog) error
	GetPendingNotifications(ctx context.Context) ([]*PendingNotification, error)
	MarkNotificationSent(ctx context.Context, notificationID string) error

	// External Integration
	GetExternalReferences(ctx context.Context, eventID entities.SecurityEventID) ([]*entities.ExternalReference, error)
	AddExternalReference(ctx context.Context, eventID entities.SecurityEventID, reference entities.ExternalReference) error
	SyncWithSIEM(ctx context.Context, siemConfig *SIEMConfig) (*SyncResult, error)
	ExportToSIEM(ctx context.Context, events []entities.SecurityEventID, siemConfig *SIEMConfig) (*ExportResult, error)

	// Audit Trail
	GetAuditTrail(ctx context.Context, eventID entities.SecurityEventID) ([]*entities.AuditEntry, error)
	RecordAuditEntry(ctx context.Context, eventID entities.SecurityEventID, action, userID string) error
	GetUserActivity(ctx context.Context, userID string, from, to time.Time) ([]*UserActivityRecord, error)

	// Tag and Metadata Management
	GetByTags(ctx context.Context, tags []string, matchAll bool) ([]*entities.SecurityEvent, error)
	AddTag(ctx context.Context, eventID entities.SecurityEventID, tag string) error
	RemoveTag(ctx context.Context, eventID entities.SecurityEventID, tag string) error
	GetTagCloud(ctx context.Context) (map[string]int, error)
	SetLabel(ctx context.Context, eventID entities.SecurityEventID, key, value string) error
	GetLabel(ctx context.Context, eventID entities.SecurityEventID, key string) (string, error)

	// Search and Indexing
	FullTextSearch(ctx context.Context, searchTerm string, opts EventSearchOptions) (*SecurityEventListResult, error)
	SearchByFields(ctx context.Context, fieldSearches map[string]string, opts EventSearchOptions) (*SecurityEventListResult, error)
	CreateIndex(ctx context.Context, indexName string, fields []string) error
	RebuildIndex(ctx context.Context, indexName string) error
	GetIndexStatus(ctx context.Context) ([]*IndexStatus, error)

	// Data Retention and Archiving
	ArchiveOldEvents(ctx context.Context, olderThan time.Time) (int64, error)
	DeleteArchivedEvents(ctx context.Context, olderThan time.Time) (int64, error)
	GetRetentionPolicy(ctx context.Context) (*RetentionPolicy, error)
	UpdateRetentionPolicy(ctx context.Context, policy *RetentionPolicy) error

	// Backup and Restore
	ExportEvents(ctx context.Context, ids []entities.SecurityEventID) (*EventExport, error)
	ImportEvents(ctx context.Context, export *EventExport) ([]*entities.SecurityEvent, error)
	BackupEvents(ctx context.Context, criteria *BackupCriteria) (*EventBackup, error)
	RestoreEvents(ctx context.Context, backup *EventBackup) ([]*entities.SecurityEvent, error)

	// Cleanup and Maintenance
	CleanupDuplicateEvents(ctx context.Context, criteria *DuplicateCriteria) (int64, error)
	MergeEvents(ctx context.Context, sourceEventIDs []entities.SecurityEventID, targetEventID entities.SecurityEventID) error
	ValidateDataIntegrity(ctx context.Context) (*IntegrityReport, error)
	OptimizeDatabase(ctx context.Context) (*OptimizationReport, error)
}

// Supporting structures for security event repository operations

// EventListOptions provides pagination and sorting for security events
type EventListOptions struct {
	Offset          int
	Limit           int
	SortBy          string
	SortOrder       string
	Filters         map[string]interface{}
	IncludeClosed   bool
	IncludeArchived bool
}

// EventSearchOptions provides search-specific options
type EventSearchOptions struct {
	EventListOptions
	SearchFields   []string
	HighlightTerms bool
	FuzzySearch    bool
	SearchOperator string // "and", "or"
}

// SecurityEventListResult represents a paginated list of security events
type SecurityEventListResult struct {
	Events  []*entities.SecurityEvent
	Total   int64
	Offset  int
	Limit   int
	HasMore bool
}

// EventGroupRequest represents a request to create an event group
type EventGroupRequest struct {
	Name        string
	Description string
	EventIDs    []entities.SecurityEventID
	GroupType   string
	CreatedBy   string
}

// EventGroup represents a group of related security events
type EventGroup struct {
	ID          string
	Name        string
	Description string
	Events      []entities.SecurityEventID
	GroupType   string
	CreatedAt   time.Time
	CreatedBy   string
	UpdatedAt   time.Time
	UpdatedBy   string
}

// EventGroupListResult represents a paginated list of event groups
type EventGroupListResult struct {
	Groups  []*EventGroup
	Total   int64
	Offset  int
	Limit   int
	HasMore bool
}

// RiskScoringCriteria represents criteria for risk score calculation
type RiskScoringCriteria struct {
	EventTypes      []entities.EventType
	SeverityWeights map[entities.Severity]float64
	ThreatWeights   map[entities.ThreatLevel]float64
	SourceWeights   map[string]float64
	TargetWeights   map[string]float64
}

// PatternDetectionCriteria represents criteria for pattern detection
type PatternDetectionCriteria struct {
	EventTypes          []entities.EventType
	TimeWindow          time.Duration
	MinOccurrences      int
	SimilarityThreshold float64
	Fields              []string
}

// EventPattern represents a detected pattern in security events
type EventPattern struct {
	ID          string
	PatternType string
	Description string
	Events      []entities.SecurityEventID
	Confidence  float64
	FirstSeen   time.Time
	LastSeen    time.Time
	Frequency   int
	RiskScore   int
}

// SequenceCriteria represents criteria for event sequence detection
type SequenceCriteria struct {
	EventTypes        []entities.EventType
	MaxTimeGap        time.Duration
	MinSequenceLength int
	RequiredOrder     bool
}

// EventSequence represents a sequence of related security events
type EventSequence struct {
	ID          string
	Events      []entities.SecurityEventID
	StartTime   time.Time
	EndTime     time.Time
	Duration    time.Duration
	Confidence  float64
	Description string
}

// EventStatistics represents security event statistics
type EventStatistics struct {
	TotalEvents         int64
	EventsBySeverity    map[entities.Severity]int64
	EventsByType        map[entities.EventType]int64
	EventsByStatus      map[entities.EventStatus]int64
	EventsByThreatLevel map[entities.ThreatLevel]int64
	AverageRiskScore    float64
	AverageResponseTime time.Duration
	TopSources          []*EventSourceStat
	TopTargets          []*EventTargetStat
}

// TrendAnalysis represents trend analysis data
type TrendAnalysis struct {
	Metric        string
	Period        string
	DataPoints    []TrendDataPoint
	Trend         string // "increasing", "decreasing", "stable"
	TrendStrength float64
	Predictions   []PredictionPoint
}

// TrendDataPoint represents a data point in trend analysis
type TrendDataPoint struct {
	Timestamp time.Time
	Value     float64
	Count     int64
}

// PredictionPoint represents a prediction in trend analysis
type PredictionPoint struct {
	Timestamp  time.Time
	Predicted  float64
	Confidence float64
}

// EventTypeStat represents statistics for an event type
type EventTypeStat struct {
	EventType  entities.EventType
	Count      int64
	Percentage float64
}

// EventSourceStat represents statistics for an event source
type EventSourceStat struct {
	Source entities.EventSource
	Count  int64
}

// EventTargetStat represents statistics for an event target
type EventTargetStat struct {
	Target entities.EventTarget
	Count  int64
}

// ResponseTimeMetrics represents response time metrics
type ResponseTimeMetrics struct {
	AverageAcknowledgmentTime time.Duration
	AverageResolutionTime     time.Duration
	MedianAcknowledgmentTime  time.Duration
	MedianResolutionTime      time.Duration
	ResponseTimesBySeverity   map[entities.Severity]time.Duration
	SLACompliance             float64
}

// EventPerformanceMetrics represents performance metrics for event operations
type EventPerformanceMetrics struct {
	AverageInsertTime time.Duration
	AverageQueryTime  time.Duration
	AverageUpdateTime time.Duration
	QueriesPerSecond  float64
	DatabaseSize      int64
	IndexEfficiency   map[string]float64
}

// QueryOptimizationResult represents query optimization results
type QueryOptimizationResult struct {
	OptimizedQueries   int
	PerformanceGain    float64
	RecommendedIndexes []string
	ObsoleteIndexes    []string
}

// SlowQuery represents a slow query
type SlowQuery struct {
	Query         string
	ExecutionTime time.Duration
	Count         int64
	LastExecution time.Time
}

// PendingNotification represents a pending notification
type PendingNotification struct {
	ID        string
	EventID   entities.SecurityEventID
	Channel   string
	Recipient string
	Priority  int
	CreatedAt time.Time
	Attempts  int
	LastError string
}

// SIEMConfig represents SIEM configuration
type SIEMConfig struct {
	Type       string
	Endpoint   string
	APIKey     string
	Format     string
	BatchSize  int
	RetryCount int
}

// ExportResult represents export operation results
type ExportResult struct {
	Success        bool
	ExportedCount  int64
	FailedCount    int64
	Errors         []string
	ExportLocation string
}

// UserActivityRecord represents user activity on events
type UserActivityRecord struct {
	UserID    string
	EventID   entities.SecurityEventID
	Action    string
	Timestamp time.Time
	IPAddress string
	UserAgent string
}

// IndexStatus represents the status of a search index
type IndexStatus struct {
	Name          string
	Status        string
	DocumentCount int64
	Size          int64
	LastUpdated   time.Time
}

// RetentionPolicy represents data retention policy
type RetentionPolicy struct {
	ID                 string
	Name               string
	RetentionPeriod    time.Duration
	ArchivePeriod      time.Duration
	EventTypes         []entities.EventType
	SeverityFilter     []entities.Severity
	ComplianceRequired bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// EventExport represents exported security events
type EventExport struct {
	Version    string
	ExportedAt time.Time
	ExportedBy string
	Events     []*entities.SecurityEvent
	Groups     []*EventGroup
	Metadata   map[string]string
}

// BackupCriteria represents criteria for event backup
type BackupCriteria struct {
	EventTypes       []entities.EventType
	Severities       []entities.Severity
	TimeRange        TimeRange
	IncludeGroups    bool
	CompressionLevel int
}

// TimeRange represents a time range
type TimeRange struct {
	From time.Time
	To   time.Time
}

// EventBackup represents a backup of security events
type EventBackup struct {
	BackupID   string
	CreatedAt  time.Time
	CreatedBy  string
	EventCount int64
	Size       int64
	Checksum   string
	BackupPath string
	Compressed bool
}

// DuplicateCriteria represents criteria for duplicate detection
type DuplicateCriteria struct {
	CompareFields       []string
	TimeWindow          time.Duration
	SimilarityThreshold float64
	IgnoreResolved      bool
}

// IntegrityReport represents data integrity validation results
type IntegrityReport struct {
	TotalRecords       int64
	ValidRecords       int64
	CorruptedRecords   int64
	MissingReferences  int64
	Inconsistencies    []string
	RecommendedActions []string
}

// OptimizationReport represents database optimization results
type OptimizationReport struct {
	TablesOptimized int
	IndexesRebuilt  int
	SpaceReclaimed  int64
	PerformanceGain float64
	Recommendations []string
}
