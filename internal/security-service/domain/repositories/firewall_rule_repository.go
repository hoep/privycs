package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/security-service/domain/entities"
)

// FirewallRuleRepository defines the interface for firewall rule persistence operations
type FirewallRuleRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, rule *entities.FirewallRule) error
	GetByID(ctx context.Context, id entities.FirewallRuleID) (*entities.FirewallRule, error)
	Update(ctx context.Context, rule *entities.FirewallRule) error
	Delete(ctx context.Context, id entities.FirewallRuleID) error

	// Batch Operations
	CreateBatch(ctx context.Context, rules []*entities.FirewallRule) error
	GetByIDs(ctx context.Context, ids []entities.FirewallRuleID) ([]*entities.FirewallRule, error)
	UpdateBatch(ctx context.Context, rules []*entities.FirewallRule) error
	DeleteBatch(ctx context.Context, ids []entities.FirewallRuleID) error

	// Query Operations
	List(ctx context.Context, opts FirewallListOptions) (*FirewallRuleListResult, error)
	Search(ctx context.Context, query string, opts FirewallSearchOptions) (*FirewallRuleListResult, error)
	Count(ctx context.Context, filters map[string]interface{}) (int64, error)

	// Chain and Status Filtering
	GetByChain(ctx context.Context, chain entities.FirewallChain, opts FirewallListOptions) (*FirewallRuleListResult, error)
	GetByStatus(ctx context.Context, status entities.RuleStatus, opts FirewallListOptions) (*FirewallRuleListResult, error)
	GetActiveRules(ctx context.Context) ([]*entities.FirewallRule, error)
	GetInactiveRules(ctx context.Context) ([]*entities.FirewallRule, error)
	GetByPolicyID(ctx context.Context, policyID entities.PolicyID) ([]*entities.FirewallRule, error)

	// Protocol and Network Filtering
	GetByProtocol(ctx context.Context, protocol entities.Protocol, opts FirewallListOptions) (*FirewallRuleListResult, error)
	GetBySourceIP(ctx context.Context, sourceIP string) ([]*entities.FirewallRule, error)
	GetByDestinationIP(ctx context.Context, destinationIP string) ([]*entities.FirewallRule, error)
	GetByIPRange(ctx context.Context, ipRange string) ([]*entities.FirewallRule, error)
	GetByInterface(ctx context.Context, interfaceName string) ([]*entities.FirewallRule, error)

	// Port and Service Filtering
	GetBySourcePort(ctx context.Context, port int) ([]*entities.FirewallRule, error)
	GetByDestinationPort(ctx context.Context, port int) ([]*entities.FirewallRule, error)
	GetByPortRange(ctx context.Context, startPort, endPort int) ([]*entities.FirewallRule, error)
	GetRulesAffectingPort(ctx context.Context, port int, protocol entities.Protocol) ([]*entities.FirewallRule, error)

	// Action and Target Filtering
	GetByAction(ctx context.Context, action entities.FirewallAction) ([]*entities.FirewallRule, error)
	GetNATRules(ctx context.Context) ([]*entities.FirewallRule, error)
	GetLogRules(ctx context.Context) ([]*entities.FirewallRule, error)
	GetByTarget(ctx context.Context, target string) ([]*entities.FirewallRule, error)

	// Priority and Position Management
	GetByPriority(ctx context.Context, minPriority, maxPriority int) ([]*entities.FirewallRule, error)
	GetRulesByPosition(ctx context.Context, chain entities.FirewallChain) ([]*entities.FirewallRule, error)
	UpdatePositions(ctx context.Context, chain entities.FirewallChain, rulePositions map[entities.FirewallRuleID]int) error
	GetNextPosition(ctx context.Context, chain entities.FirewallChain) (int, error)
	ReorderRules(ctx context.Context, chain entities.FirewallChain, ruleOrder []entities.FirewallRuleID) error

	// Rule Analysis and Validation
	FindConflictingRules(ctx context.Context, rule *entities.FirewallRule) ([]*entities.FirewallRule, error)
	FindDuplicateRules(ctx context.Context, rule *entities.FirewallRule) ([]*entities.FirewallRule, error)
	FindUnreachableRules(ctx context.Context, chain entities.FirewallChain) ([]*entities.FirewallRule, error)
	ValidateRule(ctx context.Context, rule *entities.FirewallRule) (*FirewallValidationResult, error)
	AnalyzeRuleImpact(ctx context.Context, id entities.FirewallRuleID) (*FirewallImpactAnalysis, error)

	// Rule Testing and Simulation
	TestRuleMatching(ctx context.Context, rule *entities.FirewallRule, testPacket *NetworkPacket) (*RuleMatchResult, error)
	SimulateTraffic(ctx context.Context, chain entities.FirewallChain, packet *NetworkPacket) (*TrafficSimulationResult, error)
	GetMatchingRules(ctx context.Context, packet *NetworkPacket) ([]*entities.FirewallRule, error)

	// Rule Sets and Groups
	CreateRuleSet(ctx context.Context, ruleSet *FirewallRuleSet) error
	GetRuleSet(ctx context.Context, setID string) (*FirewallRuleSet, error)
	UpdateRuleSet(ctx context.Context, ruleSet *FirewallRuleSet) error
	DeleteRuleSet(ctx context.Context, setID string) error
	GetRuleSets(ctx context.Context, opts FirewallListOptions) (*FirewallRuleSetListResult, error)
	AddRuleToSet(ctx context.Context, setID string, ruleID entities.FirewallRuleID) error
	RemoveRuleFromSet(ctx context.Context, setID string, ruleID entities.FirewallRuleID) error

	// Rule Templates
	CreateTemplate(ctx context.Context, template *FirewallRuleTemplate) error
	GetTemplate(ctx context.Context, templateID string) (*FirewallRuleTemplate, error)
	GetTemplates(ctx context.Context) ([]*FirewallRuleTemplate, error)
	CreateRuleFromTemplate(ctx context.Context, templateID string, params map[string]string, createdBy string) (*entities.FirewallRule, error)

	// Statistics and Metrics
	GetRuleStatistics(ctx context.Context, from, to time.Time) (*FirewallRuleStatistics, error)
	GetRuleUsageStats(ctx context.Context, id entities.FirewallRuleID, from, to time.Time) (*RuleUsageStats, error)
	GetChainStatistics(ctx context.Context, chain entities.FirewallChain) (*ChainStatistics, error)
	GetProtocolDistribution(ctx context.Context) (map[entities.Protocol]int64, error)
	GetActionDistribution(ctx context.Context) (map[entities.FirewallAction]int64, error)

	// Performance and Optimization
	GetPerformanceMetrics(ctx context.Context, from, to time.Time) (*FirewallPerformanceMetrics, error)
	AnalyzeRuleComplexity(ctx context.Context, id entities.FirewallRuleID) (*RuleComplexityAnalysis, error)
	GetOptimizationSuggestions(ctx context.Context, chain entities.FirewallChain) ([]*OptimizationSuggestion, error)

	// Compliance and Audit
	GetAuditTrail(ctx context.Context, id entities.FirewallRuleID, from, to time.Time) ([]*FirewallAuditEntry, error)
	RecordRuleExecution(ctx context.Context, execution *RuleExecution) error
	GetExecutionHistory(ctx context.Context, id entities.FirewallRuleID, from, to time.Time) ([]*RuleExecution, error)
	GetComplianceReport(ctx context.Context, complianceType string, from, to time.Time) (*ComplianceReport, error)

	// Tag and Metadata Management
	GetByTags(ctx context.Context, tags []string, matchAll bool) ([]*entities.FirewallRule, error)
	AddTag(ctx context.Context, id entities.FirewallRuleID, tag string) error
	RemoveTag(ctx context.Context, id entities.FirewallRuleID, tag string) error
	GetTagCloud(ctx context.Context) (map[string]int, error)

	// Backup and Restore
	ExportRules(ctx context.Context, ids []entities.FirewallRuleID) (*FirewallExport, error)
	ImportRules(ctx context.Context, export *FirewallExport, createdBy string) ([]*entities.FirewallRule, error)
	BackupRuleSet(ctx context.Context, chain entities.FirewallChain) (*FirewallBackup, error)
	RestoreRuleSet(ctx context.Context, backup *FirewallBackup) error

	// System Integration
	GenerateIptablesConfig(ctx context.Context, chain entities.FirewallChain) (string, error)
	ApplyRulesToSystem(ctx context.Context, chain entities.FirewallChain) (*SystemApplyResult, error)
	SynchronizeWithSystem(ctx context.Context) (*SyncResult, error)
	ValidateSystemRules(ctx context.Context) (*SystemValidationResult, error)

	// Cleanup and Maintenance
	ArchiveOldRules(ctx context.Context, olderThan time.Time) (int64, error)
	DeleteArchivedRules(ctx context.Context, olderThan time.Time) (int64, error)
	CleanupOrphanedRules(ctx context.Context) (int64, error)
	OptimizeDatabase(ctx context.Context) error
}

// Supporting structures for firewall repository operations

// FirewallListOptions provides pagination and sorting for firewall rules
type FirewallListOptions struct {
	Offset          int
	Limit           int
	SortBy          string
	SortOrder       string // "asc" or "desc"
	Filters         map[string]interface{}
	IncludeInactive bool
}

// FirewallSearchOptions provides search-specific options
type FirewallSearchOptions struct {
	FirewallListOptions
	SearchFields []string
}

// FirewallRuleListResult represents a paginated list of firewall rules
type FirewallRuleListResult struct {
	Rules   []*entities.FirewallRule
	Total   int64
	Offset  int
	Limit   int
	HasMore bool
}

// FirewallValidationResult represents firewall rule validation results
type FirewallValidationResult struct {
	IsValid         bool
	Errors          []string
	Warnings        []string
	Suggestions     []string
	IptablesCommand string
	EstimatedImpact string
}

// FirewallImpactAnalysis represents analysis of firewall rule impact
type FirewallImpactAnalysis struct {
	RuleID               entities.FirewallRuleID
	AffectedTraffic      []string
	ConflictingRules     []*entities.FirewallRule
	PerformanceImpact    string
	SecurityImplications []string
	RecommendedActions   []string
}

// NetworkPacket represents a network packet for testing
type NetworkPacket struct {
	SourceIP        string
	DestinationIP   string
	SourcePort      int
	DestinationPort int
	Protocol        entities.Protocol
	Interface       string
	Direction       string // "inbound", "outbound", "forward"
	Payload         []byte
	Headers         map[string]string
}

// RuleMatchResult represents the result of rule matching
type RuleMatchResult struct {
	Matched         bool
	MatchedRule     *entities.FirewallRule
	Action          entities.FirewallAction
	Decision        string
	ExecutionTime   time.Duration
	MatchedCriteria []string
}

// TrafficSimulationResult represents traffic simulation results
type TrafficSimulationResult struct {
	Allowed        bool
	FinalAction    entities.FirewallAction
	MatchedRules   []*entities.FirewallRule
	ProcessingPath []string
	ExecutionTime  time.Duration
	DroppedAt      string
	LogEntries     []string
}

// FirewallRuleSet represents a group of related firewall rules
type FirewallRuleSet struct {
	ID          string
	Name        string
	Description string
	Chain       entities.FirewallChain
	Rules       []entities.FirewallRuleID
	Tags        []string
	CreatedAt   time.Time
	CreatedBy   string
	UpdatedAt   time.Time
	UpdatedBy   string
}

// FirewallRuleSetListResult represents a paginated list of rule sets
type FirewallRuleSetListResult struct {
	RuleSets []*FirewallRuleSet
	Total    int64
	Offset   int
	Limit    int
	HasMore  bool
}

// FirewallRuleTemplate represents a template for creating firewall rules
type FirewallRuleTemplate struct {
	ID          string
	Name        string
	Description string
	Category    string
	Template    *entities.FirewallRule
	Parameters  map[string]TemplateParameter
	CreatedAt   time.Time
	CreatedBy   string
}

// TemplateParameter represents a parameter in a rule template
type TemplateParameter struct {
	Name         string
	Type         string
	DefaultValue string
	Required     bool
	Description  string
	Validation   string
}

// FirewallRuleStatistics represents firewall rule statistics
type FirewallRuleStatistics struct {
	TotalRules             int64
	ActiveRules            int64
	InactiveRules          int64
	RulesByChain           map[entities.FirewallChain]int64
	RulesByProtocol        map[entities.Protocol]int64
	RulesByAction          map[entities.FirewallAction]int64
	AverageRulesPerChain   float64
	MostUsedPorts          []PortUsageStat
	TopSourceNetworks      []NetworkUsageStat
	TopDestinationNetworks []NetworkUsageStat
}

// RuleUsageStats represents usage statistics for a specific rule
type RuleUsageStats struct {
	RuleID         entities.FirewallRuleID
	MatchCount     int64
	LastMatchTime  time.Time
	AverageMatches float64
	PeakMatches    int64
	MatchesByHour  map[int]int64
	MatchesByDay   map[string]int64
}

// ChainStatistics represents statistics for a firewall chain
type ChainStatistics struct {
	Chain           entities.FirewallChain
	TotalRules      int64
	ActiveRules     int64
	AveragePosition float64
	ComplexityScore int
	ProcessingTime  time.Duration
}

// PortUsageStat represents port usage statistics
type PortUsageStat struct {
	Port     int
	Protocol entities.Protocol
	Count    int64
}

// NetworkUsageStat represents network usage statistics
type NetworkUsageStat struct {
	Network string
	Count   int64
}

// FirewallPerformanceMetrics represents performance metrics
type FirewallPerformanceMetrics struct {
	TotalPacketsProcessed     int64
	AverageProcessingTime     time.Duration
	ProcessingTimeByChain     map[entities.FirewallChain]time.Duration
	RuleEvaluationCount       map[entities.FirewallRuleID]int64
	BottleneckRules           []*entities.FirewallRule
	OptimizationOpportunities []string
}

// RuleComplexityAnalysis represents rule complexity analysis
type RuleComplexityAnalysis struct {
	RuleID                  entities.FirewallRuleID
	ComplexityScore         int
	Factors                 map[string]int
	ProcessingTime          time.Duration
	OptimizationSuggestions []string
}

// OptimizationSuggestion represents an optimization suggestion
type OptimizationSuggestion struct {
	Type        string
	Description string
	Impact      string
	Confidence  float64
	Actions     []string
}

// FirewallAuditEntry represents an audit log entry for firewall rules
type FirewallAuditEntry struct {
	Timestamp time.Time
	UserID    string
	Action    string
	RuleID    entities.FirewallRuleID
	Changes   map[string]interface{}
	IPAddress string
	UserAgent string
	Result    string
}

// RuleExecution represents a firewall rule execution record
type RuleExecution struct {
	ID             string
	RuleID         entities.FirewallRuleID
	ExecutedAt     time.Time
	SourceIP       string
	DestinationIP  string
	Protocol       entities.Protocol
	Action         entities.FirewallAction
	Decision       string
	ProcessingTime time.Duration
	PacketSize     int
	Interface      string
}

// ComplianceReport represents a compliance report
type ComplianceReport struct {
	ComplianceType  string
	GeneratedAt     time.Time
	Period          string
	TotalRules      int64
	CompliantRules  int64
	ViolationCount  int64
	Violations      []ComplianceViolation
	Recommendations []string
}

// ComplianceViolation represents a compliance violation
type ComplianceViolation struct {
	RuleID         entities.FirewallRuleID
	ViolationType  string
	Description    string
	Severity       string
	Recommendation string
}

// FirewallExport represents exported firewall rules
type FirewallExport struct {
	Version    string
	ExportedAt time.Time
	ExportedBy string
	Rules      []*entities.FirewallRule
	RuleSets   []*FirewallRuleSet
	Metadata   map[string]string
}

// FirewallBackup represents a firewall backup
type FirewallBackup struct {
	BackupID   string
	Chain      entities.FirewallChain
	Rules      []*entities.FirewallRule
	BackupType string
	CreatedAt  time.Time
	CreatedBy  string
	Checksum   string
}

// SystemApplyResult represents the result of applying rules to the system
type SystemApplyResult struct {
	Success        bool
	AppliedRules   []entities.FirewallRuleID
	FailedRules    []entities.FirewallRuleID
	Errors         []string
	Warnings       []string
	SystemCommands []string
}

// SyncResult represents the result of synchronizing with the system
type SyncResult struct {
	Success         bool
	AddedRules      []entities.FirewallRuleID
	UpdatedRules    []entities.FirewallRuleID
	RemovedRules    []entities.FirewallRuleID
	Conflicts       []string
	Recommendations []string
}

// SystemValidationResult represents system validation results
type SystemValidationResult struct {
	IsValid            bool
	MissingRules       []entities.FirewallRuleID
	UnknownRules       []string
	ConfigIssues       []string
	RecommendedActions []string
}
