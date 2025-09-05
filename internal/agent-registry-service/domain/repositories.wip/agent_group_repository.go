package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/agent-registry-service/domain/entities"
)

// AgentGroupRepository defines the contract for agent group data persistence
// ULTRATHINK: Enterprise agent group repository with hierarchical management
type AgentGroupRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, group *entities.AgentGroup) error
	GetByID(ctx context.Context, id entities.GroupID) (*entities.AgentGroup, error)
	Update(ctx context.Context, group *entities.AgentGroup) error
	Delete(ctx context.Context, id entities.GroupID) error

	// Batch operations
	CreateBatch(ctx context.Context, groups []*entities.AgentGroup) error
	GetByIDs(ctx context.Context, ids []entities.GroupID) ([]*entities.AgentGroup, error)
	UpdateBatch(ctx context.Context, groups []*entities.AgentGroup) error
	DeleteBatch(ctx context.Context, ids []entities.GroupID) error

	// Query operations
	List(ctx context.Context, opts GroupListOptions) (*GroupListResult, error)
	Search(ctx context.Context, query string, opts GroupSearchOptions) ([]*entities.AgentGroup, error)
	Count(ctx context.Context, opts GroupCountOptions) (int64, error)

	// Group type and status management
	GetByType(ctx context.Context, groupType entities.GroupType, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetByStatus(ctx context.Context, status entities.GroupStatus, opts GroupListOptions) ([]*entities.AgentGroup, error)
	UpdateStatus(ctx context.Context, id entities.GroupID, status entities.GroupStatus) error
	GetActiveGroups(ctx context.Context, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetInactiveGroups(ctx context.Context, opts GroupListOptions) ([]*entities.AgentGroup, error)

	// Group hierarchy management
	GetRootGroups(ctx context.Context, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetChildGroups(ctx context.Context, parentID entities.GroupID, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetParentGroup(ctx context.Context, id entities.GroupID) (*entities.AgentGroup, error)
	GetGroupHierarchy(ctx context.Context, rootID entities.GroupID) (*GroupHierarchy, error)
	GetGroupPath(ctx context.Context, id entities.GroupID) ([]*entities.AgentGroup, error)
	GetDescendantGroups(ctx context.Context, parentID entities.GroupID, maxDepth int) ([]*entities.AgentGroup, error)
	GetAncestorGroups(ctx context.Context, id entities.GroupID) ([]*entities.AgentGroup, error)
	SetParentGroup(ctx context.Context, id, parentID entities.GroupID) error
	RemoveParentGroup(ctx context.Context, id entities.GroupID) error

	// Agent membership management
	AddAgentToGroup(ctx context.Context, groupID entities.GroupID, agentID entities.AgentID) error
	RemoveAgentFromGroup(ctx context.Context, groupID entities.GroupID, agentID entities.AgentID) error
	AddAgentsToGroup(ctx context.Context, groupID entities.GroupID, agentIDs []entities.AgentID) error
	RemoveAgentsFromGroup(ctx context.Context, groupID entities.GroupID, agentIDs []entities.AgentID) error
	GetGroupAgents(ctx context.Context, groupID entities.GroupID, opts AgentListOptions) ([]*entities.Agent, error)
	GetAgentGroups(ctx context.Context, agentID entities.AgentID) ([]*entities.AgentGroup, error)
	MoveAgentToGroup(ctx context.Context, agentID entities.AgentID, fromGroupID, toGroupID entities.GroupID) error

	// Dynamic group membership
	EvaluateDynamicGroups(ctx context.Context) (map[entities.GroupID][]entities.AgentID, error)
	UpdateDynamicGroupMembership(ctx context.Context, groupID entities.GroupID) ([]entities.AgentID, []entities.AgentID, error)
	GetDynamicGroups(ctx context.Context) ([]*entities.AgentGroup, error)
	RefreshDynamicGroup(ctx context.Context, groupID entities.GroupID) error

	// Policy management
	AddPolicyToGroup(ctx context.Context, groupID entities.GroupID, policy entities.GroupPolicy) error
	RemovePolicyFromGroup(ctx context.Context, groupID entities.GroupID, policyID string) error
	UpdateGroupPolicy(ctx context.Context, groupID entities.GroupID, policy entities.GroupPolicy) error
	GetGroupPolicies(ctx context.Context, groupID entities.GroupID) ([]entities.GroupPolicy, error)
	GetGroupsWithPolicy(ctx context.Context, policyID string) ([]*entities.AgentGroup, error)
	GetEffectivePolicies(ctx context.Context, agentID entities.AgentID) ([]entities.GroupPolicy, error)

	// Tag and label management
	GetByTag(ctx context.Context, key, value string, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetByTags(ctx context.Context, tags map[string]string, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetByLabel(ctx context.Context, key, value string, opts GroupListOptions) ([]*entities.AgentGroup, error)
	UpdateTags(ctx context.Context, id entities.GroupID, tags map[string]string) error
	UpdateLabels(ctx context.Context, id entities.GroupID, labels map[string]string) error
	GetTagValues(ctx context.Context, key string) ([]string, error)
	GetLabelValues(ctx context.Context, key string) ([]string, error)

	// Environment and ownership
	GetByEnvironment(ctx context.Context, environment string, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetByOwner(ctx context.Context, ownerID string, opts GroupListOptions) ([]*entities.AgentGroup, error)
	GetByCollaborator(ctx context.Context, collaboratorID string, opts GroupListOptions) ([]*entities.AgentGroup, error)
	UpdateOwner(ctx context.Context, id entities.GroupID, ownerID string) error
	AddCollaborator(ctx context.Context, id entities.GroupID, collaboratorID string) error
	RemoveCollaborator(ctx context.Context, id entities.GroupID, collaboratorID string) error

	// Statistics and analytics
	GetGroupStats(ctx context.Context, id entities.GroupID) (*GroupStatistics, error)
	GetAggregatedStats(ctx context.Context, groupIDs []entities.GroupID) (*AggregatedGroupStats, error)
	GetGroupHealthStats(ctx context.Context, id entities.GroupID) (*GroupHealthStats, error)
	GetGroupUsageStats(ctx context.Context, id entities.GroupID, from, to time.Time) (*GroupUsageStats, error)
	UpdateGroupStatistics(ctx context.Context, id entities.GroupID) error

	// Compliance and audit
	GetComplianceStatus(ctx context.Context, id entities.GroupID, standard string) (*ComplianceStatus, error)
	GetComplianceViolations(ctx context.Context, id entities.GroupID) ([]entities.AuditFinding, error)
	AddAuditFinding(ctx context.Context, id entities.GroupID, finding entities.AuditFinding) error
	ResolveAuditFinding(ctx context.Context, id entities.GroupID, findingID string, resolution string) error
	GetAuditFindings(ctx context.Context, id entities.GroupID, status string) ([]entities.AuditFinding, error)

	// Automation and rules
	GetAutomationRules(ctx context.Context, id entities.GroupID) ([]entities.AutomationRule, error)
	AddAutomationRule(ctx context.Context, id entities.GroupID, rule entities.AutomationRule) error
	UpdateAutomationRule(ctx context.Context, id entities.GroupID, rule entities.AutomationRule) error
	RemoveAutomationRule(ctx context.Context, id entities.GroupID, ruleID string) error
	ExecuteAutomationRule(ctx context.Context, id entities.GroupID, ruleID string) error
	GetTriggeredAutomations(ctx context.Context, id entities.GroupID, since time.Duration) ([]AutomationExecution, error)

	// Configuration management
	GetGroupConfiguration(ctx context.Context, id entities.GroupID) (*entities.GroupConfiguration, error)
	UpdateGroupConfiguration(ctx context.Context, id entities.GroupID, config entities.GroupConfiguration) error
	GetInheritedConfiguration(ctx context.Context, id entities.GroupID) (*entities.GroupConfiguration, error)
	ApplyConfigurationToAgents(ctx context.Context, id entities.GroupID) error

	// Monitoring and alerting
	GetGroupAlerts(ctx context.Context, id entities.GroupID, alertLevel string) ([]*GroupAlert, error)
	CreateGroupAlert(ctx context.Context, alert *GroupAlert) error
	AcknowledgeGroupAlert(ctx context.Context, alertID string, acknowledgedBy string) error
	ResolveGroupAlert(ctx context.Context, alertID string, resolution string) error
	GetGroupMonitoringStatus(ctx context.Context, id entities.GroupID) (*GroupMonitoringStatus, error)

	// Performance and optimization
	GetGroupPerformance(ctx context.Context, id entities.GroupID, from, to time.Time) (*GroupPerformance, error)
	GetTopPerformingGroups(ctx context.Context, limit int, metric string) ([]*entities.AgentGroup, error)
	GetBottomPerformingGroups(ctx context.Context, limit int, metric string) ([]*entities.AgentGroup, error)
	OptimizeGroupStructure(ctx context.Context) ([]GroupOptimizationSuggestion, error)

	// Maintenance and lifecycle
	ArchiveGroup(ctx context.Context, id entities.GroupID) error
	RestoreGroup(ctx context.Context, id entities.GroupID) error
	MergeGroups(ctx context.Context, sourceID, targetID entities.GroupID, strategy string) error
	SplitGroup(ctx context.Context, groupID entities.GroupID, criteria entities.MembershipCriteria) (*entities.AgentGroup, error)
	CloneGroup(ctx context.Context, sourceID entities.GroupID, newName string) (*entities.AgentGroup, error)

	// Cleanup and maintenance
	CleanupEmptyGroups(ctx context.Context) (int64, error)
	CleanupInactiveGroups(ctx context.Context, olderThan time.Time) (int64, error)
	CompactGroupData(ctx context.Context, id entities.GroupID) error

	// GDPR and compliance
	ExportGroupData(ctx context.Context, id entities.GroupID) (*GroupDataExport, error)
	AnonymizeGroupData(ctx context.Context, id entities.GroupID) error
	GetDataRetentionCandidates(ctx context.Context, policy GroupRetentionPolicy) ([]*entities.AgentGroup, error)
	ApplyRetentionPolicy(ctx context.Context, policy GroupRetentionPolicy) (int64, error)

	// Search and filtering
	SearchGroups(ctx context.Context, criteria SearchCriteria) ([]*entities.AgentGroup, error)
	FilterGroups(ctx context.Context, filters GroupFilter) ([]*entities.AgentGroup, error)
	GetSimilarGroups(ctx context.Context, groupID entities.GroupID, threshold float64) ([]*entities.AgentGroup, error)

	// Import and export
	ExportGroups(ctx context.Context, groupIDs []entities.GroupID, format string) ([]byte, error)
	ImportGroups(ctx context.Context, data []byte, format string, options ImportOptions) ([]entities.GroupID, error)
	ValidateImportData(ctx context.Context, data []byte, format string) (*ImportValidationResult, error)
}

// GroupListOptions defines options for listing groups
type GroupListOptions struct {
	Limit         int                    `json:"limit"`
	Offset        int                    `json:"offset"`
	SortBy        string                 `json:"sort_by"`
	SortOrder     string                 `json:"sort_order"`
	Type          *entities.GroupType    `json:"type,omitempty"`
	Status        *entities.GroupStatus  `json:"status,omitempty"`
	Environment   *string                `json:"environment,omitempty"`
	OwnerID       *string                `json:"owner_id,omitempty"`
	ParentGroupID *entities.GroupID      `json:"parent_group_id,omitempty"`
	Depth         *int                   `json:"depth,omitempty"`
	Tags          map[string]string      `json:"tags,omitempty"`
	Labels        map[string]string      `json:"labels,omitempty"`
	CreatedFrom   *time.Time             `json:"created_from,omitempty"`
	CreatedTo     *time.Time             `json:"created_to,omitempty"`
	UpdatedFrom   *time.Time             `json:"updated_from,omitempty"`
	UpdatedTo     *time.Time             `json:"updated_to,omitempty"`
	IncludeStats  bool                   `json:"include_stats"`
	IncludeAgents bool                   `json:"include_agents"`
	Filters       map[string]interface{} `json:"filters,omitempty"`
}

// GroupSearchOptions defines options for group search
type GroupSearchOptions struct {
	Limit         int      `json:"limit"`
	Offset        int      `json:"offset"`
	Fields        []string `json:"fields,omitempty"` // Fields to search in
	Exact         bool     `json:"exact"`            // Exact match vs fuzzy search
	CaseSensitive bool     `json:"case_sensitive"`   // Case sensitive search
	IncludeConfig bool     `json:"include_config"`   // Include configuration in search
}

// GroupCountOptions defines options for counting groups
type GroupCountOptions struct {
	Type          *entities.GroupType   `json:"type,omitempty"`
	Status        *entities.GroupStatus `json:"status,omitempty"`
	Environment   *string               `json:"environment,omitempty"`
	OwnerID       *string               `json:"owner_id,omitempty"`
	ParentGroupID *entities.GroupID     `json:"parent_group_id,omitempty"`
	Depth         *int                  `json:"depth,omitempty"`
	Tags          map[string]string     `json:"tags,omitempty"`
	Labels        map[string]string     `json:"labels,omitempty"`
	CreatedFrom   *time.Time            `json:"created_from,omitempty"`
	CreatedTo     *time.Time            `json:"created_to,omitempty"`
}

// GroupListResult contains paginated group results
type GroupListResult struct {
	Groups     []*entities.AgentGroup `json:"groups"`
	Total      int64                  `json:"total"`
	Limit      int                    `json:"limit"`
	Offset     int                    `json:"offset"`
	HasMore    bool                   `json:"has_more"`
	NextCursor string                 `json:"next_cursor,omitempty"`
}

// GroupHierarchy represents a group hierarchy structure
type GroupHierarchy struct {
	RootGroup  *entities.AgentGroup `json:"root_group"`
	Children   []GroupHierarchy     `json:"children,omitempty"`
	Depth      int                  `json:"depth"`
	AgentCount int                  `json:"agent_count"`
}

// GroupStatistics contains enhanced group statistics
type GroupStatistics struct {
	GroupID             entities.GroupID             `json:"group_id"`
	TotalAgents         int                          `json:"total_agents"`
	ActiveAgents        int                          `json:"active_agents"`
	InactiveAgents      int                          `json:"inactive_agents"`
	HealthyAgents       int                          `json:"healthy_agents"`
	UnhealthyAgents     int                          `json:"unhealthy_agents"`
	OfflineAgents       int                          `json:"offline_agents"`
	AgentsByType        map[entities.AgentType]int   `json:"agents_by_type"`
	AgentsByStatus      map[entities.AgentStatus]int `json:"agents_by_status"`
	AgentsByPlatform    map[string]int               `json:"agents_by_platform"`
	AgentsByEnvironment map[string]int               `json:"agents_by_environment"`
	AverageHealthScore  float64                      `json:"average_health_score"`
	AverageUptime       time.Duration                `json:"average_uptime"`
	PolicyCompliance    float64                      `json:"policy_compliance_percent"`
	SecurityScore       float64                      `json:"security_score"`
	PerformanceScore    float64                      `json:"performance_score"`
	AlertCount          int                          `json:"active_alert_count"`
	CriticalAlertCount  int                          `json:"critical_alert_count"`
	LastHealthCheck     time.Time                    `json:"last_health_check"`
	LastCalculated      time.Time                    `json:"last_calculated"`
}

// AggregatedGroupStats contains statistics across multiple groups
type AggregatedGroupStats struct {
	GroupIDs            []entities.GroupID           `json:"group_ids"`
	TotalGroups         int                          `json:"total_groups"`
	TotalAgents         int                          `json:"total_agents"`
	ActiveGroups        int                          `json:"active_groups"`
	InactiveGroups      int                          `json:"inactive_groups"`
	GroupsByType        map[entities.GroupType]int   `json:"groups_by_type"`
	GroupsByStatus      map[entities.GroupStatus]int `json:"groups_by_status"`
	GroupsByEnvironment map[string]int               `json:"groups_by_environment"`
	AverageGroupSize    float64                      `json:"average_group_size"`
	AverageHealthScore  float64                      `json:"average_health_score"`
	ComplianceRate      float64                      `json:"compliance_rate_percent"`
	LastCalculated      time.Time                    `json:"last_calculated"`
}

// GroupHealthStats contains health statistics for a group
type GroupHealthStats struct {
	GroupID                entities.GroupID `json:"group_id"`
	OverallHealthScore     float64          `json:"overall_health_score"`
	HealthDistribution     map[string]int   `json:"health_distribution"`
	CriticalAgentCount     int              `json:"critical_agent_count"`
	WarningAgentCount      int              `json:"warning_agent_count"`
	HealthyAgentCount      int              `json:"healthy_agent_count"`
	FailedHeartbeats       int64            `json:"failed_heartbeats_24h"`
	AverageResponseTime    float64          `json:"average_response_time_ms"`
	UptimePercentage       float64          `json:"uptime_percentage_24h"`
	SecurityIncidentCount  int              `json:"security_incidents_24h"`
	PerformanceDegradation float64          `json:"performance_degradation_percent"`
	LastHealthCheck        time.Time        `json:"last_health_check"`
}

// GroupUsageStats contains usage statistics for a group
type GroupUsageStats struct {
	GroupID         entities.GroupID `json:"group_id"`
	Period          Period           `json:"period"`
	TotalRequests   int64            `json:"total_requests"`
	SuccessRequests int64            `json:"successful_requests"`
	FailedRequests  int64            `json:"failed_requests"`
	SuccessRate     float64          `json:"success_rate_percent"`
	AverageLatency  float64          `json:"average_latency_ms"`
	DataTransferred int64            `json:"data_transferred_bytes"`
	BandwidthUsage  float64          `json:"bandwidth_usage_mbps"`
	CPUUtilization  float64          `json:"average_cpu_utilization_percent"`
	MemoryUsage     float64          `json:"average_memory_usage_percent"`
	DiskUsage       float64          `json:"average_disk_usage_percent"`
	NetworkIO       NetworkIOStats   `json:"network_io"`
	ResourceCost    float64          `json:"estimated_resource_cost"`
	LastCalculated  time.Time        `json:"last_calculated"`
}

// NetworkIOStats contains network I/O statistics
type NetworkIOStats struct {
	BytesReceived      int64   `json:"bytes_received"`
	BytesTransmitted   int64   `json:"bytes_transmitted"`
	PacketsReceived    int64   `json:"packets_received"`
	PacketsTransmitted int64   `json:"packets_transmitted"`
	ErrorCount         int64   `json:"error_count"`
	DropCount          int64   `json:"drop_count"`
	Throughput         float64 `json:"throughput_mbps"`
}

// ComplianceStatus contains compliance status for a group
type ComplianceStatus struct {
	GroupID         entities.GroupID `json:"group_id"`
	Standard        string           `json:"standard"`
	CompliantAgents int              `json:"compliant_agents"`
	TotalAgents     int              `json:"total_agents"`
	ComplianceRate  float64          `json:"compliance_rate_percent"`
	ViolationCount  int              `json:"violation_count"`
	LastAuditDate   time.Time        `json:"last_audit_date"`
	NextAuditDue    time.Time        `json:"next_audit_due"`
	CertifiedBy     string           `json:"certified_by,omitempty"`
	ExpiresAt       *time.Time       `json:"expires_at,omitempty"`
}

// AutomationExecution represents an automation rule execution
type AutomationExecution struct {
	ID             string                 `json:"id"`
	GroupID        entities.GroupID       `json:"group_id"`
	RuleID         string                 `json:"rule_id"`
	ExecutedAt     time.Time              `json:"executed_at"`
	Status         string                 `json:"status"` // success, failed, partial
	Duration       time.Duration          `json:"duration"`
	AffectedAgents []entities.AgentID     `json:"affected_agents"`
	Result         string                 `json:"result,omitempty"`
	ErrorMessage   string                 `json:"error_message,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// GroupAlert represents an alert for a group
type GroupAlert struct {
	ID              string                 `json:"id"`
	GroupID         entities.GroupID       `json:"group_id"`
	AlertType       string                 `json:"alert_type"`
	Severity        string                 `json:"severity"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	AffectedAgents  []entities.AgentID     `json:"affected_agents"`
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

// GroupMonitoringStatus represents monitoring status for a group
type GroupMonitoringStatus struct {
	GroupID            entities.GroupID `json:"group_id"`
	MonitoringEnabled  bool             `json:"monitoring_enabled"`
	HealthCheckStatus  string           `json:"health_check_status"`
	LastHealthCheck    time.Time        `json:"last_health_check"`
	NextHealthCheck    time.Time        `json:"next_health_check"`
	AlertsEnabled      bool             `json:"alerts_enabled"`
	ActiveAlerts       int              `json:"active_alerts"`
	CriticalAlerts     int              `json:"critical_alerts"`
	MonitoringAgents   int              `json:"monitoring_agents"`
	UnmonitoredAgents  int              `json:"unmonitored_agents"`
	DataCollectionRate float64          `json:"data_collection_rate"`
	LastUpdate         time.Time        `json:"last_update"`
}

// GroupPerformance represents performance metrics for a group
type GroupPerformance struct {
	GroupID             entities.GroupID    `json:"group_id"`
	Period              Period              `json:"period"`
	ResponseTimes       []MetricPoint       `json:"response_times"`
	Throughput          []MetricPoint       `json:"throughput"`
	ErrorRates          []MetricPoint       `json:"error_rates"`
	HealthScores        []MetricPoint       `json:"health_scores"`
	Availability        []MetricPoint       `json:"availability"`
	ResourceUtilization ResourceUtilization `json:"resource_utilization"`
	PerformanceScore    float64             `json:"performance_score"`
	TrendDirection      string              `json:"trend_direction"`
	Bottlenecks         []string            `json:"identified_bottlenecks"`
	Recommendations     []string            `json:"performance_recommendations"`
}

// GroupOptimizationSuggestion represents a group structure optimization suggestion
type GroupOptimizationSuggestion struct {
	Type            string            `json:"type"` // merge, split, reorganize, delete
	GroupID         entities.GroupID  `json:"group_id"`
	TargetGroupID   *entities.GroupID `json:"target_group_id,omitempty"`
	Reason          string            `json:"reason"`
	ExpectedBenefit string            `json:"expected_benefit"`
	Impact          string            `json:"impact"`
	Priority        string            `json:"priority"`
	EstimatedEffort string            `json:"estimated_effort"`
}

// GroupDataExport contains all group data for GDPR export
type GroupDataExport struct {
	Group                *entities.AgentGroup      `json:"group"`
	Statistics           GroupStatistics           `json:"statistics"`
	Policies             []entities.GroupPolicy    `json:"policies"`
	AutomationRules      []entities.AutomationRule `json:"automation_rules"`
	AuditFindings        []entities.AuditFinding   `json:"audit_findings"`
	Alerts               []GroupAlert              `json:"alerts"`
	MembershipHistory    []MembershipChange        `json:"membership_history"`
	ConfigurationHistory []ConfigurationChange     `json:"configuration_history"`
	ExportedAt           time.Time                 `json:"exported_at"`
	RequestedBy          string                    `json:"requested_by"`
}

// GroupRetentionPolicy defines retention rules for group data
type GroupRetentionPolicy struct {
	InactiveGroupRetention     time.Duration `json:"inactive_group_retention"`
	ArchivedGroupRetention     time.Duration `json:"archived_group_retention"`
	StatisticsRetention        time.Duration `json:"statistics_retention"`
	AlertRetention             time.Duration `json:"alert_retention"`
	AuditLogRetention          time.Duration `json:"audit_log_retention"`
	MembershipHistoryRetention time.Duration `json:"membership_history_retention"`
	ConfigHistoryRetention     time.Duration `json:"config_history_retention"`
	AnonymizeAfter             time.Duration `json:"anonymize_after"`
	HardDeleteAfter            time.Duration `json:"hard_delete_after"`
}

// SearchCriteria defines search criteria for groups
type SearchCriteria struct {
	Query         string                `json:"query"`
	Fields        []string              `json:"fields,omitempty"`
	Type          *entities.GroupType   `json:"type,omitempty"`
	Status        *entities.GroupStatus `json:"status,omitempty"`
	Environment   *string               `json:"environment,omitempty"`
	Tags          map[string]string     `json:"tags,omitempty"`
	AgentCount    *RangeFilter          `json:"agent_count,omitempty"`
	HealthScore   *RangeFilter          `json:"health_score,omitempty"`
	CreatedAfter  *time.Time            `json:"created_after,omitempty"`
	CreatedBefore *time.Time            `json:"created_before,omitempty"`
	Limit         int                   `json:"limit"`
	Offset        int                   `json:"offset"`
}

// GroupFilter defines filtering options for groups
type GroupFilter struct {
	IDs           []entities.GroupID     `json:"ids,omitempty"`
	Names         []string               `json:"names,omitempty"`
	Types         []entities.GroupType   `json:"types,omitempty"`
	Statuses      []entities.GroupStatus `json:"statuses,omitempty"`
	Environments  []string               `json:"environments,omitempty"`
	OwnerIDs      []string               `json:"owner_ids,omitempty"`
	Tags          map[string]string      `json:"tags,omitempty"`
	HasAgents     *bool                  `json:"has_agents,omitempty"`
	AgentCount    *RangeFilter           `json:"agent_count,omitempty"`
	HealthScore   *RangeFilter           `json:"health_score,omitempty"`
	CreatedAfter  *time.Time             `json:"created_after,omitempty"`
	CreatedBefore *time.Time             `json:"created_before,omitempty"`
	UpdatedAfter  *time.Time             `json:"updated_after,omitempty"`
	UpdatedBefore *time.Time             `json:"updated_before,omitempty"`
}

// RangeFilter defines a range filter for numeric values
type RangeFilter struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

// ImportOptions defines options for importing groups
type ImportOptions struct {
	OverwriteExisting  bool     `json:"overwrite_existing"`
	ValidateOnly       bool     `json:"validate_only"`
	SkipInvalid        bool     `json:"skip_invalid"`
	DefaultOwner       string   `json:"default_owner,omitempty"`
	DefaultEnvironment string   `json:"default_environment,omitempty"`
	TagPrefix          string   `json:"tag_prefix,omitempty"`
	AllowedTypes       []string `json:"allowed_types,omitempty"`
}

// ImportValidationResult contains validation results for import data
type ImportValidationResult struct {
	Valid             bool     `json:"valid"`
	TotalGroups       int      `json:"total_groups"`
	ValidGroups       int      `json:"valid_groups"`
	InvalidGroups     int      `json:"invalid_groups"`
	Errors            []string `json:"errors,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
	DuplicateNames    []string `json:"duplicate_names,omitempty"`
	MissingReferences []string `json:"missing_references,omitempty"`
}

// MembershipChange represents a change in group membership
type MembershipChange struct {
	ID          string                 `json:"id"`
	GroupID     entities.GroupID       `json:"group_id"`
	AgentID     entities.AgentID       `json:"agent_id"`
	Action      string                 `json:"action"` // added, removed, moved
	ChangedAt   time.Time              `json:"changed_at"`
	ChangedBy   string                 `json:"changed_by"`
	Reason      string                 `json:"reason,omitempty"`
	FromGroupID *entities.GroupID      `json:"from_group_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// ConfigurationChange represents a change in group configuration
type ConfigurationChange struct {
	ID         string                 `json:"id"`
	GroupID    entities.GroupID       `json:"group_id"`
	ChangeType string                 `json:"change_type"`
	Field      string                 `json:"field"`
	OldValue   interface{}            `json:"old_value,omitempty"`
	NewValue   interface{}            `json:"new_value,omitempty"`
	ChangedAt  time.Time              `json:"changed_at"`
	ChangedBy  string                 `json:"changed_by"`
	Reason     string                 `json:"reason,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}
