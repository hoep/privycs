package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/agent-registry-service/domain/entities"
)

// AgentRepository defines the contract for agent data persistence
// ULTRATHINK: Enterprise repository with advanced querying and security
type AgentRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, agent *entities.Agent) error
	GetByID(ctx context.Context, id entities.AgentID) (*entities.Agent, error)
	Update(ctx context.Context, agent *entities.Agent) error
	Delete(ctx context.Context, id entities.AgentID) error

	// Batch operations
	CreateBatch(ctx context.Context, agents []*entities.Agent) error
	GetByIDs(ctx context.Context, ids []entities.AgentID) ([]*entities.Agent, error)
	UpdateBatch(ctx context.Context, agents []*entities.Agent) error
	DeleteBatch(ctx context.Context, ids []entities.AgentID) error

	// Query operations
	List(ctx context.Context, opts AgentListOptions) (*AgentListResult, error)
	Search(ctx context.Context, query string, opts SearchOptions) ([]*entities.Agent, error)
	Count(ctx context.Context, opts AgentCountOptions) (int64, error)

	// Agent registration and activation
	GetByActivationToken(ctx context.Context, token string) (*entities.Agent, error)
	GetPendingRegistrations(ctx context.Context) ([]*entities.Agent, error)
	ActivateAgent(ctx context.Context, id entities.AgentID, activatedBy string) error

	// Agent status and health management
	UpdateStatus(ctx context.Context, id entities.AgentID, status entities.AgentStatus) error
	GetByStatus(ctx context.Context, status entities.AgentStatus, opts ListOptions) ([]*entities.Agent, error)
	GetHealthyAgents(ctx context.Context, opts ListOptions) ([]*entities.Agent, error)
	GetUnhealthyAgents(ctx context.Context, opts ListOptions) ([]*entities.Agent, error)
	GetOfflineAgents(ctx context.Context, olderThan time.Time) ([]*entities.Agent, error)

	// Heartbeat management
	UpdateLastHeartbeat(ctx context.Context, id entities.AgentID, timestamp time.Time, responseTime int64) error
	GetAgentsWithoutHeartbeat(ctx context.Context, since time.Duration) ([]*entities.Agent, error)
	UpdateHealthMetrics(ctx context.Context, id entities.AgentID, metrics entities.HealthMetrics) error

	// Platform and type filtering
	GetByType(ctx context.Context, agentType entities.AgentType, opts ListOptions) ([]*entities.Agent, error)
	GetByPlatform(ctx context.Context, os, architecture string, opts ListOptions) ([]*entities.Agent, error)
	GetByEnvironment(ctx context.Context, environment string, opts ListOptions) ([]*entities.Agent, error)
	GetByPlatformAndEnvironment(ctx context.Context, platform entities.Platform, environment string) ([]*entities.Agent, error)

	// Network and location queries
	GetByIPAddress(ctx context.Context, ip string) (*entities.Agent, error)
	GetByLocation(ctx context.Context, location string, opts ListOptions) ([]*entities.Agent, error)
	GetByNetworkRange(ctx context.Context, cidr string) ([]*entities.Agent, error)

	// Group management
	GetByGroupID(ctx context.Context, groupID entities.GroupID, opts ListOptions) ([]*entities.Agent, error)
	GetByGroupIDs(ctx context.Context, groupIDs []entities.GroupID, opts ListOptions) ([]*entities.Agent, error)
	AddToGroup(ctx context.Context, agentID entities.AgentID, groupID entities.GroupID) error
	RemoveFromGroup(ctx context.Context, agentID entities.AgentID, groupID entities.GroupID) error
	GetUngroupedAgents(ctx context.Context, opts ListOptions) ([]*entities.Agent, error)

	// Tag and label management
	GetByTag(ctx context.Context, key, value string, opts ListOptions) ([]*entities.Agent, error)
	GetByTags(ctx context.Context, tags map[string]string, opts ListOptions) ([]*entities.Agent, error)
	GetByLabel(ctx context.Context, key, value string, opts ListOptions) ([]*entities.Agent, error)
	UpdateTags(ctx context.Context, id entities.AgentID, tags map[string]string) error
	UpdateLabels(ctx context.Context, id entities.AgentID, labels map[string]string) error

	// Version management
	GetByVersion(ctx context.Context, version string, opts ListOptions) ([]*entities.Agent, error)
	GetByVersionRange(ctx context.Context, minVersion, maxVersion string) ([]*entities.Agent, error)
	GetOutdatedAgents(ctx context.Context, currentVersion string) ([]*entities.Agent, error)
	UpdateVersion(ctx context.Context, id entities.AgentID, version entities.VersionInfo) error

	// Certificate management
	GetByCertificateID(ctx context.Context, certificateID string) ([]*entities.Agent, error)
	GetWithExpiringCertificates(ctx context.Context, within time.Duration) ([]*entities.Agent, error)
	UpdateCertificate(ctx context.Context, id entities.AgentID, certificateID string, expiryTime time.Time) error

	// Statistics and analytics
	GetAgentStats(ctx context.Context) (*AgentStats, error)
	GetHealthStats(ctx context.Context) (*HealthStats, error)
	GetPlatformStats(ctx context.Context) (*PlatformStats, error)
	GetVersionStats(ctx context.Context) (*VersionStats, error)
	GetUptimeStats(ctx context.Context, from, to time.Time) (*UptimeStats, error)
	GetRegistrationStats(ctx context.Context, from, to time.Time) (*RegistrationStats, error)

	// Monitoring and alerting
	GetAgentsRequiringAttention(ctx context.Context) ([]*entities.Agent, error)
	GetAgentsWithAlerts(ctx context.Context, alertLevel string) ([]*entities.Agent, error)
	GetRecentlyFailedAgents(ctx context.Context, since time.Duration) ([]*entities.Agent, error)

	// Cleanup and maintenance
	CleanupInactiveAgents(ctx context.Context, olderThan time.Time) (int64, error)
	CleanupTerminatedAgents(ctx context.Context, olderThan time.Time) (int64, error)
	ArchiveAgents(ctx context.Context, ids []entities.AgentID) error

	// GDPR and compliance
	ExportAgentData(ctx context.Context, id entities.AgentID) (*AgentDataExport, error)
	AnonymizeAgent(ctx context.Context, id entities.AgentID) error
	GetDataRetentionCandidates(ctx context.Context, policy DataRetentionPolicy) ([]*entities.Agent, error)
	PurgeExpiredData(ctx context.Context, policy DataRetentionPolicy) (int64, error)

	// Security and audit
	GetAgentsBySecurityScore(ctx context.Context, minScore int) ([]*entities.Agent, error)
	GetComplianceViolations(ctx context.Context, standard string) ([]*entities.Agent, error)
	UpdateSecurityStatus(ctx context.Context, id entities.AgentID, status string) error

	// Performance and optimization
	GetMostActiveAgents(ctx context.Context, limit int) ([]*entities.Agent, error)
	GetResourceUtilizationStats(ctx context.Context, agentIDs []entities.AgentID) (*ResourceStats, error)
	GetPerformanceMetrics(ctx context.Context, id entities.AgentID, from, to time.Time) (*PerformanceMetrics, error)
}

// AgentListOptions defines options for listing agents
type AgentListOptions struct {
	Limit          int                    `json:"limit"`
	Offset         int                    `json:"offset"`
	SortBy         string                 `json:"sort_by"`
	SortOrder      string                 `json:"sort_order"`
	Status         *entities.AgentStatus  `json:"status,omitempty"`
	Type           *entities.AgentType    `json:"type,omitempty"`
	Environment    *string                `json:"environment,omitempty"`
	Platform       *entities.Platform     `json:"platform,omitempty"`
	GroupIDs       []entities.GroupID     `json:"group_ids,omitempty"`
	Tags           map[string]string      `json:"tags,omitempty"`
	HealthScore    *HealthScoreFilter     `json:"health_score,omitempty"`
	LastSeenFrom   *time.Time             `json:"last_seen_from,omitempty"`
	LastSeenTo     *time.Time             `json:"last_seen_to,omitempty"`
	CreatedFrom    *time.Time             `json:"created_from,omitempty"`
	CreatedTo      *time.Time             `json:"created_to,omitempty"`
	Filters        map[string]interface{} `json:"filters,omitempty"`
	IncludeDeleted bool                   `json:"include_deleted"`
}

// HealthScoreFilter defines health score filtering
type HealthScoreFilter struct {
	Min *int `json:"min,omitempty"`
	Max *int `json:"max,omitempty"`
}

// SearchOptions defines options for agent search
type SearchOptions struct {
	Limit           int      `json:"limit"`
	Offset          int      `json:"offset"`
	Fields          []string `json:"fields,omitempty"` // Fields to search in
	Exact           bool     `json:"exact"`            // Exact match vs fuzzy search
	CaseSensitive   bool     `json:"case_sensitive"`   // Case sensitive search
	IncludeMetadata bool     `json:"include_metadata"` // Include metadata in search
}

// AgentCountOptions defines options for counting agents
type AgentCountOptions struct {
	Status      *entities.AgentStatus `json:"status,omitempty"`
	Type        *entities.AgentType   `json:"type,omitempty"`
	Environment *string               `json:"environment,omitempty"`
	GroupIDs    []entities.GroupID    `json:"group_ids,omitempty"`
	Tags        map[string]string     `json:"tags,omitempty"`
	HealthScore *HealthScoreFilter    `json:"health_score,omitempty"`
	CreatedFrom *time.Time            `json:"created_from,omitempty"`
	CreatedTo   *time.Time            `json:"created_to,omitempty"`
}

// ListOptions defines basic list options
type ListOptions struct {
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// AgentListResult contains paginated agent results
type AgentListResult struct {
	Agents     []*entities.Agent `json:"agents"`
	Total      int64             `json:"total"`
	Limit      int               `json:"limit"`
	Offset     int               `json:"offset"`
	HasMore    bool              `json:"has_more"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

// AgentStats contains agent statistics
type AgentStats struct {
	TotalAgents         int64                          `json:"total_agents"`
	ActiveAgents        int64                          `json:"active_agents"`
	InactiveAgents      int64                          `json:"inactive_agents"`
	HealthyAgents       int64                          `json:"healthy_agents"`
	UnhealthyAgents     int64                          `json:"unhealthy_agents"`
	OfflineAgents       int64                          `json:"offline_agents"`
	RegisteringAgents   int64                          `json:"registering_agents"`
	TerminatedAgents    int64                          `json:"terminated_agents"`
	AgentsByType        map[entities.AgentType]int64   `json:"agents_by_type"`
	AgentsByStatus      map[entities.AgentStatus]int64 `json:"agents_by_status"`
	AgentsByEnvironment map[string]int64               `json:"agents_by_environment"`
	AverageHealthScore  float64                        `json:"average_health_score"`
	AverageUptime       time.Duration                  `json:"average_uptime"`
	CreatedToday        int64                          `json:"created_today"`
	CreatedThisWeek     int64                          `json:"created_this_week"`
	CreatedThisMonth    int64                          `json:"created_this_month"`
	LastCalculated      time.Time                      `json:"last_calculated"`
}

// HealthStats contains health-related statistics
type HealthStats struct {
	HealthyCount            int64            `json:"healthy_count"`
	UnhealthyCount          int64            `json:"unhealthy_count"`
	DegradedCount           int64            `json:"degraded_count"`
	CriticalCount           int64            `json:"critical_count"`
	HealthScoreDistribution map[string]int64 `json:"health_score_distribution"`
	AverageResponseTime     float64          `json:"average_response_time_ms"`
	FailedHeartbeats        int64            `json:"failed_heartbeats"`
	SuccessfulHeartbeats    int64            `json:"successful_heartbeats"`
	LastCalculated          time.Time        `json:"last_calculated"`
}

// PlatformStats contains platform statistics
type PlatformStats struct {
	PlatformsByOS           map[string]int64 `json:"platforms_by_os"`
	PlatformsByArchitecture map[string]int64 `json:"platforms_by_architecture"`
	PlatformsByDistribution map[string]int64 `json:"platforms_by_distribution"`
	LastCalculated          time.Time        `json:"last_calculated"`
}

// VersionStats contains version statistics
type VersionStats struct {
	VersionDistribution map[string]int64 `json:"version_distribution"`
	LatestVersion       string           `json:"latest_version"`
	OutdatedCount       int64            `json:"outdated_count"`
	UpdateRequiredCount int64            `json:"update_required_count"`
	LastCalculated      time.Time        `json:"last_calculated"`
}

// UptimeStats contains uptime statistics
type UptimeStats struct {
	AverageUptime    time.Duration            `json:"average_uptime"`
	MaxUptime        time.Duration            `json:"max_uptime"`
	MinUptime        time.Duration            `json:"min_uptime"`
	UptimeByAgent    map[string]time.Duration `json:"uptime_by_agent"`
	AvailabilityRate float64                  `json:"availability_rate_percent"`
	LastCalculated   time.Time                `json:"last_calculated"`
}

// RegistrationStats contains registration statistics
type RegistrationStats struct {
	TotalRegistrations     int64                        `json:"total_registrations"`
	PendingRegistrations   int64                        `json:"pending_registrations"`
	CompletedRegistrations int64                        `json:"completed_registrations"`
	FailedRegistrations    int64                        `json:"failed_registrations"`
	RegistrationsByDay     map[string]int64             `json:"registrations_by_day"`
	RegistrationsByType    map[entities.AgentType]int64 `json:"registrations_by_type"`
	AverageActivationTime  time.Duration                `json:"average_activation_time"`
	LastCalculated         time.Time                    `json:"last_calculated"`
}

// ResourceStats contains resource utilization statistics
type ResourceStats struct {
	CPUUtilization     map[string]float64            `json:"cpu_utilization"`
	MemoryUtilization  map[string]float64            `json:"memory_utilization"`
	DiskUtilization    map[string]float64            `json:"disk_utilization"`
	NetworkUtilization map[string]NetworkUtilization `json:"network_utilization"`
	LastCalculated     time.Time                     `json:"last_calculated"`
}

// NetworkUtilization contains network utilization data
type NetworkUtilization struct {
	RxBytes int64   `json:"rx_bytes"`
	TxBytes int64   `json:"tx_bytes"`
	RxRate  float64 `json:"rx_rate_mbps"`
	TxRate  float64 `json:"tx_rate_mbps"`
}

// PerformanceMetrics contains performance metrics for an agent
type PerformanceMetrics struct {
	AgentID          entities.AgentID `json:"agent_id"`
	Period           Period           `json:"period"`
	ResponseTimes    []float64        `json:"response_times_ms"`
	AvgResponseTime  float64          `json:"avg_response_time_ms"`
	MaxResponseTime  float64          `json:"max_response_time_ms"`
	MinResponseTime  float64          `json:"min_response_time_ms"`
	Throughput       []float64        `json:"throughput_mbps"`
	AvgThroughput    float64          `json:"avg_throughput_mbps"`
	ErrorRates       []float64        `json:"error_rates_percent"`
	AvgErrorRate     float64          `json:"avg_error_rate_percent"`
	AvailabilityRate float64          `json:"availability_rate_percent"`
	Timestamps       []time.Time      `json:"timestamps"`
}

// Period represents a time period for metrics
type Period struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// AgentDataExport contains all agent data for GDPR export
type AgentDataExport struct {
	Agent            *entities.Agent `json:"agent"`
	HeartbeatRecords []interface{}   `json:"heartbeat_records"`
	Certificates     []interface{}   `json:"certificates"`
	VersionHistory   []interface{}   `json:"version_history"`
	GroupMembership  []interface{}   `json:"group_membership"`
	AuditLogs        []interface{}   `json:"audit_logs"`
	SecurityEvents   []interface{}   `json:"security_events"`
	PerformanceData  []interface{}   `json:"performance_data"`
	ExportedAt       time.Time       `json:"exported_at"`
	RequestedBy      string          `json:"requested_by"`
}

// DataRetentionPolicy defines data retention rules for agents
type DataRetentionPolicy struct {
	InactiveAgentRetention   time.Duration `json:"inactive_agent_retention"`
	TerminatedAgentRetention time.Duration `json:"terminated_agent_retention"`
	HeartbeatRetention       time.Duration `json:"heartbeat_retention"`
	MetricsRetention         time.Duration `json:"metrics_retention"`
	AuditLogRetention        time.Duration `json:"audit_log_retention"`
	CertificateRetention     time.Duration `json:"certificate_retention"`
	AnonymizeAfter           time.Duration `json:"anonymize_after"`
	HardDeleteAfter          time.Duration `json:"hard_delete_after"`
}

// CacheRepository defines the contract for cache operations
type CacheRepository interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) (interface{}, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) bool
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	Increment(ctx context.Context, key string) (int64, error)
	Expire(ctx context.Context, key string, expiration time.Duration) error
}

// TransactionManager defines the contract for transaction management
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventPublisher defines the contract for publishing domain events
type EventPublisher interface {
	PublishAgentRegistered(ctx context.Context, agent *entities.Agent) error
	PublishAgentActivated(ctx context.Context, agent *entities.Agent) error
	PublishAgentHeartbeat(ctx context.Context, agent *entities.Agent, heartbeat *entities.HeartbeatRecord) error
	PublishAgentStatusChanged(ctx context.Context, agent *entities.Agent, oldStatus, newStatus entities.AgentStatus) error
	PublishAgentHealthChanged(ctx context.Context, agent *entities.Agent, oldScore, newScore int) error
	PublishAgentTerminated(ctx context.Context, agent *entities.Agent) error
}

// AgentFilter defines filtering options for agent queries
type AgentFilter struct {
	Name        *string               `json:"name,omitempty"`
	Type        *entities.AgentType   `json:"type,omitempty"`
	Status      *entities.AgentStatus `json:"status,omitempty"`
	Environment *string               `json:"environment,omitempty"`
	GroupID     *entities.GroupID     `json:"group_id,omitempty"`
	Tag         *TagFilter            `json:"tag,omitempty"`
	HealthScore *HealthScoreFilter    `json:"health_score,omitempty"`
	Platform    *PlatformFilter       `json:"platform,omitempty"`
	Version     *VersionFilter        `json:"version,omitempty"`
}

// TagFilter defines tag filtering options
type TagFilter struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Operator string `json:"operator"` // equals, not_equals, contains, exists
}

// PlatformFilter defines platform filtering options
type PlatformFilter struct {
	OS           *string `json:"os,omitempty"`
	Architecture *string `json:"architecture,omitempty"`
	Distribution *string `json:"distribution,omitempty"`
}

// VersionFilter defines version filtering options
type VersionFilter struct {
	Version    *string `json:"version,omitempty"`
	MinVersion *string `json:"min_version,omitempty"`
	MaxVersion *string `json:"max_version,omitempty"`
	Operator   string  `json:"operator"` // equals, greater_than, less_than, range
}

// AuditLogFilter represents filter criteria for audit log queries
type AuditLogFilter struct {
	Actions   []entities.AuditAction `json:"actions,omitempty"`
	AgentID   entities.AgentID       `json:"agent_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	StartTime *time.Time             `json:"start_time,omitempty"`
	EndTime   *time.Time             `json:"end_time,omitempty"`
	IPAddress string                 `json:"ip_address,omitempty"`
}

// AuditLogRepository defines the interface for audit log persistence
type AuditLogRepository interface {
	// Create creates a new audit log entry
	Create(ctx context.Context, log *entities.AuditLog) error

	// GetByID retrieves an audit log entry by ID
	GetByID(ctx context.Context, id string) (*entities.AuditLog, error)

	// List retrieves audit log entries with optional filtering
	List(ctx context.Context, filter *AuditLogFilter, limit, offset int) ([]*entities.AuditLog, error)

	// Count returns the total number of audit log entries matching filter
	Count(ctx context.Context, filter *AuditLogFilter) (int64, error)

	// DeleteOlderThan deletes audit logs older than the specified time
	DeleteOlderThan(ctx context.Context, cutoff time.Time) error
}
