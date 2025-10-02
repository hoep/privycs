package repositories

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// MockRoleRepository is a thread-safe in-memory implementation of RoleRepository for testing
type MockRoleRepository struct {
	mu               sync.RWMutex
	roles            map[string]*entities.Role
	rolesByName      map[string]*entities.Role
	rolePermissions  map[string][]string
	roleUsers        map[string][]string
	userRoles        map[string][]string
	roleHierarchy    map[string]string // childID -> parentID
	roleActiveStatus map[string]bool   // roleID -> active status
	createShouldFail bool
	customError      error
	hierarchyError   bool
	queryError       bool
	analyticsError   bool
	callCounts       map[string]int
}

// NewMockRoleRepository creates a new mock role repository
func NewMockRoleRepository() *MockRoleRepository {
	return &MockRoleRepository{
		roles:            make(map[string]*entities.Role),
		rolesByName:      make(map[string]*entities.Role),
		rolePermissions:  make(map[string][]string),
		roleUsers:        make(map[string][]string),
		userRoles:        make(map[string][]string),
		roleHierarchy:    make(map[string]string),
		roleActiveStatus: make(map[string]bool),
		callCounts:       make(map[string]int),
	}
}

// Helper methods for error injection
func (m *MockRoleRepository) SetCreateShouldFail(shouldFail bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createShouldFail = shouldFail
}

func (m *MockRoleRepository) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.customError = err
}

func (m *MockRoleRepository) SetHierarchyError(hasError bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hierarchyError = hasError
}

func (m *MockRoleRepository) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.callCounts[method]
}

func (m *MockRoleRepository) incrementCallCount(method string) {
	m.callCounts[method]++
}

// Basic CRUD operations
func (m *MockRoleRepository) Create(ctx context.Context, role *entities.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("Create")

	if m.createShouldFail {
		return errors.New("mock: create failed")
	}
	if m.customError != nil {
		return m.customError
	}

	if _, exists := m.roles[string(role.ID)]; exists {
		return errors.New("role already exists")
	}
	if _, exists := m.rolesByName[role.Name]; exists {
		return errors.New("role name already exists")
	}

	m.roles[string(role.ID)] = role
	m.rolesByName[role.Name] = role
	return nil
}

func (m *MockRoleRepository) GetByID(ctx context.Context, id string) (*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetByID")

	role, exists := m.roles[id]
	if !exists {
		return nil, errors.New("role not found")
	}
	return role, nil
}

func (m *MockRoleRepository) GetByName(ctx context.Context, name string) (*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetByName")

	role, exists := m.rolesByName[name]
	if !exists {
		return nil, errors.New("role not found")
	}
	return role, nil
}

func (m *MockRoleRepository) Update(ctx context.Context, role *entities.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("Update")

	if _, exists := m.roles[string(role.ID)]; !exists {
		return errors.New("role not found")
	}

	oldRole := m.roles[string(role.ID)]
	if oldRole.Name != role.Name {
		delete(m.rolesByName, oldRole.Name)
		m.rolesByName[role.Name] = role
	}

	m.roles[string(role.ID)] = role
	return nil
}

func (m *MockRoleRepository) Delete(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("Delete")

	role, exists := m.roles[id]
	if !exists {
		return errors.New("role not found")
	}

	// Remove from maps
	delete(m.roles, id)
	delete(m.rolesByName, role.Name)
	delete(m.rolePermissions, id)
	delete(m.roleUsers, id)

	// Remove from hierarchy
	delete(m.roleHierarchy, id)
	for childID, parentID := range m.roleHierarchy {
		if parentID == id {
			delete(m.roleHierarchy, childID)
		}
	}

	// Remove from user roles
	for userID, roleIDs := range m.userRoles {
		filtered := []string{}
		for _, roleID := range roleIDs {
			if roleID != id {
				filtered = append(filtered, roleID)
			}
		}
		m.userRoles[userID] = filtered
	}

	return nil
}

// Batch operations
func (m *MockRoleRepository) CreateBatch(ctx context.Context, roles []*entities.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("CreateBatch")

	// Check for duplicates
	names := make(map[string]bool)
	for _, role := range roles {
		if names[role.Name] {
			return errors.New("duplicate role names in batch")
		}
		names[role.Name] = true
	}

	// Create all roles
	for _, role := range roles {
		if _, exists := m.roles[string(role.ID)]; exists {
			return errors.New("role already exists")
		}
		m.roles[string(role.ID)] = role
		m.rolesByName[role.Name] = role
	}
	return nil
}

func (m *MockRoleRepository) GetByIDs(ctx context.Context, ids []string) ([]*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetByIDs")

	result := make([]*entities.Role, 0, len(ids))
	for _, id := range ids {
		if role, exists := m.roles[id]; exists {
			result = append(result, role)
		}
	}
	return result, nil
}

func (m *MockRoleRepository) UpdateBatch(ctx context.Context, roles []*entities.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("UpdateBatch")

	for _, role := range roles {
		if _, exists := m.roles[string(role.ID)]; !exists {
			return errors.New("role not found")
		}
	}

	for _, role := range roles {
		m.roles[string(role.ID)] = role
		m.rolesByName[role.Name] = role
	}
	return nil
}

func (m *MockRoleRepository) DeleteBatch(ctx context.Context, ids []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("DeleteBatch")

	for _, id := range ids {
		if err := m.Delete(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// Query operations
func (m *MockRoleRepository) List(ctx context.Context, opts RoleListOptions) (*RoleListResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("List")

	if m.queryError {
		return nil, errors.New("query error")
	}

	result := &RoleListResult{
		Roles: make([]*entities.Role, 0),
	}

	for _, role := range m.roles {
		if opts.IsSystem != nil && role.IsSystem != *opts.IsSystem {
			continue
		}
		result.Roles = append(result.Roles, role)
	}

	result.Total = int64(len(result.Roles))
	return result, nil
}

func (m *MockRoleRepository) Count(ctx context.Context, opts RoleCountOptions) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("Count")

	return int64(len(m.roles)), nil
}

func (m *MockRoleRepository) Search(ctx context.Context, query string) ([]*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("Search")

	result := make([]*entities.Role, 0)
	for _, role := range m.roles {
		result = append(result, role)
	}
	return result, nil
}

// Permission operations
func (m *MockRoleRepository) AddPermissionToRole(ctx context.Context, roleID, permissionName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("AddPermissionToRole")

	if _, exists := m.roles[roleID]; !exists {
		return errors.New("role not found")
	}

	perms := m.rolePermissions[roleID]
	perms = append(perms, permissionName)
	m.rolePermissions[roleID] = perms
	return nil
}

func (m *MockRoleRepository) RemovePermissionFromRole(ctx context.Context, roleID, permissionName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("RemovePermissionFromRole")

	perms := m.rolePermissions[roleID]
	filtered := []string{}
	for _, p := range perms {
		if p != permissionName {
			filtered = append(filtered, p)
		}
	}
	m.rolePermissions[roleID] = filtered
	return nil
}

func (m *MockRoleRepository) GetRolePermissions(ctx context.Context, roleID string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetRolePermissions")

	perms := m.rolePermissions[roleID]
	result := make([]string, len(perms))
	copy(result, perms)
	return result, nil
}

func (m *MockRoleRepository) UpdateRolePermissions(ctx context.Context, roleID string, permissions []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("UpdateRolePermissions")

	if _, exists := m.roles[roleID]; !exists {
		return errors.New("role not found")
	}

	m.rolePermissions[roleID] = make([]string, len(permissions))
	copy(m.rolePermissions[roleID], permissions)
	return nil
}

func (m *MockRoleRepository) GetAllRolePermissions(ctx context.Context, roleID string, includeInherited bool) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetAllRolePermissions")

	perms := make([]string, 0)
	perms = append(perms, m.rolePermissions[roleID]...)

	if includeInherited {
		parentID, hasParent := m.roleHierarchy[roleID]
		if hasParent {
			parentPerms, _ := m.GetAllRolePermissions(ctx, parentID, true)
			perms = append(perms, parentPerms...)
		}
	}

	return perms, nil
}

// Role hierarchy operations
func (m *MockRoleRepository) UpdateParentRole(ctx context.Context, roleID, parentRoleID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("UpdateParentRole")

	if _, exists := m.roles[roleID]; !exists {
		return errors.New("role not found")
	}
	if _, exists := m.roles[parentRoleID]; !exists {
		return errors.New("parent role not found")
	}

	if m.wouldCreateCircularReference(roleID, parentRoleID) {
		return errors.New("circular reference detected")
	}

	m.roleHierarchy[roleID] = parentRoleID
	return nil
}

func (m *MockRoleRepository) GetParentRole(ctx context.Context, roleID string) (*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetParentRole")

	parentID, hasParent := m.roleHierarchy[roleID]
	if !hasParent {
		return nil, errors.New("no parent role")
	}

	return m.roles[parentID], nil
}

func (m *MockRoleRepository) GetChildRoles(ctx context.Context, roleID string) ([]*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetChildRoles")

	children := make([]*entities.Role, 0)
	for childID, parentID := range m.roleHierarchy {
		if parentID == roleID {
			if role, exists := m.roles[childID]; exists {
				children = append(children, role)
			}
		}
	}
	return children, nil
}

func (m *MockRoleRepository) RemoveParentRole(ctx context.Context, roleID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("RemoveParentRole")

	delete(m.roleHierarchy, roleID)
	return nil
}

func (m *MockRoleRepository) GetRoleHierarchy(ctx context.Context, roleID string) (*RoleHierarchy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetRoleHierarchy")

	role, exists := m.roles[roleID]
	if !exists {
		return nil, errors.New("role not found")
	}

	hierarchy := &RoleHierarchy{
		Role:     role,
		Children: make([]*RoleHierarchy, 0),
	}

	// Get children recursively
	for childID, parentID := range m.roleHierarchy {
		if parentID == roleID {
			childHierarchy, _ := m.GetRoleHierarchy(ctx, childID)
			if childHierarchy != nil {
				hierarchy.Children = append(hierarchy.Children, childHierarchy)
			}
		}
	}

	return hierarchy, nil
}

func (m *MockRoleRepository) ValidateRoleHierarchy(ctx context.Context) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("ValidateRoleHierarchy")

	if m.hierarchyError {
		return errors.New("hierarchy validation error")
	}

	for roleID := range m.roles {
		visited := make(map[string]bool)
		if m.hasCircularReference(roleID, visited) {
			return fmt.Errorf("circular reference detected for role %s", roleID)
		}
	}
	return nil
}

func (m *MockRoleRepository) DetectCircularReferences(ctx context.Context) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("DetectCircularReferences")

	circular := make([]string, 0)
	for roleID := range m.roles {
		visited := make(map[string]bool)
		if m.hasCircularReference(roleID, visited) {
			circular = append(circular, roleID)
		}
	}
	return circular, nil
}

// User assignment operations
func (m *MockRoleRepository) AssignRoleToUser(ctx context.Context, roleID, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("AssignRoleToUser")

	if _, exists := m.roles[roleID]; !exists {
		return errors.New("role not found")
	}

	users := m.roleUsers[roleID]
	users = append(users, userID)
	m.roleUsers[roleID] = users

	roles := m.userRoles[userID]
	roles = append(roles, roleID)
	m.userRoles[userID] = roles

	return nil
}

func (m *MockRoleRepository) RemoveRoleFromUser(ctx context.Context, roleID, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("RemoveRoleFromUser")

	users := m.roleUsers[roleID]
	filtered := []string{}
	for _, u := range users {
		if u != userID {
			filtered = append(filtered, u)
		}
	}
	m.roleUsers[roleID] = filtered

	roles := m.userRoles[userID]
	filteredRoles := []string{}
	for _, r := range roles {
		if r != roleID {
			filteredRoles = append(filteredRoles, r)
		}
	}
	m.userRoles[userID] = filteredRoles

	return nil
}

func (m *MockRoleRepository) GetUserRoles(ctx context.Context, userID string) ([]*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetUserRoles")

	roleIDs := m.userRoles[userID]
	result := make([]*entities.Role, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		if role, exists := m.roles[roleID]; exists {
			result = append(result, role)
		}
	}
	return result, nil
}

func (m *MockRoleRepository) GetRoleUsers(ctx context.Context, roleID string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetRoleUsers")

	users := m.roleUsers[roleID]
	result := make([]string, len(users))
	copy(result, users)
	return result, nil
}

func (m *MockRoleRepository) GetUsersWithAnyRole(ctx context.Context, roleIDs []string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetUsersWithAnyRole")

	userMap := make(map[string]bool)
	for _, roleID := range roleIDs {
		users := m.roleUsers[roleID]
		for _, userID := range users {
			userMap[userID] = true
		}
	}

	result := make([]string, 0, len(userMap))
	for userID := range userMap {
		result = append(result, userID)
	}
	return result, nil
}

// Status operations
func (m *MockRoleRepository) ActivateRole(ctx context.Context, roleID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("ActivateRole")

	_, exists := m.roles[roleID]
	if !exists {
		return errors.New("role not found")
	}
	m.roleActiveStatus[roleID] = true
	return nil
}

func (m *MockRoleRepository) DeactivateRole(ctx context.Context, roleID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incrementCallCount("DeactivateRole")

	_, exists := m.roles[roleID]
	if !exists {
		return errors.New("role not found")
	}
	m.roleActiveStatus[roleID] = false
	return nil
}

func (m *MockRoleRepository) GetActiveRoles(ctx context.Context) ([]*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetActiveRoles")

	result := make([]*entities.Role, 0)
	for roleID, role := range m.roles {
		if m.roleActiveStatus[roleID] {
			result = append(result, role)
		}
	}
	return result, nil
}

func (m *MockRoleRepository) GetInactiveRoles(ctx context.Context) ([]*entities.Role, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetInactiveRoles")

	result := make([]*entities.Role, 0)
	for roleID, role := range m.roles {
		if !m.roleActiveStatus[roleID] {
			result = append(result, role)
		}
	}
	return result, nil
}

// Analytics operations
func (m *MockRoleRepository) GetRoleStats(ctx context.Context) (*RoleStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetRoleStats")

	if m.analyticsError {
		return nil, errors.New("analytics error")
	}

	return &RoleStats{
		TotalRoles: int64(len(m.roles)),
	}, nil
}

func (m *MockRoleRepository) GetRoleUsageStats(ctx context.Context, roleID string) (*RoleUsageStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetRoleUsageStats")

	users := m.roleUsers[roleID]
	return &RoleUsageStats{
		RoleID:    roleID,
		UserCount: int64(len(users)),
	}, nil
}

func (m *MockRoleRepository) GetPermissionUsageStats(ctx context.Context) ([]*PermissionUsageStats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("GetPermissionUsageStats")

	return []*PermissionUsageStats{}, nil
}

// Conflict detection
func (m *MockRoleRepository) CheckRoleConflicts(ctx context.Context, userID string, roleIDs []string) (*RoleConflictResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.incrementCallCount("CheckRoleConflicts")

	if m.hierarchyError {
		return nil, errors.New("conflict check error")
	}

	return &RoleConflictResult{
		HasConflicts: false,
		Conflicts:    make([]RoleConflict, 0),
	}, nil
}

// Helper methods for circular reference detection (used by hierarchy operations)

// wouldCreateCircularReference checks if adding a parent would create a circular reference
func (m *MockRoleRepository) wouldCreateCircularReference(roleID, parentRoleID string) bool {
	visited := make(map[string]bool)
	return m.hasCircularReferenceWithParent(parentRoleID, roleID, visited)
}

// hasCircularReference detects circular references in the role hierarchy
func (m *MockRoleRepository) hasCircularReference(roleID string, visited map[string]bool) bool {
	if visited[roleID] {
		return true
	}

	visited[roleID] = true
	parentID, hasParent := m.roleHierarchy[roleID]
	if hasParent {
		return m.hasCircularReference(parentID, visited)
	}

	delete(visited, roleID)
	return false
}

// hasCircularReferenceWithParent checks if a specific parent-child relationship would create a cycle
func (m *MockRoleRepository) hasCircularReferenceWithParent(currentID, targetID string, visited map[string]bool) bool {
	if currentID == targetID {
		return true
	}
	if visited[currentID] {
		return false
	}

	visited[currentID] = true
	parentID, hasParent := m.roleHierarchy[currentID]
	if hasParent {
		return m.hasCircularReferenceWithParent(parentID, targetID, visited)
	}

	return false
}

// Note: Supporting types (RoleListOptions, RoleListResult, RoleCountOptions, etc.)
// are defined in role_repository.go and shared across test files
