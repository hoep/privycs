package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/security-service/domain/entities"
)

// ACLRepository defines the interface for Access Control List persistence operations
type ACLRepository interface {
	// Basic CRUD Operations
	Create(ctx context.Context, acl *entities.ACL) error
	GetByID(ctx context.Context, id entities.ACLID) (*entities.ACL, error)
	Update(ctx context.Context, acl *entities.ACL) error
	Delete(ctx context.Context, id entities.ACLID) error

	// Batch Operations
	CreateBatch(ctx context.Context, acls []*entities.ACL) error
	GetByIDs(ctx context.Context, ids []entities.ACLID) ([]*entities.ACL, error)
	UpdateBatch(ctx context.Context, acls []*entities.ACL) error
	DeleteBatch(ctx context.Context, ids []entities.ACLID) error

	// Query Operations
	List(ctx context.Context, opts ACLListOptions) (*ACLListResult, error)
	Search(ctx context.Context, query string, opts ACLSearchOptions) (*ACLListResult, error)
	Count(ctx context.Context, filters map[string]interface{}) (int64, error)

	// Resource-based Filtering
	GetByResource(ctx context.Context, resource entities.Resource) ([]*entities.ACL, error)
	GetByResourceType(ctx context.Context, resourceType entities.ResourceType) ([]*entities.ACL, error)
	GetByResourcePath(ctx context.Context, resourcePath string) ([]*entities.ACL, error)
	GetACLsForResourceAccess(ctx context.Context, resource entities.Resource, action string) ([]*entities.ACL, error)

	// Principal-based Filtering
	GetByPrincipal(ctx context.Context, principal entities.Principal) ([]*entities.ACL, error)
	GetByPrincipalType(ctx context.Context, principalType entities.PrincipalType) ([]*entities.ACL, error)
	GetByUser(ctx context.Context, userID string) ([]*entities.ACL, error)
	GetByGroup(ctx context.Context, groupID string) ([]*entities.ACL, error)
	GetByRole(ctx context.Context, roleID string) ([]*entities.ACL, error)

	// Permission-based Operations
	CheckPermission(ctx context.Context, principal entities.Principal, resource entities.Resource, permission entities.Permission, context map[string]interface{}) (*PermissionResult, error)
	GetEffectivePermissions(ctx context.Context, principal entities.Principal, resource entities.Resource) (*EffectivePermissions, error)
	GetGrantedPermissions(ctx context.Context, principal entities.Principal) ([]*GrantedPermission, error)
	GetResourcePermissions(ctx context.Context, resource entities.Resource) ([]*ResourcePermission, error)

	// Status and Lifecycle Management
	GetByStatus(ctx context.Context, status entities.ACLStatus) ([]*entities.ACL, error)
	GetActiveACLs(ctx context.Context) ([]*entities.ACL, error)
	GetInactiveACLs(ctx context.Context) ([]*entities.ACL, error)
	ActivateACL(ctx context.Context, id entities.ACLID, userID string) error
	DeactivateACL(ctx context.Context, id entities.ACLID, userID string) error

	// Entry Management
	AddEntry(ctx context.Context, aclID entities.ACLID, entry entities.ACLEntry) error
	UpdateEntry(ctx context.Context, aclID entities.ACLID, entryID string, entry entities.ACLEntry) error
	RemoveEntry(ctx context.Context, aclID entities.ACLID, entryID string) error
	GetEntries(ctx context.Context, aclID entities.ACLID) ([]entities.ACLEntry, error)
	GetEntriesByPrincipal(ctx context.Context, aclID entities.ACLID, principal entities.Principal) ([]entities.ACLEntry, error)

	// Inheritance Management
	GetInheritanceChain(ctx context.Context, id entities.ACLID) ([]*entities.ACL, error)
	GetChildACLs(ctx context.Context, parentID entities.ACLID) ([]*entities.ACL, error)
	AddInheritance(ctx context.Context, childID, parentID entities.ACLID) error
	RemoveInheritance(ctx context.Context, childID, parentID entities.ACLID) error
	ValidateInheritance(ctx context.Context, id entities.ACLID) (*InheritanceValidationResult, error)
	ResolveInheritedPermissions(ctx context.Context, id entities.ACLID, principal entities.Principal) (*InheritedPermissions, error)

	// Policy Integration
	GetByPolicyID(ctx context.Context, policyID entities.PolicyID) ([]*entities.ACL, error)
	LinkToPolicy(ctx context.Context, aclID entities.ACLID, policyID entities.PolicyID) error
	UnlinkFromPolicy(ctx context.Context, aclID entities.ACLID, policyID entities.PolicyID) error

	// Analysis and Validation
	AnalyzeACL(ctx context.Context, id entities.ACLID) (*ACLAnalysis, error)
	FindConflictingACLs(ctx context.Context, acl *entities.ACL) ([]*entities.ACL, error)
	FindRedundantEntries(ctx context.Context, id entities.ACLID) ([]entities.ACLEntry, error)
	ValidateACL(ctx context.Context, acl *entities.ACL) (*ACLValidationResult, error)
	GetAccessMatrix(ctx context.Context, principals []entities.Principal, resources []entities.Resource) (*AccessMatrix, error)

	// Time-based Access Control
	GetExpiringACLs(ctx context.Context, within time.Duration) ([]*entities.ACL, error)
	GetExpiredACLs(ctx context.Context) ([]*entities.ACL, error)
	CleanupExpiredEntries(ctx context.Context) (int64, error)

	// Audit and Compliance
	GetAuditTrail(ctx context.Context, id entities.ACLID, from, to time.Time) ([]*ACLAuditEntry, error)
	RecordAccessAttempt(ctx context.Context, attempt *AccessAttempt) error
	GetAccessHistory(ctx context.Context, principal entities.Principal, resource entities.Resource, from, to time.Time) ([]*AccessAttempt, error)
	GenerateComplianceReport(ctx context.Context, from, to time.Time) (*ACLComplianceReport, error)

	// Statistics and Metrics
	GetACLStatistics(ctx context.Context, from, to time.Time) (*ACLStatistics, error)
	GetUsageStats(ctx context.Context, id entities.ACLID, from, to time.Time) (*ACLUsageStats, error)
	GetPrincipalStats(ctx context.Context, principal entities.Principal) (*PrincipalStats, error)
	GetResourceStats(ctx context.Context, resource entities.Resource) (*ResourceStats, error)

	// Performance and Optimization
	GetPerformanceMetrics(ctx context.Context, from, to time.Time) (*ACLPerformanceMetrics, error)
	OptimizeACL(ctx context.Context, id entities.ACLID) (*OptimizationResult, error)
	GetOptimizationSuggestions(ctx context.Context, id entities.ACLID) ([]*OptimizationSuggestion, error)

	// Template and Blueprint Management
	CreateTemplate(ctx context.Context, template *ACLTemplate) error
	GetTemplate(ctx context.Context, templateID string) (*ACLTemplate, error)
	GetTemplates(ctx context.Context) ([]*ACLTemplate, error)
	CreateFromTemplate(ctx context.Context, templateID string, resource entities.Resource, name string, createdBy string) (*entities.ACL, error)

	// Bulk Operations
	BulkPermissionUpdate(ctx context.Context, updates []PermissionUpdate) (*BulkUpdateResult, error)
	BulkPrincipalUpdate(ctx context.Context, principalMapping map[string]string) (*BulkUpdateResult, error)
	BulkResourceUpdate(ctx context.Context, resourceMapping map[string]string) (*BulkUpdateResult, error)

	// Tag and Metadata Management
	GetByTags(ctx context.Context, tags []string, matchAll bool) ([]*entities.ACL, error)
	AddTag(ctx context.Context, id entities.ACLID, tag string) error
	RemoveTag(ctx context.Context, id entities.ACLID, tag string) error
	GetTagCloud(ctx context.Context) (map[string]int, error)

	// Backup and Restore
	ExportACLs(ctx context.Context, ids []entities.ACLID) (*ACLExport, error)
	ImportACLs(ctx context.Context, export *ACLExport, createdBy string) ([]*entities.ACL, error)
	BackupACL(ctx context.Context, id entities.ACLID) (*ACLBackup, error)
	RestoreACL(ctx context.Context, backup *ACLBackup) (*entities.ACL, error)

	// System Integration
	SyncWithExternalSystem(ctx context.Context, systemID string) (*SyncResult, error)
	ExportToLDAP(ctx context.Context, ids []entities.ACLID) (*LDAPExport, error)
	ImportFromLDAP(ctx context.Context, ldapConfig *LDAPConfig) ([]*entities.ACL, error)

	// Cleanup and Maintenance
	ArchiveOldACLs(ctx context.Context, olderThan time.Time) (int64, error)
	DeleteArchivedACLs(ctx context.Context, olderThan time.Time) (int64, error)
	CleanupUnusedACLs(ctx context.Context, unusedSince time.Time) (int64, error)
	OptimizeDatabase(ctx context.Context) error
}

// Supporting structures for ACL repository operations

// ACLListOptions provides pagination and sorting for ACLs
type ACLListOptions struct {
	Offset          int
	Limit           int
	SortBy          string
	SortOrder       string
	Filters         map[string]interface{}
	IncludeInactive bool
}

// ACLSearchOptions provides search-specific options
type ACLSearchOptions struct {
	ACLListOptions
	SearchFields []string
}

// ACLListResult represents a paginated list of ACLs
type ACLListResult struct {
	ACLs    []*entities.ACL
	Total   int64
	Offset  int
	Limit   int
	HasMore bool
}

// PermissionResult represents the result of a permission check
type PermissionResult struct {
	Allowed         bool
	Decision        entities.EffectType
	MatchingACLs    []*entities.ACL
	MatchingEntries []entities.ACLEntry
	DenialReason    string
	EvaluationPath  []string
	ProcessingTime  time.Duration
}

// EffectivePermissions represents all effective permissions for a principal on a resource
type EffectivePermissions struct {
	Principal   entities.Principal
	Resource    entities.Resource
	Permissions []entities.Permission
	Sources     []*PermissionSource
	Conflicts   []PermissionConflict
}

// PermissionSource represents the source of a permission
type PermissionSource struct {
	ACLID      entities.ACLID
	EntryID    string
	Permission entities.Permission
	Effect     entities.EffectType
	Priority   int
}

// PermissionConflict represents a conflict between permissions
type PermissionConflict struct {
	Permission   entities.Permission
	AllowSources []*PermissionSource
	DenySources  []*PermissionSource
	Resolution   string
}

// GrantedPermission represents a granted permission
type GrantedPermission struct {
	Resource   entities.Resource
	Permission entities.Permission
	Source     *PermissionSource
}

// ResourcePermission represents permissions on a resource
type ResourcePermission struct {
	Resource    entities.Resource
	Principal   entities.Principal
	Permissions []entities.Permission
	Effect      entities.EffectType
}

// InheritanceValidationResult represents inheritance validation results
type InheritanceValidationResult struct {
	IsValid             bool
	CircularReferences  [][]entities.ACLID
	MissingParents      []entities.ACLID
	DepthExceeded       []entities.ACLID
	ConflictingSettings []string
}

// InheritedPermissions represents permissions inherited from parent ACLs
type InheritedPermissions struct {
	DirectPermissions    []entities.Permission
	InheritedPermissions []InheritedPermission
	ConflictResolution   map[entities.Permission]entities.EffectType
}

// InheritedPermission represents a permission inherited from a parent ACL
type InheritedPermission struct {
	Permission entities.Permission
	ParentACL  entities.ACLID
	Effect     entities.EffectType
	Depth      int
}

// ACLAnalysis represents comprehensive ACL analysis
type ACLAnalysis struct {
	ACLID                entities.ACLID
	ComplexityScore      int
	EntryCount           int
	PrincipalCount       int
	PermissionCount      int
	ConflictCount        int
	RedundancyCount      int
	PerformanceImpact    string
	SecurityImplications []string
	Recommendations      []string
}

// ACLValidationResult represents ACL validation results
type ACLValidationResult struct {
	IsValid     bool
	Errors      []string
	Warnings    []string
	Suggestions []string
}

// AccessMatrix represents an access control matrix
type AccessMatrix struct {
	Principals []entities.Principal
	Resources  []entities.Resource
	Matrix     map[string]map[string][]entities.Permission // [principal][resource] -> permissions
	Conflicts  []MatrixConflict
}

// MatrixConflict represents a conflict in the access matrix
type MatrixConflict struct {
	Principal    entities.Principal
	Resource     entities.Resource
	Permission   entities.Permission
	ConflictType string
	Description  string
}

// ACLAuditEntry represents an audit log entry for ACLs
type ACLAuditEntry struct {
	Timestamp time.Time
	UserID    string
	Action    string
	ACLID     entities.ACLID
	EntryID   string
	Changes   map[string]interface{}
	IPAddress string
	Result    string
}

// AccessAttempt represents an access attempt record
type AccessAttempt struct {
	ID         string
	Timestamp  time.Time
	Principal  entities.Principal
	Resource   entities.Resource
	Permission entities.Permission
	Result     bool
	ACLID      entities.ACLID
	EntryID    string
	IPAddress  string
	UserAgent  string
	Context    map[string]interface{}
}

// ACLComplianceReport represents a compliance report for ACLs
type ACLComplianceReport struct {
	GeneratedAt     time.Time
	Period          string
	TotalACLs       int64
	CompliantACLs   int64
	ViolationCount  int64
	Violations      []ComplianceViolation
	Recommendations []string
}

// ACLStatistics represents ACL usage statistics
type ACLStatistics struct {
	TotalACLs             int64
	ActiveACLs            int64
	InactiveACLs          int64
	ACLsByResourceType    map[entities.ResourceType]int64
	ACLsByPrincipalType   map[entities.PrincipalType]int64
	AverageEntriesPerACL  float64
	MostAccessedResources []ResourceAccessStat
	TopPrincipals         []PrincipalAccessStat
}

// ACLUsageStats represents usage statistics for a specific ACL
type ACLUsageStats struct {
	ACLID         entities.ACLID
	AccessCount   int64
	LastAccessed  time.Time
	MostUsedEntry string
	AccessByHour  map[int]int64
	AccessByDay   map[string]int64
	TopPrincipals []string
}

// PrincipalStats represents statistics for a principal
type PrincipalStats struct {
	Principal        entities.Principal
	TotalACLs        int64
	ActiveACLs       int64
	TotalPermissions int64
	LastAccess       time.Time
	AccessCount      int64
	TopResources     []string
}

// ResourceStats represents statistics for a resource
type ResourceStats struct {
	Resource        entities.Resource
	TotalACLs       int64
	ActiveACLs      int64
	TotalPrincipals int64
	LastAccess      time.Time
	AccessCount     int64
	TopPrincipals   []string
}

// ResourceAccessStat represents resource access statistics
type ResourceAccessStat struct {
	Resource    entities.Resource
	AccessCount int64
}

// PrincipalAccessStat represents principal access statistics
type PrincipalAccessStat struct {
	Principal   entities.Principal
	AccessCount int64
}

// ACLPerformanceMetrics represents performance metrics for ACLs
type ACLPerformanceMetrics struct {
	AverageEvaluationTime     time.Duration
	EvaluationsByACL          map[entities.ACLID]time.Duration
	SlowestACLs               []*entities.ACL
	OptimizationOpportunities []string
}

// OptimizationResult represents the result of ACL optimization
type OptimizationResult struct {
	OriginalComplexity  int
	OptimizedComplexity int
	PerformanceGain     float64
	ChangesApplied      []string
}

// ACLTemplate represents a template for creating ACLs
type ACLTemplate struct {
	ID          string
	Name        string
	Description string
	Category    string
	Template    *entities.ACL
	Parameters  map[string]TemplateParameter
	CreatedAt   time.Time
	CreatedBy   string
}

// PermissionUpdate represents a permission update operation
type PermissionUpdate struct {
	ACLID      entities.ACLID
	EntryID    string
	Operation  string // "add", "remove", "update"
	Permission entities.Permission
	Effect     entities.EffectType
}

// BulkUpdateResult represents the result of a bulk update operation
type BulkUpdateResult struct {
	TotalOperations      int
	SuccessfulOperations int
	FailedOperations     int
	Errors               []string
	ProcessingTime       time.Duration
}

// ACLExport represents exported ACLs
type ACLExport struct {
	Version      string
	ExportedAt   time.Time
	ExportedBy   string
	ACLs         []*entities.ACL
	Templates    []*ACLTemplate
	Dependencies map[entities.ACLID][]entities.ACLID
	Metadata     map[string]string
}

// ACLBackup represents an ACL backup
type ACLBackup struct {
	BackupID   string
	ACLID      entities.ACLID
	ACL        *entities.ACL
	BackupType string
	CreatedAt  time.Time
	CreatedBy  string
	Checksum   string
}

// LDAPExport represents an LDAP export
type LDAPExport struct {
	DN          string
	Attributes  map[string][]string
	ObjectClass []string
	GeneratedAt time.Time
}

// LDAPConfig represents LDAP configuration for import
type LDAPConfig struct {
	Server       string
	Port         int
	BaseDN       string
	BindDN       string
	BindPassword string
	Filter       string
	Attributes   []string
}
