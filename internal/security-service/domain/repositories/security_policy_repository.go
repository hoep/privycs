package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/security-service/domain/entities"
)

// SecurityPolicyRepository defines the interface for security policy persistence operations
type SecurityPolicyRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, policy *entities.SecurityPolicy) error
	GetByID(ctx context.Context, id entities.PolicyID) (*entities.SecurityPolicy, error)
	Update(ctx context.Context, policy *entities.SecurityPolicy) error
	Delete(ctx context.Context, id entities.PolicyID) error

	// Batch Operations
	CreateBatch(ctx context.Context, policies []*entities.SecurityPolicy) error
	GetByIDs(ctx context.Context, ids []entities.PolicyID) ([]*entities.SecurityPolicy, error)
	UpdateBatch(ctx context.Context, policies []*entities.SecurityPolicy) error
	DeleteBatch(ctx context.Context, ids []entities.PolicyID) error

	// Query Operations
	List(ctx context.Context, opts ListOptions) (*PolicyListResult, error)
	Search(ctx context.Context, query string, opts SearchOptions) (*PolicyListResult, error)
	Count(ctx context.Context, filters map[string]interface{}) (int64, error)

	// Status and Type Filtering
	GetByStatus(ctx context.Context, status entities.PolicyStatus, opts ListOptions) (*PolicyListResult, error)
	GetByType(ctx context.Context, policyType entities.PolicyType, opts ListOptions) (*PolicyListResult, error)
	GetActiveByType(ctx context.Context, policyType entities.PolicyType) ([]*entities.SecurityPolicy, error)
	GetByCreatedBy(ctx context.Context, createdBy string, opts ListOptions) (*PolicyListResult, error)

	// Version Management
	GetByVersion(ctx context.Context, id entities.PolicyID, version int) (*entities.SecurityPolicy, error)
	GetVersionHistory(ctx context.Context, id entities.PolicyID) ([]*PolicyVersion, error)
	GetLatestVersion(ctx context.Context, id entities.PolicyID) (*entities.SecurityPolicy, error)
	CreateVersion(ctx context.Context, policy *entities.SecurityPolicy) error

	// Policy Evaluation and Analysis
	GetPoliciesForEvaluation(ctx context.Context, resourceType string, action string) ([]*entities.SecurityPolicy, error)
	GetConflictingPolicies(ctx context.Context, policy *entities.SecurityPolicy) ([]*entities.SecurityPolicy, error)
	AnalyzePolicyImpact(ctx context.Context, id entities.PolicyID) (*PolicyImpactAnalysis, error)
	ValidatePolicyRules(ctx context.Context, policy *entities.SecurityPolicy) (*PolicyValidationResult, error)

	// Rule Management
	AddRule(ctx context.Context, policyID entities.PolicyID, rule entities.PolicyRule) error
	UpdateRule(ctx context.Context, policyID entities.PolicyID, ruleID string, rule entities.PolicyRule) error
	RemoveRule(ctx context.Context, policyID entities.PolicyID, ruleID string) error
	GetRulesByPriority(ctx context.Context, policyID entities.PolicyID) ([]entities.PolicyRule, error)
	ReorderRules(ctx context.Context, policyID entities.PolicyID, ruleOrder []string) error

	// Policy Templates and Inheritance
	CreateTemplate(ctx context.Context, policy *entities.SecurityPolicy, templateName string) error
	GetTemplates(ctx context.Context) ([]*PolicyTemplate, error)
	CreateFromTemplate(ctx context.Context, templateName string, name string, createdBy string) (*entities.SecurityPolicy, error)
	GetDerivedPolicies(ctx context.Context, templateID entities.PolicyID) ([]*entities.SecurityPolicy, error)

	// Compliance and Audit
	GetPoliciesByCompliance(ctx context.Context, complianceType string, opts ListOptions) (*PolicyListResult, error)
	GetAuditTrail(ctx context.Context, id entities.PolicyID, from, to time.Time) ([]*PolicyAuditEntry, error)
	RecordPolicyExecution(ctx context.Context, id entities.PolicyID, execution *PolicyExecution) error
	GetExecutionHistory(ctx context.Context, id entities.PolicyID, from, to time.Time) ([]*PolicyExecution, error)

	// Performance and Statistics
	GetPolicyStats(ctx context.Context, from, to time.Time) (*PolicyStatistics, error)
	GetExecutionMetrics(ctx context.Context, id entities.PolicyID, from, to time.Time) (*PolicyExecutionMetrics, error)
	GetPerformanceAnalysis(ctx context.Context, id entities.PolicyID) (*PolicyPerformanceAnalysis, error)

	// Tag and Metadata Management
	GetByTags(ctx context.Context, tags []string, matchAll bool) ([]*entities.SecurityPolicy, error)
	AddTag(ctx context.Context, id entities.PolicyID, tag string) error
	RemoveTag(ctx context.Context, id entities.PolicyID, tag string) error
	GetTagCloud(ctx context.Context) (map[string]int, error)
	SetMetadata(ctx context.Context, id entities.PolicyID, key, value string) error
	GetMetadata(ctx context.Context, id entities.PolicyID, key string) (string, error)

	// Policy Dependencies and Relationships
	GetDependencies(ctx context.Context, id entities.PolicyID) ([]*entities.SecurityPolicy, error)
	GetDependents(ctx context.Context, id entities.PolicyID) ([]*entities.SecurityPolicy, error)
	AddDependency(ctx context.Context, policyID, dependsOnID entities.PolicyID) error
	RemoveDependency(ctx context.Context, policyID, dependsOnID entities.PolicyID) error
	ValidateDependencies(ctx context.Context, id entities.PolicyID) (*DependencyValidationResult, error)

	// Backup and Restore
	ExportPolicies(ctx context.Context, ids []entities.PolicyID) (*PolicyExport, error)
	ImportPolicies(ctx context.Context, export *PolicyExport, createdBy string) ([]*entities.SecurityPolicy, error)
	BackupPolicy(ctx context.Context, id entities.PolicyID) (*PolicyBackup, error)
	RestorePolicy(ctx context.Context, backup *PolicyBackup) (*entities.SecurityPolicy, error)

	// Cleanup and Maintenance
	ArchiveOldPolicies(ctx context.Context, olderThan time.Time) (int64, error)
	DeleteArchivedPolicies(ctx context.Context, olderThan time.Time) (int64, error)
	OptimizePolicyDatabase(ctx context.Context) error
	ValidateRepository(ctx context.Context) (*RepositoryValidationResult, error)
}

// Supporting structures for repository operations

// ListOptions provides pagination and sorting options
type ListOptions struct {
	Offset    int
	Limit     int
	SortBy    string
	SortOrder string // "asc" or "desc"
	Filters   map[string]interface{}
}

// SearchOptions provides search-specific options
type SearchOptions struct {
	ListOptions
	IncludeInactive bool
	SearchFields    []string
}

// PolicyListResult represents a paginated list of policies
type PolicyListResult struct {
	Policies []*entities.SecurityPolicy
	Total    int64
	Offset   int
	Limit    int
	HasMore  bool
}

// PolicyVersion represents a versioned policy
type PolicyVersion struct {
	Version   int
	Policy    *entities.SecurityPolicy
	CreatedAt time.Time
	CreatedBy string
	Changes   []string
}

// PolicyImpactAnalysis represents analysis of policy impact
type PolicyImpactAnalysis struct {
	AffectedResources    []string
	ConflictingPolicies  []*entities.SecurityPolicy
	PerformanceImpact    string
	SecurityImplications []string
	RecommendedActions   []string
}

// PolicyValidationResult represents policy validation results
type PolicyValidationResult struct {
	IsValid     bool
	Errors      []string
	Warnings    []string
	Suggestions []string
}

// PolicyTemplate represents a policy template
type PolicyTemplate struct {
	Name        string
	Description string
	Template    *entities.SecurityPolicy
	Category    string
	CreatedAt   time.Time
	CreatedBy   string
}

// PolicyAuditEntry represents an audit log entry for policies
type PolicyAuditEntry struct {
	Timestamp time.Time
	UserID    string
	Action    string
	PolicyID  entities.PolicyID
	Changes   map[string]interface{}
	IPAddress string
	UserAgent string
}

// PolicyExecution represents a policy execution record
type PolicyExecution struct {
	ID             string
	PolicyID       entities.PolicyID
	ExecutedAt     time.Time
	Duration       time.Duration
	Result         string
	ResourceID     string
	UserID         string
	Context        map[string]interface{}
	RulesEvaluated int
	Action         entities.PolicyAction
	Success        bool
	ErrorMessage   string
}

// PolicyStatistics represents policy usage statistics
type PolicyStatistics struct {
	TotalPolicies        int64
	ActivePolicies       int64
	InactivePolicies     int64
	PendingPolicies      int64
	ArchivedPolicies     int64
	PoliciesByType       map[entities.PolicyType]int64
	ExecutionsToday      int64
	ExecutionsThisWeek   int64
	AverageExecutionTime time.Duration
	TopExecutedPolicies  []*PolicyExecutionStat
}

// PolicyExecutionStat represents execution statistics for a policy
type PolicyExecutionStat struct {
	PolicyID       entities.PolicyID
	PolicyName     string
	ExecutionCount int64
	AverageTime    time.Duration
	SuccessRate    float64
}

// PolicyExecutionMetrics represents detailed execution metrics
type PolicyExecutionMetrics struct {
	PolicyID             entities.PolicyID
	TotalExecutions      int64
	SuccessfulExecutions int64
	FailedExecutions     int64
	AverageExecutionTime time.Duration
	MinExecutionTime     time.Duration
	MaxExecutionTime     time.Duration
	ExecutionsByHour     map[int]int64
	ExecutionsByDay      map[string]int64
	ErrorFrequency       map[string]int64
}

// PolicyPerformanceAnalysis represents performance analysis
type PolicyPerformanceAnalysis struct {
	PolicyID                entities.PolicyID
	ComplexityScore         int
	OptimizationSuggestions []string
	BottleneckRules         []string
	RecommendedTimeout      int
	ResourceUsage           map[string]float64
}

// DependencyValidationResult represents dependency validation results
type DependencyValidationResult struct {
	IsValid              bool
	CircularDependencies [][]entities.PolicyID
	MissingDependencies  []entities.PolicyID
	Warnings             []string
}

// PolicyExport represents exported policies
type PolicyExport struct {
	Version      string
	ExportedAt   time.Time
	ExportedBy   string
	Policies     []*entities.SecurityPolicy
	Dependencies map[entities.PolicyID][]entities.PolicyID
	Metadata     map[string]string
}

// PolicyBackup represents a policy backup
type PolicyBackup struct {
	BackupID   string
	PolicyID   entities.PolicyID
	Policy     *entities.SecurityPolicy
	BackupType string // "manual", "scheduled", "pre_update"
	CreatedAt  time.Time
	CreatedBy  string
	Checksum   string
	Size       int64
}

// RepositoryValidationResult represents repository validation results
type RepositoryValidationResult struct {
	IsHealthy          bool
	CorruptedPolicies  []entities.PolicyID
	OrphanedRecords    []string
	IntegrityIssues    []string
	PerformanceIssues  []string
	RecommendedActions []string
}
