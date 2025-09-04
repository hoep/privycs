package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// MockRoleRepository implements RoleRepository interface for testing
type MockRoleRepository struct {
	roles            map[string]*entities.Role
	rolesByName      map[string]*entities.Role
	roleHierarchy    map[string]string // child -> parent
	roleUsers        map[string][]string
	userRoles        map[string][]string
	permissions      map[string][]*entities.Permission
	lastError        error
	createShouldFail bool
	updateShouldFail bool
	deleteShouldFail bool
	getShouldFail    bool
	queryError       bool
	hierarchyError   bool
	permissionError  bool
	analyticsError   bool
	callCount        map[string]int
}

// NewMockRoleRepository creates a new mock role repository
func NewMockRoleRepository() *MockRoleRepository {
	return &MockRoleRepository{
		roles:         make(map[string]*entities.Role),
		rolesByName:   make(map[string]*entities.Role),
		roleHierarchy: make(map[string]string),
		roleUsers:     make(map[string][]string),
		userRoles:     make(map[string][]string),
		permissions:   make(map[string][]*entities.Permission),
		callCount:     make(map[string]int),
	}
}

// Helper methods for testing
func (m *MockRoleRepository) SetError(err error) {
	m.lastError = err
}

func (m *MockRoleRepository) SetCreateShouldFail(fail bool) {
	m.createShouldFail = fail
}

func (m *MockRoleRepository) SetQueryError(fail bool) {
	m.queryError = fail
}

func (m *MockRoleRepository) SetHierarchyError(fail bool) {
	m.hierarchyError = fail
}

func (m *MockRoleRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func (m *MockRoleRepository) incrementCall(method string) {
	m.callCount[method]++
}

// Basic CRUD operations
func (m *MockRoleRepository) Create(ctx context.Context, role *entities.Role) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return errors.New("create failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	// Check for duplicate name
	if _, exists := m.rolesByName[role.Name]; exists {
		return errors.New("role with name already exists")
	}

	roleID := string(role.ID)
	m.roles[roleID] = role
	m.rolesByName[role.Name] = role
	return nil
}

func (m *MockRoleRepository) GetByID(ctx context.Context, id string) (*entities.Role, error) {
	m.incrementCall("GetByID")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	if m.lastError != nil {
		return nil, m.lastError
	}

	role, exists := m.roles[id]
	if !exists {
		return nil, errors.New("role not found")
	}
	return role, nil
}

func (m *MockRoleRepository) GetByName(ctx context.Context, name string) (*entities.Role, error) {
	m.incrementCall("GetByName")
	if m.getShouldFail {
		return nil, errors.New("get failed")
	}
	if m.lastError != nil {
		return nil, m.lastError
	}

	role, exists := m.rolesByName[name]
	if !exists {
		return nil, errors.New("role not found")
	}
	return role, nil
}

func (m *MockRoleRepository) Update(ctx context.Context, role *entities.Role) error {
	m.incrementCall("Update")
	if m.updateShouldFail {
		return errors.New("update failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	roleID := string(role.ID)
	if _, exists := m.roles[roleID]; !exists {
		return errors.New("role not found")
	}

	m.roles[roleID] = role
	m.rolesByName[role.Name] = role
	return nil
}

func (m *MockRoleRepository) Delete(ctx context.Context, id string) error {
	m.incrementCall("Delete")
	if m.deleteShouldFail {
		return errors.New("delete failed")
	}
	if m.lastError != nil {
		return m.lastError
	}

	role, exists := m.roles[id]
	if !exists {
		return errors.New("role not found")
	}

	delete(m.roles, id)
	delete(m.rolesByName, role.Name)
	delete(m.roleHierarchy, id)
	delete(m.roleUsers, id)
	delete(m.permissions, id)

	// Remove from hierarchy
	for childID, parentID := range m.roleHierarchy {
		if parentID == id {
			delete(m.roleHierarchy, childID)
		}
	}

	return nil
}

// Batch operations
func (m *MockRoleRepository) CreateBatch(ctx context.Context, roles []*entities.Role) error {
	m.incrementCall("CreateBatch")
	if m.createShouldFail {
		return errors.New("batch create failed")
	}

	for _, role := range roles {
		if err := m.Create(ctx, role); err != nil {
			return err
		}
	}
	return nil
}

func (m *MockRoleRepository) GetByIDs(ctx context.Context, ids []string) ([]*entities.Role, error) {
	m.incrementCall("GetByIDs")
	if m.getShouldFail {
		return nil, errors.New("batch get failed")
	}

	var roles []*entities.Role
	for _, id := range ids {
		if role, exists := m.roles[id]; exists {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

func (m *MockRoleRepository) UpdateBatch(ctx context.Context, roles []*entities.Role) error {
	m.incrementCall("UpdateBatch")
	if m.updateShouldFail {
		return errors.New("batch update failed")
	}

	for _, role := range roles {
		if err := m.Update(ctx, role); err != nil {
			return err
		}
	}
	return nil
}

// Query operations
func (m *MockRoleRepository) List(ctx context.Context, opts RoleListOptions) (*RoleListResult, error) {
	m.incrementCall("List")
	if m.queryError {
		return nil, errors.New("list failed")
	}

	var roles []*entities.Role
	for _, role := range m.roles {
		// Apply basic filtering
		if opts.IsSystem != nil && role.IsSystem != *opts.IsSystem {
			continue
		}
		roles = append(roles, role)
	}

	return &RoleListResult{
		Roles:  roles,
		Total:  int64(len(roles)),
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}, nil
}

func (m *MockRoleRepository) Search(ctx context.Context, query string) ([]*entities.Role, error) {
	m.incrementCall("Search")
	if m.queryError {
		return nil, errors.New("search failed")
	}
	return nil, nil
}

func (m *MockRoleRepository) Count(ctx context.Context, opts RoleCountOptions) (int64, error) {
	m.incrementCall("Count")
	if m.queryError {
		return 0, errors.New("count failed")
	}
	return int64(len(m.roles)), nil
}

// Hierarchy operations
func (m *MockRoleRepository) GetParentRole(ctx context.Context, roleID string) (*entities.Role, error) {
	m.incrementCall("GetParentRole")
	if m.hierarchyError {
		return nil, errors.New("hierarchy error")
	}

	parentID, exists := m.roleHierarchy[roleID]
	if !exists {
		return nil, errors.New("no parent role")
	}

	return m.GetByID(ctx, parentID)
}

func (m *MockRoleRepository) GetChildRoles(ctx context.Context, roleID string) ([]*entities.Role, error) {
	m.incrementCall("GetChildRoles")
	if m.hierarchyError {
		return nil, errors.New("hierarchy error")
	}

	var children []*entities.Role
	for childID, parentID := range m.roleHierarchy {
		if parentID == roleID {
			if role, exists := m.roles[childID]; exists {
				children = append(children, role)
			}
		}
	}
	return children, nil
}

func (m *MockRoleRepository) GetRoleHierarchy(ctx context.Context, roleID string) (*RoleHierarchy, error) {
	m.incrementCall("GetRoleHierarchy")
	if m.hierarchyError {
		return nil, errors.New("hierarchy error")
	}

	role, exists := m.roles[roleID]
	if !exists {
		return nil, errors.New("role not found")
	}

	hierarchy := &RoleHierarchy{
		Role:     role,
		Children: []*RoleHierarchy{},
		Depth:    0,
		Path:     []string{roleID},
	}

	// Add children recursively
	children, _ := m.GetChildRoles(ctx, roleID)
	for _, child := range children {
		childHierarchy, _ := m.GetRoleHierarchy(ctx, string(child.ID))
		if childHierarchy != nil {
			childHierarchy.Depth = hierarchy.Depth + 1
			hierarchy.Children = append(hierarchy.Children, childHierarchy)
		}
	}

	return hierarchy, nil
}

func (m *MockRoleRepository) UpdateParentRole(ctx context.Context, roleID, parentRoleID string) error {
	m.incrementCall("UpdateParentRole")
	if m.hierarchyError {
		return errors.New("hierarchy update failed")
	}

	// Check if roles exist
	if _, exists := m.roles[roleID]; !exists {
		return errors.New("role not found")
	}
	if _, exists := m.roles[parentRoleID]; !exists {
		return errors.New("parent role not found")
	}

	// Check for circular reference
	if m.wouldCreateCircularReference(roleID, parentRoleID) {
		return errors.New("circular reference detected")
	}

	m.roleHierarchy[roleID] = parentRoleID
	return nil
}

func (m *MockRoleRepository) RemoveParentRole(ctx context.Context, roleID string) error {
	m.incrementCall("RemoveParentRole")
	if m.hierarchyError {
		return errors.New("hierarchy update failed")
	}

	delete(m.roleHierarchy, roleID)
	return nil
}

// Permission operations
func (m *MockRoleRepository) AddPermissionToRole(ctx context.Context, roleID, permissionID string) error {
	m.incrementCall("AddPermissionToRole")
	if m.permissionError {
		return errors.New("permission add failed")
	}

	// Create a mock permission
	permission := entities.Permission(permissionID)
	m.permissions[roleID] = append(m.permissions[roleID], &permission)
	return nil
}

func (m *MockRoleRepository) RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error {
	m.incrementCall("RemovePermissionFromRole")
	if m.permissionError {
		return errors.New("permission remove failed")
	}

	permissions := m.permissions[roleID]
	var filtered []*entities.Permission
	for _, perm := range permissions {
		if string(*perm) != permissionID {
			filtered = append(filtered, perm)
		}
	}
	m.permissions[roleID] = filtered
	return nil
}

func (m *MockRoleRepository) GetRolePermissions(ctx context.Context, roleID string) ([]*entities.Permission, error) {
	m.incrementCall("GetRolePermissions")
	if m.permissionError {
		return nil, errors.New("permission get failed")
	}
	return m.permissions[roleID], nil
}

func (m *MockRoleRepository) GetAllRolePermissions(ctx context.Context, roleID string, includeInherited bool) ([]*entities.Permission, error) {
	m.incrementCall("GetAllRolePermissions")
	if m.permissionError {
		return nil, errors.New("permission get failed")
	}

	permissions := m.permissions[roleID]

	// If including inherited, get parent permissions
	if includeInherited {
		parentID, hasParent := m.roleHierarchy[roleID]
		if hasParent {
			parentPermissions, _ := m.GetAllRolePermissions(ctx, parentID, true)
			permissions = append(permissions, parentPermissions...)
		}
	}

	return permissions, nil
}

func (m *MockRoleRepository) UpdateRolePermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	m.incrementCall("UpdateRolePermissions")
	if m.permissionError {
		return errors.New("permission update failed")
	}

	var permissions []*entities.Permission
	for _, id := range permissionIDs {
		permission := entities.Permission(id)
		permissions = append(permissions, &permission)
	}
	m.permissions[roleID] = permissions
	return nil
}

// System roles
func (m *MockRoleRepository) GetSystemRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetSystemRoles")
	if m.getShouldFail {
		return nil, errors.New("get system roles failed")
	}

	var systemRoles []*entities.Role
	for _, role := range m.roles {
		if role.IsSystem {
			systemRoles = append(systemRoles, role)
		}
	}
	return systemRoles, nil
}

func (m *MockRoleRepository) CreateSystemRoles(ctx context.Context) error {
	m.incrementCall("CreateSystemRoles")
	if m.createShouldFail {
		return errors.New("create system roles failed")
	}

	// Create predefined system roles
	systemRoles := entities.PredefinedRoles()
	for _, role := range systemRoles {
		m.roles[string(role.ID)] = role
		m.rolesByName[role.Name] = role
	}
	return nil
}

func (m *MockRoleRepository) IsSystemRole(ctx context.Context, roleID string) (bool, error) {
	m.incrementCall("IsSystemRole")
	if m.getShouldFail {
		return false, errors.New("is system role check failed")
	}

	role, exists := m.roles[roleID]
	if !exists {
		return false, errors.New("role not found")
	}
	return role.IsSystem, nil
}

// Role assignment
func (m *MockRoleRepository) GetRoleUsers(ctx context.Context, roleID string) ([]string, error) {
	m.incrementCall("GetRoleUsers")
	if m.getShouldFail {
		return nil, errors.New("get role users failed")
	}
	return m.roleUsers[roleID], nil
}

func (m *MockRoleRepository) GetUserRoles(ctx context.Context, userID string) ([]*entities.Role, error) {
	m.incrementCall("GetUserRoles")
	if m.getShouldFail {
		return nil, errors.New("get user roles failed")
	}

	var roles []*entities.Role
	for _, roleID := range m.userRoles[userID] {
		if role, exists := m.roles[roleID]; exists {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

func (m *MockRoleRepository) AssignRoleToUser(ctx context.Context, roleID, userID string) error {
	m.incrementCall("AssignRoleToUser")
	if m.updateShouldFail {
		return errors.New("role assignment failed")
	}

	// Check if role exists
	if _, exists := m.roles[roleID]; !exists {
		return errors.New("role not found")
	}

	// Add user to role
	m.roleUsers[roleID] = append(m.roleUsers[roleID], userID)

	// Add role to user
	m.userRoles[userID] = append(m.userRoles[userID], roleID)

	return nil
}

func (m *MockRoleRepository) RemoveRoleFromUser(ctx context.Context, roleID, userID string) error {
	m.incrementCall("RemoveRoleFromUser")
	if m.updateShouldFail {
		return errors.New("role removal failed")
	}

	// Remove user from role
	users := m.roleUsers[roleID]
	var filteredUsers []string
	for _, uid := range users {
		if uid != userID {
			filteredUsers = append(filteredUsers, uid)
		}
	}
	m.roleUsers[roleID] = filteredUsers

	// Remove role from user
	roles := m.userRoles[userID]
	var filteredRoles []string
	for _, rid := range roles {
		if rid != roleID {
			filteredRoles = append(filteredRoles, rid)
		}
	}
	m.userRoles[userID] = filteredRoles

	return nil
}

func (m *MockRoleRepository) GetUsersWithAnyRole(ctx context.Context, roleIDs []string) ([]string, error) {
	m.incrementCall("GetUsersWithAnyRole")
	if m.getShouldFail {
		return nil, errors.New("get users with any role failed")
	}

	userSet := make(map[string]bool)
	for _, roleID := range roleIDs {
		for _, userID := range m.roleUsers[roleID] {
			userSet[userID] = true
		}
	}

	var users []string
	for userID := range userSet {
		users = append(users, userID)
	}
	return users, nil
}

// Status operations - simplified implementations
func (m *MockRoleRepository) ActivateRole(ctx context.Context, roleID string) error {
	m.incrementCall("ActivateRole")
	if role, exists := m.roles[roleID]; exists {
		role.IsDefault = true // Using IsDefault as active status for simplicity
	}
	return nil
}

func (m *MockRoleRepository) DeactivateRole(ctx context.Context, roleID string) error {
	m.incrementCall("DeactivateRole")
	if role, exists := m.roles[roleID]; exists {
		role.IsDefault = false
	}
	return nil
}

func (m *MockRoleRepository) GetActiveRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetActiveRoles")
	var activeRoles []*entities.Role
	for _, role := range m.roles {
		if role.IsDefault { // Using IsDefault as active status
			activeRoles = append(activeRoles, role)
		}
	}
	return activeRoles, nil
}

func (m *MockRoleRepository) GetInactiveRoles(ctx context.Context) ([]*entities.Role, error) {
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
func (m *MockRoleRepository) GetRoleStats(ctx context.Context) (*RoleStats, error) {
	m.incrementCall("GetRoleStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &RoleStats{TotalRoles: int64(len(m.roles))}, nil
}

func (m *MockRoleRepository) GetRoleUsageStats(ctx context.Context, roleID string) (*RoleUsageStats, error) {
	m.incrementCall("GetRoleUsageStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &RoleUsageStats{}, nil
}

func (m *MockRoleRepository) GetPermissionUsageStats(ctx context.Context) (*PermissionUsageStats, error) {
	m.incrementCall("GetPermissionUsageStats")
	if m.analyticsError {
		return nil, errors.New("analytics error")
	}
	return &PermissionUsageStats{}, nil
}

// Validation and security
func (m *MockRoleRepository) ValidateRoleHierarchy(ctx context.Context) error {
	m.incrementCall("ValidateRoleHierarchy")
	if m.hierarchyError {
		return errors.New("hierarchy validation failed")
	}

	// Check for circular references
	for roleID := range m.roles {
		if m.hasCircularReference(roleID, make(map[string]bool)) {
			return errors.New("circular reference detected")
		}
	}
	return nil
}

func (m *MockRoleRepository) DetectCircularReferences(ctx context.Context) ([]string, error) {
	m.incrementCall("DetectCircularReferences")
	if m.hierarchyError {
		return nil, errors.New("circular reference detection failed")
	}

	var circular []string
	for roleID := range m.roles {
		if m.hasCircularReference(roleID, make(map[string]bool)) {
			circular = append(circular, roleID)
		}
	}
	return circular, nil
}

func (m *MockRoleRepository) CheckRoleConflicts(ctx context.Context, userID string, roleIDs []string) (*RoleConflictResult, error) {
	m.incrementCall("CheckRoleConflicts")
	if m.hierarchyError {
		return nil, errors.New("conflict check failed")
	}

	return &RoleConflictResult{
		HasConflicts: false,
		Conflicts:    []RoleConflict{},
		Warnings:     []string{},
		Suggestions:  []string{},
	}, nil
}

// Helper methods
func (m *MockRoleRepository) wouldCreateCircularReference(roleID, parentRoleID string) bool {
	visited := make(map[string]bool)
	return m.hasCircularReferenceWithParent(parentRoleID, roleID, visited)
}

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

// Mock PermissionRepository (simplified)
type MockPermissionRepository struct {
	permissions map[string]*entities.Permission
}

func NewMockPermissionRepository() *MockPermissionRepository {
	return &MockPermissionRepository{
		permissions: make(map[string]*entities.Permission),
	}
}

// Stub implementations for PermissionRepository interface
func (m *MockPermissionRepository) Create(ctx context.Context, permission *entities.Permission) error {
	return nil
}

func (m *MockPermissionRepository) GetByID(ctx context.Context, id string) (*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByName(ctx context.Context, name string) (*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) Update(ctx context.Context, permission *entities.Permission) error {
	return nil
}

func (m *MockPermissionRepository) Delete(ctx context.Context, id string) error {
	return nil
}

func (m *MockPermissionRepository) CreateBatch(ctx context.Context, permissions []*entities.Permission) error {
	return nil
}

func (m *MockPermissionRepository) GetByIDs(ctx context.Context, ids []string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) List(ctx context.Context, opts PermissionListOptions) (*PermissionListResult, error) {
	return nil, nil
}

func (m *MockPermissionRepository) Search(ctx context.Context, query string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) Count(ctx context.Context, opts PermissionCountOptions) (int64, error) {
	return 0, nil
}

func (m *MockPermissionRepository) GetByResource(ctx context.Context, resource string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByAction(ctx context.Context, action string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByResourceAndAction(ctx context.Context, resource, action string) (*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetByCategory(ctx context.Context, category string) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetSystemPermissions(ctx context.Context) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) CreateSystemPermissions(ctx context.Context) error {
	return nil
}

func (m *MockPermissionRepository) IsSystemPermission(ctx context.Context, permissionID string) (bool, error) {
	return false, nil
}

func (m *MockPermissionRepository) ValidatePermission(ctx context.Context, resource, action, scope string) error {
	return nil
}

func (m *MockPermissionRepository) CheckPermissionExists(ctx context.Context, name string) (bool, error) {
	return false, nil
}

func (m *MockPermissionRepository) GetPermissionStats(ctx context.Context) (*PermissionStats, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetUnusedPermissions(ctx context.Context) ([]*entities.Permission, error) {
	return nil, nil
}

func (m *MockPermissionRepository) GetMostUsedPermissions(ctx context.Context, limit int) ([]*entities.Permission, error) {
	return nil, nil
}

// Test Functions

func TestMockRoleRepository_BasicCRUD(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create test role
	role, err := entities.NewRole("test-role", "Test Role", "A test role")
	if err != nil {
		t.Fatalf("Failed to create role: %v", err)
	}

	// Test Create
	err = repo.Create(ctx, role)
	if err != nil {
		t.Errorf("Unexpected error creating role: %v", err)
	}

	// Test duplicate creation should fail
	err = repo.Create(ctx, role)
	if err == nil {
		t.Error("Expected error for duplicate role creation")
	}

	// Test GetByID
	retrieved, err := repo.GetByID(ctx, string(role.ID))
	if err != nil {
		t.Errorf("Unexpected error getting role by ID: %v", err)
	}
	if retrieved.ID != role.ID {
		t.Errorf("Expected role ID %s, got %s", role.ID, retrieved.ID)
	}

	// Test GetByName
	retrieved, err = repo.GetByName(ctx, role.Name)
	if err != nil {
		t.Errorf("Unexpected error getting role by name: %v", err)
	}
	if retrieved.Name != role.Name {
		t.Errorf("Expected role name %s, got %s", role.Name, retrieved.Name)
	}

	// Test Update
	role.Description = "Updated description"
	err = repo.Update(ctx, role)
	if err != nil {
		t.Errorf("Unexpected error updating role: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, string(role.ID))
	if retrieved.Description != "Updated description" {
		t.Errorf("Expected updated description, got %s", retrieved.Description)
	}

	// Test Delete
	err = repo.Delete(ctx, string(role.ID))
	if err != nil {
		t.Errorf("Unexpected error deleting role: %v", err)
	}

	// Test getting deleted role should fail
	_, err = repo.GetByID(ctx, string(role.ID))
	if err == nil {
		t.Error("Expected error getting deleted role")
	}
}

func TestMockRoleRepository_BatchOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create test roles
	roles := []*entities.Role{}
	for i := 1; i <= 3; i++ {
		roleName := "test-role-" + string(rune(48+i)) // Convert to ASCII
		roleDisplay := "Test Role " + string(rune(48+i))
		role, err := entities.NewRole(roleName, roleDisplay, "Test role")
		if err != nil {
			t.Fatalf("Failed to create test role: %v", err)
		}
		roles = append(roles, role)
	}

	// Test CreateBatch
	err := repo.CreateBatch(ctx, roles)
	if err != nil {
		t.Errorf("Unexpected error in batch create: %v", err)
	}

	// Test GetByIDs
	var ids []string
	for _, role := range roles {
		ids = append(ids, string(role.ID))
	}

	retrieved, err := repo.GetByIDs(ctx, ids)
	if err != nil {
		t.Errorf("Unexpected error in batch get: %v", err)
	}
	if len(retrieved) != 3 {
		t.Errorf("Expected 3 roles, got %d", len(retrieved))
	}

	// Test UpdateBatch
	for _, role := range roles {
		role.Description = "Batch updated"
	}
	err = repo.UpdateBatch(ctx, roles)
	if err != nil {
		t.Errorf("Unexpected error in batch update: %v", err)
	}
}

func TestMockRoleRepository_HierarchyOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create parent and child roles
	parentRole, _ := entities.NewRole("parent-role", "Parent Role", "Parent role")
	childRole, _ := entities.NewRole("child-role", "Child Role", "Child role")

	repo.Create(ctx, parentRole)
	repo.Create(ctx, childRole)

	parentID := string(parentRole.ID)
	childID := string(childRole.ID)

	// Test UpdateParentRole
	err := repo.UpdateParentRole(ctx, childID, parentID)
	if err != nil {
		t.Errorf("Unexpected error setting parent role: %v", err)
	}

	// Test GetParentRole
	retrievedParent, err := repo.GetParentRole(ctx, childID)
	if err != nil {
		t.Errorf("Unexpected error getting parent role: %v", err)
	}
	if retrievedParent.ID != parentRole.ID {
		t.Error("Wrong parent role returned")
	}

	// Test GetChildRoles
	children, err := repo.GetChildRoles(ctx, parentID)
	if err != nil {
		t.Errorf("Unexpected error getting child roles: %v", err)
	}
	if len(children) != 1 || children[0].ID != childRole.ID {
		t.Error("Wrong child roles returned")
	}

	// Test GetRoleHierarchy
	hierarchy, err := repo.GetRoleHierarchy(ctx, parentID)
	if err != nil {
		t.Errorf("Unexpected error getting role hierarchy: %v", err)
	}
	if hierarchy.Role.ID != parentRole.ID {
		t.Error("Wrong root role in hierarchy")
	}
	if len(hierarchy.Children) != 1 {
		t.Errorf("Expected 1 child in hierarchy, got %d", len(hierarchy.Children))
	}

	// Test RemoveParentRole
	err = repo.RemoveParentRole(ctx, childID)
	if err != nil {
		t.Errorf("Unexpected error removing parent role: %v", err)
	}

	_, err = repo.GetParentRole(ctx, childID)
	if err == nil {
		t.Error("Expected error after removing parent role")
	}
}

func TestMockRoleRepository_CircularReferenceDetection(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create roles for circular reference test
	roleA, _ := entities.NewRole("role-a", "Role A", "Role A")
	roleB, _ := entities.NewRole("role-b", "Role B", "Role B")
	roleC, _ := entities.NewRole("role-c", "Role C", "Role C")

	repo.Create(ctx, roleA)
	repo.Create(ctx, roleB)
	repo.Create(ctx, roleC)

	idA := string(roleA.ID)
	idB := string(roleB.ID)
	idC := string(roleC.ID)

	// Create hierarchy: A -> B -> C
	repo.UpdateParentRole(ctx, idB, idA)
	repo.UpdateParentRole(ctx, idC, idB)

	// Try to create circular reference: C -> A (should fail)
	err := repo.UpdateParentRole(ctx, idA, idC)
	if err == nil {
		t.Error("Expected error for circular reference")
	}

	// Test ValidateRoleHierarchy
	err = repo.ValidateRoleHierarchy(ctx)
	if err != nil {
		t.Errorf("Unexpected error validating hierarchy: %v", err)
	}

	// Test DetectCircularReferences
	circular, err := repo.DetectCircularReferences(ctx)
	if err != nil {
		t.Errorf("Unexpected error detecting circular references: %v", err)
	}
	if len(circular) != 0 {
		t.Errorf("Expected no circular references, found %d", len(circular))
	}
}

func TestMockRoleRepository_PermissionOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("permission-test", "Permission Test Role", "Test role for permissions")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test AddPermissionToRole
	err := repo.AddPermissionToRole(ctx, roleID, "user:read")
	if err != nil {
		t.Errorf("Unexpected error adding permission: %v", err)
	}

	err = repo.AddPermissionToRole(ctx, roleID, "user:write")
	if err != nil {
		t.Errorf("Unexpected error adding permission: %v", err)
	}

	// Test GetRolePermissions
	permissions, err := repo.GetRolePermissions(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting permissions: %v", err)
	}
	if len(permissions) != 2 {
		t.Errorf("Expected 2 permissions, got %d", len(permissions))
	}

	// Test UpdateRolePermissions
	newPermissions := []string{"admin:read", "admin:write", "admin:delete"}
	err = repo.UpdateRolePermissions(ctx, roleID, newPermissions)
	if err != nil {
		t.Errorf("Unexpected error updating permissions: %v", err)
	}

	permissions, _ = repo.GetRolePermissions(ctx, roleID)
	if len(permissions) != 3 {
		t.Errorf("Expected 3 permissions after update, got %d", len(permissions))
	}

	// Test RemovePermissionFromRole
	err = repo.RemovePermissionFromRole(ctx, roleID, "admin:delete")
	if err != nil {
		t.Errorf("Unexpected error removing permission: %v", err)
	}

	permissions, _ = repo.GetRolePermissions(ctx, roleID)
	if len(permissions) != 2 {
		t.Errorf("Expected 2 permissions after removal, got %d", len(permissions))
	}
}

func TestMockRoleRepository_RoleAssignment(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("assignment-test", "Assignment Test", "Test role for assignment")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	userID1 := "user_1"
	userID2 := "user_2"

	// Test AssignRoleToUser
	err := repo.AssignRoleToUser(ctx, roleID, userID1)
	if err != nil {
		t.Errorf("Unexpected error assigning role: %v", err)
	}

	err = repo.AssignRoleToUser(ctx, roleID, userID2)
	if err != nil {
		t.Errorf("Unexpected error assigning role: %v", err)
	}

	// Test GetRoleUsers
	users, err := repo.GetRoleUsers(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting role users: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}

	// Test GetUserRoles
	userRoles, err := repo.GetUserRoles(ctx, userID1)
	if err != nil {
		t.Errorf("Unexpected error getting user roles: %v", err)
	}
	if len(userRoles) != 1 || userRoles[0].ID != role.ID {
		t.Error("Wrong user roles returned")
	}

	// Test RemoveRoleFromUser
	err = repo.RemoveRoleFromUser(ctx, roleID, userID1)
	if err != nil {
		t.Errorf("Unexpected error removing role from user: %v", err)
	}

	users, _ = repo.GetRoleUsers(ctx, roleID)
	if len(users) != 1 {
		t.Errorf("Expected 1 user after removal, got %d", len(users))
	}

	// Test GetUsersWithAnyRole
	allUsers, err := repo.GetUsersWithAnyRole(ctx, []string{roleID})
	if err != nil {
		t.Errorf("Unexpected error getting users with any role: %v", err)
	}
	if len(allUsers) != 1 {
		t.Errorf("Expected 1 user with role, got %d", len(allUsers))
	}
}

func TestMockRoleRepository_SystemRoles(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Test CreateSystemRoles
	err := repo.CreateSystemRoles(ctx)
	if err != nil {
		t.Errorf("Unexpected error creating system roles: %v", err)
	}

	// Test GetSystemRoles
	systemRoles, err := repo.GetSystemRoles(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting system roles: %v", err)
	}
	if len(systemRoles) == 0 {
		t.Error("Expected system roles to be created")
	}

	// Verify system roles have correct properties
	for _, role := range systemRoles {
		if !role.IsSystem {
			t.Error("System role not marked as system")
		}

		// Test IsSystemRole
		isSystem, err := repo.IsSystemRole(ctx, string(role.ID))
		if err != nil {
			t.Errorf("Unexpected error checking if role is system: %v", err)
		}
		if !isSystem {
			t.Error("IsSystemRole returned false for system role")
		}
	}
}

func TestMockRoleRepository_QueryOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create test roles
	systemRole, _ := entities.NewRole("system-role", "System Role", "System role")
	systemRole.IsSystem = true
	customRole, _ := entities.NewRole("custom-role", "Custom Role", "Custom role")
	customRole.IsSystem = false

	repo.Create(ctx, systemRole)
	repo.Create(ctx, customRole)

	// Test List with no filters
	result, err := repo.List(ctx, RoleListOptions{})
	if err != nil {
		t.Errorf("Unexpected error listing roles: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Expected 2 total roles, got %d", result.Total)
	}

	// Test List with system role filter
	isSystem := true
	result, err = repo.List(ctx, RoleListOptions{IsSystem: &isSystem})
	if err != nil {
		t.Errorf("Unexpected error listing system roles: %v", err)
	}
	if len(result.Roles) != 1 {
		t.Errorf("Expected 1 system role, got %d", len(result.Roles))
	}

	// Test Count
	count, err := repo.Count(ctx, RoleCountOptions{})
	if err != nil {
		t.Errorf("Unexpected error counting roles: %v", err)
	}
	if count != 2 {
		t.Errorf("Expected count of 2, got %d", count)
	}
}

func TestMockRoleRepository_StatusOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("status-test", "Status Test", "Test role for status")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test ActivateRole
	err := repo.ActivateRole(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error activating role: %v", err)
	}

	// Test GetActiveRoles
	activeRoles, err := repo.GetActiveRoles(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting active roles: %v", err)
	}
	if len(activeRoles) != 1 {
		t.Errorf("Expected 1 active role, got %d", len(activeRoles))
	}

	// Test DeactivateRole
	err = repo.DeactivateRole(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error deactivating role: %v", err)
	}

	// Test GetInactiveRoles
	inactiveRoles, err := repo.GetInactiveRoles(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting inactive roles: %v", err)
	}
	if len(inactiveRoles) != 1 {
		t.Errorf("Expected 1 inactive role, got %d", len(inactiveRoles))
	}
}

func TestMockRoleRepository_Analytics(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("analytics-test", "Analytics Test", "Test role for analytics")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test GetRoleStats
	stats, err := repo.GetRoleStats(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting role stats: %v", err)
	}
	if stats.TotalRoles != 1 {
		t.Errorf("Expected 1 total role, got %d", stats.TotalRoles)
	}

	// Test analytics error
	repo.analyticsError = true
	_, err = repo.GetRoleStats(ctx)
	if err == nil {
		t.Error("Expected analytics error")
	}

	// Test other analytics methods
	repo.analyticsError = false
	_, err = repo.GetRoleUsageStats(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting role usage stats: %v", err)
	}

	_, err = repo.GetPermissionUsageStats(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting permission usage stats: %v", err)
	}
}

func TestMockRoleRepository_ErrorHandling(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Test create failure
	repo.SetCreateShouldFail(true)
	role, _ := entities.NewRole("error-test", "Error Test", "Test role for errors")
	err := repo.Create(ctx, role)
	if err == nil {
		t.Error("Expected create to fail")
	}

	// Test custom error
	customErr := errors.New("custom error")
	repo.SetError(customErr)
	repo.SetCreateShouldFail(false)
	err = repo.Create(ctx, role)
	if err != customErr {
		t.Errorf("Expected custom error, got %v", err)
	}

	// Test hierarchy error
	repo.SetError(nil)
	repo.Create(ctx, role)

	repo.SetHierarchyError(true)
	err = repo.ValidateRoleHierarchy(ctx)
	if err == nil {
		t.Error("Expected hierarchy error")
	}

	// Test query error
	repo.queryError = true
	_, err = repo.List(ctx, RoleListOptions{})
	if err == nil {
		t.Error("Expected query error")
	}
}

func TestMockRoleRepository_CallTracking(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("tracking-test", "Tracking Test", "Test role for call tracking")

	// Test call counting
	repo.Create(ctx, role)
	repo.GetByID(ctx, string(role.ID))
	repo.GetByID(ctx, string(role.ID))

	if repo.GetCallCount("Create") != 1 {
		t.Errorf("Expected 1 Create call, got %d", repo.GetCallCount("Create"))
	}
	if repo.GetCallCount("GetByID") != 2 {
		t.Errorf("Expected 2 GetByID calls, got %d", repo.GetCallCount("GetByID"))
	}
	if repo.GetCallCount("Update") != 0 {
		t.Errorf("Expected 0 Update calls, got %d", repo.GetCallCount("Update"))
	}
}

func TestMockRoleRepository_InheritedPermissions(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create parent and child roles
	parentRole, _ := entities.NewRole("parent-perm", "Parent Permission Role", "Parent role")
	childRole, _ := entities.NewRole("child-perm", "Child Permission Role", "Child role")

	repo.Create(ctx, parentRole)
	repo.Create(ctx, childRole)

	parentID := string(parentRole.ID)
	childID := string(childRole.ID)

	// Set up hierarchy
	repo.UpdateParentRole(ctx, childID, parentID)

	// Add permissions to parent
	repo.AddPermissionToRole(ctx, parentID, "parent:read")
	repo.AddPermissionToRole(ctx, parentID, "parent:write")

	// Add permissions to child
	repo.AddPermissionToRole(ctx, childID, "child:read")

	// Test GetAllRolePermissions without inheritance
	childPerms, err := repo.GetAllRolePermissions(ctx, childID, false)
	if err != nil {
		t.Errorf("Unexpected error getting child permissions: %v", err)
	}
	if len(childPerms) != 1 {
		t.Errorf("Expected 1 child permission, got %d", len(childPerms))
	}

	// Test GetAllRolePermissions with inheritance
	allPerms, err := repo.GetAllRolePermissions(ctx, childID, true)
	if err != nil {
		t.Errorf("Unexpected error getting all permissions: %v", err)
	}
	if len(allPerms) != 3 { // 1 child + 2 parent
		t.Errorf("Expected 3 total permissions, got %d", len(allPerms))
	}
}

// Benchmark tests
func BenchmarkMockRoleRepository_Create(b *testing.B) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		role, _ := entities.NewRole("bench-role-"+string(rune(i)), "Bench Role", "Benchmark role")
		repo.Create(ctx, role)
	}
}

func BenchmarkMockRoleRepository_GetByID(b *testing.B) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Setup
	role, _ := entities.NewRole("bench-role", "Bench Role", "Benchmark role")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.GetByID(ctx, roleID)
	}
}
