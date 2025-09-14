package use_cases

import (
	"context"
	"sync"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
	"github.com/stretchr/testify/assert"
)

// ComprehensiveMockRoleRepository implements all RoleRepository interface methods
type ComprehensiveMockRoleRepository struct {
	mu               sync.RWMutex
	roles            map[entities.RoleID]*entities.Role
	getShouldFail    bool
	createShouldFail bool
	updateShouldFail bool
	listShouldFail   bool
	callCount        map[string]int
}

func NewComprehensiveMockRoleRepository() *ComprehensiveMockRoleRepository {
	return &ComprehensiveMockRoleRepository{
		roles:     make(map[entities.RoleID]*entities.Role),
		callCount: make(map[string]int),
	}
}

func (m *ComprehensiveMockRoleRepository) incrementCall(method string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.callCount == nil {
		m.callCount = make(map[string]int)
	}
	m.callCount[method]++
}

// Basic CRUD operations
func (m *ComprehensiveMockRoleRepository) Create(ctx context.Context, role *entities.Role) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return assert.AnError
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.roles == nil {
		m.roles = make(map[entities.RoleID]*entities.Role)
	}
	m.roles[role.ID] = role
	return nil
}

func (m *ComprehensiveMockRoleRepository) GetByID(ctx context.Context, id string) (*entities.Role, error) {
	m.incrementCall("GetByID")
	if m.getShouldFail {
		return nil, assert.AnError
	}
	role, exists := m.roles[entities.RoleID(id)]
	if !exists {
		return nil, assert.AnError
	}
	return role, nil
}

func (m *ComprehensiveMockRoleRepository) GetByName(ctx context.Context, name string) (*entities.Role, error) {
	m.incrementCall("GetByName")
	if m.getShouldFail {
		return nil, assert.AnError
	}
	for _, role := range m.roles {
		if role.Name == name {
			return role, nil
		}
	}
	return nil, assert.AnError
}

func (m *ComprehensiveMockRoleRepository) Update(ctx context.Context, role *entities.Role) error {
	m.incrementCall("Update")
	if m.updateShouldFail {
		return assert.AnError
	}
	m.roles[role.ID] = role
	return nil
}

func (m *ComprehensiveMockRoleRepository) Delete(ctx context.Context, id string) error {
	m.incrementCall("Delete")
	delete(m.roles, entities.RoleID(id))
	return nil
}

// Batch operations
func (m *ComprehensiveMockRoleRepository) CreateBatch(ctx context.Context, roles []*entities.Role) error {
	m.incrementCall("CreateBatch")
	if m.createShouldFail {
		return assert.AnError
	}
	for _, role := range roles {
		m.roles[role.ID] = role
	}
	return nil
}

func (m *ComprehensiveMockRoleRepository) GetByIDs(ctx context.Context, ids []string) ([]*entities.Role, error) {
	m.incrementCall("GetByIDs")
	if m.getShouldFail {
		return nil, assert.AnError
	}
	var roles []*entities.Role
	for _, id := range ids {
		if role, exists := m.roles[entities.RoleID(id)]; exists {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

func (m *ComprehensiveMockRoleRepository) UpdateBatch(ctx context.Context, roles []*entities.Role) error {
	m.incrementCall("UpdateBatch")
	if m.updateShouldFail {
		return assert.AnError
	}
	for _, role := range roles {
		m.roles[role.ID] = role
	}
	return nil
}

// Query operations
func (m *ComprehensiveMockRoleRepository) List(ctx context.Context, opts repositories.RoleListOptions) (*repositories.RoleListResult, error) {
	m.incrementCall("List")
	if m.listShouldFail {
		return nil, assert.AnError
	}
	var roles []*entities.Role
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return &repositories.RoleListResult{
		Roles:   roles,
		Total:   int64(len(roles)),
		Limit:   opts.Limit,
		Offset:  opts.Offset,
		HasMore: false,
	}, nil
}

func (m *ComprehensiveMockRoleRepository) Search(ctx context.Context, query string) ([]*entities.Role, error) {
	m.incrementCall("Search")
	if m.getShouldFail {
		return nil, assert.AnError
	}
	var roles []*entities.Role
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

func (m *ComprehensiveMockRoleRepository) Count(ctx context.Context, opts repositories.RoleCountOptions) (int64, error) {
	m.incrementCall("Count")
	if m.getShouldFail {
		return 0, assert.AnError
	}
	return int64(len(m.roles)), nil
}

// Hierarchy operations - stub implementations
func (m *ComprehensiveMockRoleRepository) GetParentRole(ctx context.Context, roleID string) (*entities.Role, error) {
	m.incrementCall("GetParentRole")
	return nil, nil
}

func (m *ComprehensiveMockRoleRepository) GetChildRoles(ctx context.Context, roleID string) ([]*entities.Role, error) {
	m.incrementCall("GetChildRoles")
	return []*entities.Role{}, nil
}

func (m *ComprehensiveMockRoleRepository) GetRoleHierarchy(ctx context.Context, roleID string) (*repositories.RoleHierarchy, error) {
	m.incrementCall("GetRoleHierarchy")
	return &repositories.RoleHierarchy{}, nil
}

func (m *ComprehensiveMockRoleRepository) UpdateParentRole(ctx context.Context, roleID, parentRoleID string) error {
	m.incrementCall("UpdateParentRole")
	return nil
}

func (m *ComprehensiveMockRoleRepository) RemoveParentRole(ctx context.Context, roleID string) error {
	m.incrementCall("RemoveParentRole")
	return nil
}

// Permission operations - stub implementations
func (m *ComprehensiveMockRoleRepository) AddPermissionToRole(ctx context.Context, roleID, permissionID string) error {
	m.incrementCall("AddPermissionToRole")
	return nil
}

func (m *ComprehensiveMockRoleRepository) RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error {
	m.incrementCall("RemovePermissionFromRole")
	return nil
}

func (m *ComprehensiveMockRoleRepository) GetRolePermissions(ctx context.Context, roleID string) ([]*entities.Permission, error) {
	m.incrementCall("GetRolePermissions")
	return []*entities.Permission{}, nil
}

func (m *ComprehensiveMockRoleRepository) GetAllRolePermissions(ctx context.Context, roleID string, includeInherited bool) ([]*entities.Permission, error) {
	m.incrementCall("GetAllRolePermissions")
	return []*entities.Permission{}, nil
}

func (m *ComprehensiveMockRoleRepository) UpdateRolePermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	m.incrementCall("UpdateRolePermissions")
	return nil
}

// System roles - stub implementations
func (m *ComprehensiveMockRoleRepository) GetSystemRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetSystemRoles")
	return []*entities.Role{}, nil
}

func (m *ComprehensiveMockRoleRepository) CreateSystemRoles(ctx context.Context) error {
	m.incrementCall("CreateSystemRoles")
	return nil
}

func (m *ComprehensiveMockRoleRepository) IsSystemRole(ctx context.Context, roleID string) (bool, error) {
	m.incrementCall("IsSystemRole")
	if role, exists := m.roles[entities.RoleID(roleID)]; exists {
		return role.IsSystem, nil
	}
	return false, nil
}

// Role assignment - stub implementations
func (m *ComprehensiveMockRoleRepository) GetRoleUsers(ctx context.Context, roleID string) ([]string, error) {
	m.incrementCall("GetRoleUsers")
	return []string{}, nil
}

func (m *ComprehensiveMockRoleRepository) GetUserRoles(ctx context.Context, userID string) ([]*entities.Role, error) {
	m.incrementCall("GetUserRoles")
	if m.getShouldFail {
		return nil, assert.AnError
	}
	return []*entities.Role{}, nil
}

func (m *ComprehensiveMockRoleRepository) AssignRoleToUser(ctx context.Context, roleID, userID string) error {
	m.incrementCall("AssignRoleToUser")
	return nil
}

func (m *ComprehensiveMockRoleRepository) RemoveRoleFromUser(ctx context.Context, roleID, userID string) error {
	m.incrementCall("RemoveRoleFromUser")
	return nil
}

func (m *ComprehensiveMockRoleRepository) GetUsersWithAnyRole(ctx context.Context, roleIDs []string) ([]string, error) {
	m.incrementCall("GetUsersWithAnyRole")
	return []string{}, nil
}

// Status operations
func (m *ComprehensiveMockRoleRepository) ActivateRole(ctx context.Context, roleID string) error {
	m.incrementCall("ActivateRole")
	if role, exists := m.roles[entities.RoleID(roleID)]; exists {
		role.IsDefault = true // Using IsDefault as active status for simplicity
	}
	return nil
}

func (m *ComprehensiveMockRoleRepository) DeactivateRole(ctx context.Context, roleID string) error {
	m.incrementCall("DeactivateRole")
	if role, exists := m.roles[entities.RoleID(roleID)]; exists {
		role.IsDefault = false
	}
	return nil
}

func (m *ComprehensiveMockRoleRepository) GetActiveRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetActiveRoles")
	var activeRoles []*entities.Role
	for _, role := range m.roles {
		if role.IsDefault { // Using IsDefault as active status
			activeRoles = append(activeRoles, role)
		}
	}
	return activeRoles, nil
}

func (m *ComprehensiveMockRoleRepository) GetInactiveRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetInactiveRoles")
	var inactiveRoles []*entities.Role
	for _, role := range m.roles {
		if !role.IsDefault { // Using IsDefault as active status
			inactiveRoles = append(inactiveRoles, role)
		}
	}
	return inactiveRoles, nil
}

// Analytics and reporting - stub implementations
func (m *ComprehensiveMockRoleRepository) GetRoleStats(ctx context.Context) (*repositories.RoleStats, error) {
	m.incrementCall("GetRoleStats")
	return &repositories.RoleStats{
		TotalRoles:      int64(len(m.roles)),
		ActiveRoles:     int64(len(m.roles)),
		SystemRoles:     0,
		CustomRoles:     int64(len(m.roles)),
		RolesByPriority: make(map[string]int64),
	}, nil
}

func (m *ComprehensiveMockRoleRepository) GetRoleUsageStats(ctx context.Context, roleID string) (*repositories.RoleUsageStats, error) {
	m.incrementCall("GetRoleUsageStats")
	return &repositories.RoleUsageStats{
		RoleID:    roleID,
		UserCount: 0,
	}, nil
}

func (m *ComprehensiveMockRoleRepository) GetPermissionUsageStats(ctx context.Context) (*repositories.PermissionUsageStats, error) {
	m.incrementCall("GetPermissionUsageStats")
	return &repositories.PermissionUsageStats{
		PermissionsByResource: make(map[string]int64),
		PermissionsByAction:   make(map[string]int64),
		PermissionTrends:      make(map[string]float64),
	}, nil
}

// Validation and security - stub implementations
func (m *ComprehensiveMockRoleRepository) ValidateRoleHierarchy(ctx context.Context) error {
	m.incrementCall("ValidateRoleHierarchy")
	return nil
}

func (m *ComprehensiveMockRoleRepository) DetectCircularReferences(ctx context.Context) ([]string, error) {
	m.incrementCall("DetectCircularReferences")
	return []string{}, nil
}

func (m *ComprehensiveMockRoleRepository) CheckRoleConflicts(ctx context.Context, userID string, roleIDs []string) (*repositories.RoleConflictResult, error) {
	m.incrementCall("CheckRoleConflicts")
	return &repositories.RoleConflictResult{
		HasConflicts: false,
		Conflicts:    []repositories.RoleConflict{},
		Warnings:     []string{},
		Suggestions:  []string{},
	}, nil
}
