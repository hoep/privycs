package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// RoleRepository defines the contract for role data persistence
// ULTRATHINK: Enterprise RBAC repository with hierarchical role management
type RoleRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, role *entities.Role) error
	GetByID(ctx context.Context, id string) (*entities.Role, error)
	GetByName(ctx context.Context, name string) (*entities.Role, error)
	Update(ctx context.Context, role *entities.Role) error
	Delete(ctx context.Context, id string) error

	// Batch operations
	CreateBatch(ctx context.Context, roles []*entities.Role) error
	GetByIDs(ctx context.Context, ids []string) ([]*entities.Role, error)
	UpdateBatch(ctx context.Context, roles []*entities.Role) error

	// Query operations
	List(ctx context.Context, opts RoleListOptions) (*RoleListResult, error)
	Search(ctx context.Context, query string) ([]*entities.Role, error)
	Count(ctx context.Context, opts RoleCountOptions) (int64, error)

	// Hierarchy operations
	GetParentRole(ctx context.Context, roleID string) (*entities.Role, error)
	GetChildRoles(ctx context.Context, roleID string) ([]*entities.Role, error)
	GetRoleHierarchy(ctx context.Context, roleID string) (*RoleHierarchy, error)
	UpdateParentRole(ctx context.Context, roleID, parentRoleID string) error
	RemoveParentRole(ctx context.Context, roleID string) error

	// Permission operations
	AddPermissionToRole(ctx context.Context, roleID, permissionID string) error
	RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error
	GetRolePermissions(ctx context.Context, roleID string) ([]*entities.Permission, error)
	GetAllRolePermissions(ctx context.Context, roleID string, includeInherited bool) ([]*entities.Permission, error)
	UpdateRolePermissions(ctx context.Context, roleID string, permissionIDs []string) error

	// System roles
	GetSystemRoles(ctx context.Context) ([]*entities.Role, error)
	CreateSystemRoles(ctx context.Context) error
	IsSystemRole(ctx context.Context, roleID string) (bool, error)

	// Role assignment
	GetRoleUsers(ctx context.Context, roleID string) ([]string, error)
	GetUserRoles(ctx context.Context, userID string) ([]*entities.Role, error)
	AssignRoleToUser(ctx context.Context, roleID, userID string) error
	RemoveRoleFromUser(ctx context.Context, roleID, userID string) error
	GetUsersWithAnyRole(ctx context.Context, roleIDs []string) ([]string, error)

	// Status operations
	ActivateRole(ctx context.Context, roleID string) error
	DeactivateRole(ctx context.Context, roleID string) error
	GetActiveRoles(ctx context.Context) ([]*entities.Role, error)
	GetInactiveRoles(ctx context.Context) ([]*entities.Role, error)

	// Analytics and reporting
	GetRoleStats(ctx context.Context) (*RoleStats, error)
	GetRoleUsageStats(ctx context.Context, roleID string) (*RoleUsageStats, error)
	GetPermissionUsageStats(ctx context.Context) (*PermissionUsageStats, error)

	// Validation and security
	ValidateRoleHierarchy(ctx context.Context) error
	DetectCircularReferences(ctx context.Context) ([]string, error)
	CheckRoleConflicts(ctx context.Context, userID string, roleIDs []string) (*RoleConflictResult, error)
}

// PermissionRepository defines the contract for permission data persistence
type PermissionRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, permission *entities.Permission) error
	GetByID(ctx context.Context, id string) (*entities.Permission, error)
	GetByName(ctx context.Context, name string) (*entities.Permission, error)
	Update(ctx context.Context, permission *entities.Permission) error
	Delete(ctx context.Context, id string) error

	// Batch operations
	CreateBatch(ctx context.Context, permissions []*entities.Permission) error
	GetByIDs(ctx context.Context, ids []string) ([]*entities.Permission, error)

	// Query operations
	List(ctx context.Context, opts PermissionListOptions) (*PermissionListResult, error)
	Search(ctx context.Context, query string) ([]*entities.Permission, error)
	Count(ctx context.Context, opts PermissionCountOptions) (int64, error)

	// Resource and action queries
	GetByResource(ctx context.Context, resource string) ([]*entities.Permission, error)
	GetByAction(ctx context.Context, action string) ([]*entities.Permission, error)
	GetByResourceAndAction(ctx context.Context, resource, action string) (*entities.Permission, error)
	GetByCategory(ctx context.Context, category string) ([]*entities.Permission, error)

	// System permissions
	GetSystemPermissions(ctx context.Context) ([]*entities.Permission, error)
	CreateSystemPermissions(ctx context.Context) error
	IsSystemPermission(ctx context.Context, permissionID string) (bool, error)

	// Permission validation
	ValidatePermission(ctx context.Context, resource, action, scope string) error
	CheckPermissionExists(ctx context.Context, name string) (bool, error)

	// Analytics
	GetPermissionStats(ctx context.Context) (*PermissionStats, error)
	GetUnusedPermissions(ctx context.Context) ([]*entities.Permission, error)
	GetMostUsedPermissions(ctx context.Context, limit int) ([]*entities.Permission, error)
}

// Role list and query options

type RoleListOptions struct {
	Limit        int        `json:"limit"`
	Offset       int        `json:"offset"`
	SortBy       string     `json:"sort_by"`
	SortOrder    string     `json:"sort_order"`
	IsActive     *bool      `json:"is_active,omitempty"`
	IsSystem     *bool      `json:"is_system,omitempty"`
	Priority     *int       `json:"priority,omitempty"`
	ParentRoleID *string    `json:"parent_role_id,omitempty"`
	HasParent    *bool      `json:"has_parent,omitempty"`
	CreatedFrom  *time.Time `json:"created_from,omitempty"`
	CreatedTo    *time.Time `json:"created_to,omitempty"`
}

type RoleListResult struct {
	Roles      []*entities.Role `json:"roles"`
	Total      int64            `json:"total"`
	Limit      int              `json:"limit"`
	Offset     int              `json:"offset"`
	HasMore    bool             `json:"has_more"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

type RoleCountOptions struct {
	IsActive     *bool   `json:"is_active,omitempty"`
	IsSystem     *bool   `json:"is_system,omitempty"`
	Priority     *int    `json:"priority,omitempty"`
	ParentRoleID *string `json:"parent_role_id,omitempty"`
}

// Permission list and query options

type PermissionListOptions struct {
	Limit       int        `json:"limit"`
	Offset      int        `json:"offset"`
	SortBy      string     `json:"sort_by"`
	SortOrder   string     `json:"sort_order"`
	Resource    string     `json:"resource,omitempty"`
	Action      string     `json:"action,omitempty"`
	Category    string     `json:"category,omitempty"`
	IsActive    *bool      `json:"is_active,omitempty"`
	IsSystem    *bool      `json:"is_system,omitempty"`
	CreatedFrom *time.Time `json:"created_from,omitempty"`
	CreatedTo   *time.Time `json:"created_to,omitempty"`
}

type PermissionListResult struct {
	Permissions []*entities.Permission `json:"permissions"`
	Total       int64                  `json:"total"`
	Limit       int                    `json:"limit"`
	Offset      int                    `json:"offset"`
	HasMore     bool                   `json:"has_more"`
	NextCursor  string                 `json:"next_cursor,omitempty"`
}

type PermissionCountOptions struct {
	Resource string `json:"resource,omitempty"`
	Action   string `json:"action,omitempty"`
	Category string `json:"category,omitempty"`
	IsActive *bool  `json:"is_active,omitempty"`
	IsSystem *bool  `json:"is_system,omitempty"`
}

// Analytics and reporting structures

type RoleStats struct {
	TotalRoles        int64            `json:"total_roles"`
	ActiveRoles       int64            `json:"active_roles"`
	SystemRoles       int64            `json:"system_roles"`
	CustomRoles       int64            `json:"custom_roles"`
	RolesWithUsers    int64            `json:"roles_with_users"`
	UnusedRoles       int64            `json:"unused_roles"`
	RolesByPriority   map[string]int64 `json:"roles_by_priority"`
	HierarchicalRoles int64            `json:"hierarchical_roles"`
	OrphanRoles       int64            `json:"orphan_roles"`
}

type RoleUsageStats struct {
	RoleID          string     `json:"role_id"`
	RoleName        string     `json:"role_name"`
	UserCount       int64      `json:"user_count"`
	PermissionCount int64      `json:"permission_count"`
	LastAssigned    *time.Time `json:"last_assigned,omitempty"`
	UsageFrequency  float64    `json:"usage_frequency"`
	IsActive        bool       `json:"is_active"`
	TrendDirection  string     `json:"trend_direction"` // "increasing", "decreasing", "stable"
}

type PermissionStats struct {
	TotalPermissions      int64             `json:"total_permissions"`
	ActivePermissions     int64             `json:"active_permissions"`
	SystemPermissions     int64             `json:"system_permissions"`
	CustomPermissions     int64             `json:"custom_permissions"`
	UnusedPermissions     int64             `json:"unused_permissions"`
	PermissionsByCategory map[string]int64  `json:"permissions_by_category"`
	PermissionsByResource map[string]int64  `json:"permissions_by_resource"`
	MostUsedPermissions   []PermissionUsage `json:"most_used_permissions"`
	LeastUsedPermissions  []PermissionUsage `json:"least_used_permissions"`
}

type PermissionUsage struct {
	PermissionID   string  `json:"permission_id"`
	PermissionName string  `json:"permission_name"`
	RoleCount      int64   `json:"role_count"`
	UserCount      int64   `json:"user_count"`
	UsageScore     float64 `json:"usage_score"`
}

type PermissionUsageStats struct {
	PermissionsByResource    map[string]int64   `json:"permissions_by_resource"`
	PermissionsByAction      map[string]int64   `json:"permissions_by_action"`
	MostRequestedPermissions []string           `json:"most_requested_permissions"`
	LeastUsedPermissions     []string           `json:"least_used_permissions"`
	PermissionTrends         map[string]float64 `json:"permission_trends"`
}

// Role hierarchy and conflict detection

type RoleHierarchy struct {
	Role        *entities.Role   `json:"role"`
	Parent      *RoleHierarchy   `json:"parent,omitempty"`
	Children    []*RoleHierarchy `json:"children,omitempty"`
	Depth       int              `json:"depth"`
	Path        []string         `json:"path"`
	Permissions []string         `json:"permissions"`
}

type RoleConflictResult struct {
	HasConflicts bool           `json:"has_conflicts"`
	Conflicts    []RoleConflict `json:"conflicts"`
	Warnings     []string       `json:"warnings"`
	Suggestions  []string       `json:"suggestions"`
}

type RoleConflict struct {
	Type        string   `json:"type"` // "permission_overlap", "hierarchy_violation", "priority_conflict"
	Description string   `json:"description"`
	RoleIDs     []string `json:"role_ids"`
	Severity    string   `json:"severity"` // "high", "medium", "low"
	Resolution  string   `json:"resolution"`
}
