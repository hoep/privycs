package use_cases

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// MockRoleRepository for testing
type MockRoleRepository struct {
	roles                  map[string]*entities.Role
	rolesByName            map[string]*entities.Role
	getShouldFail          bool
	createShouldFail       bool
	updateShouldFail       bool
	deleteShouldFail       bool
	listShouldFail         bool
	getUserRolesShouldFail bool
	callCount              map[string]int
}

func NewMockRoleRepository() *MockRoleRepository {
	return &MockRoleRepository{
		roles:       make(map[string]*entities.Role),
		rolesByName: make(map[string]*entities.Role),
		callCount:   make(map[string]int),
	}
}

func (m *MockRoleRepository) AddRole(role *entities.Role) {
	m.roles[string(role.ID)] = role
	m.rolesByName[role.Name] = role
}

func (m *MockRoleRepository) SetGetShouldFail(fail bool) {
	m.getShouldFail = fail
}

func (m *MockRoleRepository) SetCreateShouldFail(fail bool) {
	m.createShouldFail = fail
}

func (m *MockRoleRepository) SetUpdateShouldFail(fail bool) {
	m.updateShouldFail = fail
}

func (m *MockRoleRepository) SetDeleteShouldFail(fail bool) {
	m.deleteShouldFail = fail
}

func (m *MockRoleRepository) SetListShouldFail(fail bool) {
	m.listShouldFail = fail
}

func (m *MockRoleRepository) SetGetUserRolesShouldFail(fail bool) {
	m.getUserRolesShouldFail = fail
}

func (m *MockRoleRepository) GetCallCount(method string) int {
	return m.callCount[method]
}

func (m *MockRoleRepository) incrementCall(method string) {
	m.callCount[method]++
}

func (m *MockRoleRepository) Create(ctx context.Context, role *entities.Role) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return errors.New("create failed")
	}
	m.AddRole(role)
	return nil
}

func (m *MockRoleRepository) GetByID(ctx context.Context, id string) (*entities.Role, error) {
	m.incrementCall("GetByID")
	if m.getShouldFail {
		return nil, errors.New("get failed")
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
	m.AddRole(role)
	return nil
}

func (m *MockRoleRepository) Delete(ctx context.Context, id string) error {
	m.incrementCall("Delete")
	if m.deleteShouldFail {
		return errors.New("delete failed")
	}
	return nil
}

func (m *MockRoleRepository) List(ctx context.Context, opts repositories.RoleListOptions) (*repositories.RoleListResult, error) {
	m.incrementCall("List")
	if m.listShouldFail {
		return nil, errors.New("failed to list roles")
	}
	var roles []*entities.Role
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return &repositories.RoleListResult{
		Roles: roles,
		Total: int64(len(roles)),
	}, nil
}

func (m *MockRoleRepository) GetUserRoles(ctx context.Context, userID string) ([]*entities.Role, error) {
	m.incrementCall("GetUserRoles")
	if m.getUserRolesShouldFail {
		return nil, errors.New("failed to get user roles")
	}
	var roles []*entities.Role
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

// Additional methods to fully implement RoleRepository interface

// Batch operations
func (m *MockRoleRepository) CreateBatch(ctx context.Context, roles []*entities.Role) error {
	m.incrementCall("CreateBatch")
	if m.createShouldFail {
		return errors.New("create batch failed")
	}
	for _, role := range roles {
		m.AddRole(role)
	}
	return nil
}

func (m *MockRoleRepository) GetByIDs(ctx context.Context, ids []string) ([]*entities.Role, error) {
	m.incrementCall("GetByIDs")
	if m.getShouldFail {
		return nil, errors.New("get batch failed")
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
		return errors.New("update batch failed")
	}
	for _, role := range roles {
		m.AddRole(role)
	}
	return nil
}

// Search and count operations
func (m *MockRoleRepository) Search(ctx context.Context, query string) ([]*entities.Role, error) {
	m.incrementCall("Search")
	if m.getShouldFail {
		return nil, errors.New("search failed")
	}
	var roles []*entities.Role
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

func (m *MockRoleRepository) Count(ctx context.Context, opts repositories.RoleCountOptions) (int64, error) {
	m.incrementCall("Count")
	if m.getShouldFail {
		return 0, errors.New("count failed")
	}
	return int64(len(m.roles)), nil
}

// Hierarchy operations - stub implementations
func (m *MockRoleRepository) GetParentRole(ctx context.Context, roleID string) (*entities.Role, error) {
	m.incrementCall("GetParentRole")
	if m.getShouldFail {
		return nil, errors.New("get parent role failed")
	}
	return nil, nil // No parent role in mock
}

func (m *MockRoleRepository) GetChildRoles(ctx context.Context, roleID string) ([]*entities.Role, error) {
	m.incrementCall("GetChildRoles")
	if m.getShouldFail {
		return nil, errors.New("get child roles failed")
	}
	return []*entities.Role{}, nil
}

func (m *MockRoleRepository) GetRoleHierarchy(ctx context.Context, roleID string) (*repositories.RoleHierarchy, error) {
	m.incrementCall("GetRoleHierarchy")
	if m.getShouldFail {
		return nil, errors.New("get role hierarchy failed")
	}
	if role, exists := m.roles[roleID]; exists {
		return &repositories.RoleHierarchy{
			Role:     role,
			Depth:    0,
			Path:     []string{roleID},
			Children: []*repositories.RoleHierarchy{},
		}, nil
	}
	return nil, errors.New("role not found")
}

func (m *MockRoleRepository) UpdateParentRole(ctx context.Context, roleID, parentRoleID string) error {
	m.incrementCall("UpdateParentRole")
	if m.updateShouldFail {
		return errors.New("update parent role failed")
	}
	return nil
}

func (m *MockRoleRepository) RemoveParentRole(ctx context.Context, roleID string) error {
	m.incrementCall("RemoveParentRole")
	if m.updateShouldFail {
		return errors.New("remove parent role failed")
	}
	return nil
}

// Permission operations - stub implementations
func (m *MockRoleRepository) AddPermissionToRole(ctx context.Context, roleID, permissionID string) error {
	m.incrementCall("AddPermissionToRole")
	if m.updateShouldFail {
		return errors.New("add permission to role failed")
	}
	return nil
}

func (m *MockRoleRepository) RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error {
	m.incrementCall("RemovePermissionFromRole")
	if m.updateShouldFail {
		return errors.New("remove permission from role failed")
	}
	return nil
}

func (m *MockRoleRepository) GetRolePermissions(ctx context.Context, roleID string) ([]*entities.Permission, error) {
	m.incrementCall("GetRolePermissions")
	if m.getShouldFail {
		return nil, errors.New("get role permissions failed")
	}
	if role, exists := m.roles[roleID]; exists {
		var perms []*entities.Permission
		for _, perm := range role.Permissions {
			// Since Permission is defined as a string type, but the interface expects *Permission,
			// we need to create pointers to the Permission string values
			permission := perm
			perms = append(perms, &permission)
		}
		return perms, nil
	}
	return []*entities.Permission{}, nil
}

func (m *MockRoleRepository) GetAllRolePermissions(ctx context.Context, roleID string, includeInherited bool) ([]*entities.Permission, error) {
	m.incrementCall("GetAllRolePermissions")
	return m.GetRolePermissions(ctx, roleID)
}

func (m *MockRoleRepository) UpdateRolePermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	m.incrementCall("UpdateRolePermissions")
	if m.updateShouldFail {
		return errors.New("update role permissions failed")
	}
	if role, exists := m.roles[roleID]; exists {
		var permissions []entities.Permission
		for _, permID := range permissionIDs {
			permissions = append(permissions, entities.Permission(permID))
		}
		role.Permissions = permissions
	}
	return nil
}

// System roles operations
func (m *MockRoleRepository) GetSystemRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetSystemRoles")
	if m.getShouldFail {
		return nil, errors.New("get system roles failed")
	}
	var roles []*entities.Role
	for _, role := range m.roles {
		if role.IsSystem {
			roles = append(roles, role)
		}
	}
	return roles, nil
}

func (m *MockRoleRepository) CreateSystemRoles(ctx context.Context) error {
	m.incrementCall("CreateSystemRoles")
	if m.createShouldFail {
		return errors.New("create system roles failed")
	}
	return nil
}

func (m *MockRoleRepository) IsSystemRole(ctx context.Context, roleID string) (bool, error) {
	m.incrementCall("IsSystemRole")
	if m.getShouldFail {
		return false, errors.New("is system role failed")
	}
	if role, exists := m.roles[roleID]; exists {
		return role.IsSystem, nil
	}
	return false, nil
}

// Role assignment operations
func (m *MockRoleRepository) GetRoleUsers(ctx context.Context, roleID string) ([]string, error) {
	m.incrementCall("GetRoleUsers")
	if m.getShouldFail {
		return nil, errors.New("get role users failed")
	}
	return []string{"user1", "user2"}, nil
}

func (m *MockRoleRepository) AssignRoleToUser(ctx context.Context, roleID, userID string) error {
	m.incrementCall("AssignRoleToUser")
	if m.updateShouldFail {
		return errors.New("assign role to user failed")
	}
	return nil
}

func (m *MockRoleRepository) RemoveRoleFromUser(ctx context.Context, roleID, userID string) error {
	m.incrementCall("RemoveRoleFromUser")
	if m.updateShouldFail {
		return errors.New("remove role from user failed")
	}
	return nil
}

func (m *MockRoleRepository) GetUsersWithAnyRole(ctx context.Context, roleIDs []string) ([]string, error) {
	m.incrementCall("GetUsersWithAnyRole")
	if m.getShouldFail {
		return nil, errors.New("get users with any role failed")
	}
	return []string{"user1", "user2", "user3"}, nil
}

// Status operations
// Mock implementations for role activation/deactivation - simplified since Role doesn't have IsActive field
func (m *MockRoleRepository) ActivateRole(ctx context.Context, roleID string) error {
	m.incrementCall("ActivateRole")
	if m.updateShouldFail {
		return errors.New("activate role failed")
	}
	// In a real implementation, this might set a status field or metadata
	return nil
}

func (m *MockRoleRepository) DeactivateRole(ctx context.Context, roleID string) error {
	m.incrementCall("DeactivateRole")
	if m.updateShouldFail {
		return errors.New("deactivate role failed")
	}
	// In a real implementation, this might set a status field or metadata
	return nil
}

func (m *MockRoleRepository) GetActiveRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetActiveRoles")
	if m.getShouldFail {
		return nil, errors.New("get active roles failed")
	}
	// For mock purposes, return all roles as active
	var roles []*entities.Role
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

func (m *MockRoleRepository) GetInactiveRoles(ctx context.Context) ([]*entities.Role, error) {
	m.incrementCall("GetInactiveRoles")
	if m.getShouldFail {
		return nil, errors.New("get inactive roles failed")
	}
	// For mock purposes, return empty list
	return []*entities.Role{}, nil
}

// Analytics and reporting - stub implementations
func (m *MockRoleRepository) GetRoleStats(ctx context.Context) (*repositories.RoleStats, error) {
	m.incrementCall("GetRoleStats")
	if m.getShouldFail {
		return nil, errors.New("get role stats failed")
	}
	return &repositories.RoleStats{
		TotalRoles:     int64(len(m.roles)),
		ActiveRoles:    int64(len(m.roles)),
		SystemRoles:    1,
		CustomRoles:    int64(len(m.roles) - 1),
		RolesWithUsers: int64(len(m.roles)),
	}, nil
}

func (m *MockRoleRepository) GetRoleUsageStats(ctx context.Context, roleID string) (*repositories.RoleUsageStats, error) {
	m.incrementCall("GetRoleUsageStats")
	if m.getShouldFail {
		return nil, errors.New("get role usage stats failed")
	}
	return &repositories.RoleUsageStats{
		RoleID:          roleID,
		RoleName:        "Test Role",
		UserCount:       5,
		PermissionCount: 3,
		UsageFrequency:  0.8,
		IsActive:        true,
		TrendDirection:  "stable",
	}, nil
}

func (m *MockRoleRepository) GetPermissionUsageStats(ctx context.Context) (*repositories.PermissionUsageStats, error) {
	m.incrementCall("GetPermissionUsageStats")
	if m.getShouldFail {
		return nil, errors.New("get permission usage stats failed")
	}
	return &repositories.PermissionUsageStats{
		PermissionsByResource: map[string]int64{"users": 5, "roles": 3},
		PermissionsByAction:   map[string]int64{"read": 8, "write": 4},
	}, nil
}

// Validation and security operations
func (m *MockRoleRepository) ValidateRoleHierarchy(ctx context.Context) error {
	m.incrementCall("ValidateRoleHierarchy")
	if m.getShouldFail {
		return errors.New("validate role hierarchy failed")
	}
	return nil
}

func (m *MockRoleRepository) DetectCircularReferences(ctx context.Context) ([]string, error) {
	m.incrementCall("DetectCircularReferences")
	if m.getShouldFail {
		return nil, errors.New("detect circular references failed")
	}
	return []string{}, nil
}

func (m *MockRoleRepository) CheckRoleConflicts(ctx context.Context, userID string, roleIDs []string) (*repositories.RoleConflictResult, error) {
	m.incrementCall("CheckRoleConflicts")
	if m.getShouldFail {
		return nil, errors.New("check role conflicts failed")
	}
	return &repositories.RoleConflictResult{
		HasConflicts: false,
		Conflicts:    []repositories.RoleConflict{},
		Warnings:     []string{},
		Suggestions:  []string{},
	}, nil
}

// Test helper functions
func createTestRole() *entities.Role {
	role, _ := entities.NewRole("test_role", "Test Role", "A test role")
	role.Priority = 100
	role.MaxUsers = 1000
	role.Permissions = []entities.Permission{"users:read", "users:write"}
	return role
}

func createTestRoleRequest() *CreateRoleRequest {
	return &CreateRoleRequest{
		Name:        "test_role",
		DisplayName: "Test Role",
		Description: "A test role for testing",
		Permissions: []entities.Permission{"users:read", "users:write"},
		Priority:    100,
		MaxUsers:    1000,
		IsDefault:   false,
		RequestContext: RequestContext{
			ActorID:   entities.UserID("actor123"),
			IPAddress: net.IPv4(127, 0, 0, 1),
			UserAgent: "TestAgent/1.0",
		},
	}
}

func setupRoleUseCase() (*RoleUseCase, *MockRoleRepository, *MockUserRepository, *MockAuditLogRepository, *MockCacheRepository, *MockTransactionManager, *MockEventPublisher, *MockValidator) {
	roleRepo := NewMockRoleRepository()
	userRepo := NewMockUserRepository()
	auditRepo := NewMockAuditLogRepository()
	cacheRepo := NewMockCacheRepository()
	txMgr := NewMockTransactionManager()
	eventPub := &MockEventPublisher{}
	validator := &MockValidator{}

	roleUseCase := NewRoleUseCase(
		roleRepo,
		userRepo,
		auditRepo,
		cacheRepo,
		txMgr,
		eventPub,
		validator,
	)

	return roleUseCase, roleRepo, userRepo, auditRepo, cacheRepo, txMgr, eventPub, validator
}

// Test CreateRole method
func TestRoleUseCase_CreateRole(t *testing.T) {
	tests := []struct {
		name           string
		request        *CreateRoleRequest
		setupMocks     func(*MockValidator)
		expectedError  string
		expectedEvents int
	}{
		{
			name:           "successful_role_creation",
			request:        createTestRoleRequest(),
			setupMocks:     func(validator *MockValidator) {},
			expectedError:  "",
			expectedEvents: 1,
		},
		{
			name:    "role_creation_validation_failure",
			request: createTestRoleRequest(),
			setupMocks: func(validator *MockValidator) {
				validator.shouldFail = true
			},
			expectedError:  "validation failed",
			expectedEvents: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			roleUseCase, _, _, _, _, _, eventPub, validator := setupRoleUseCase()

			// Setup mocks
			if tt.setupMocks != nil {
				tt.setupMocks(validator)
			}

			// Execute create role
			result, err := roleUseCase.CreateRole(context.Background(), tt.request)

			// Verify results
			if tt.expectedError != "" {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.expectedError)
				} else if !contains(err.Error(), tt.expectedError) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
				if result == nil {
					t.Error("Expected result, got nil")
				}
			}

			// Verify events published
			if len(eventPub.GetPublishedEvents()) != tt.expectedEvents {
				t.Errorf("Expected %d events, got %d", tt.expectedEvents, len(eventPub.GetPublishedEvents()))
			}

			// Reset for next test
			eventPub.Reset()
		})
	}
}

// Test GetRole method
func TestRoleUseCase_GetRole(t *testing.T) {
	roleUseCase, roleRepo, _, _, _, _, _, _ := setupRoleUseCase()

	// Setup test data
	role := createTestRole()
	role.ID = entities.RoleID("role123")
	roleRepo.AddRole(role)

	result, err := roleUseCase.GetRole(context.Background(), entities.RoleID("role123"), RequestContext{
		ActorID:   entities.UserID("actor123"),
		IPAddress: net.IPv4(127, 0, 0, 1),
		UserAgent: "TestAgent/1.0",
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected result, got nil")
	} else {
		if result.ID != entities.RoleID("role123") {
			t.Errorf("Expected role ID role123, got %s", result.ID)
		}
	}
}

// Test UpdateRole method
func TestRoleUseCase_UpdateRole(t *testing.T) {
	roleUseCase, roleRepo, _, _, _, _, eventPub, _ := setupRoleUseCase()

	// Setup test data
	role := createTestRole()
	role.ID = entities.RoleID("role123")
	roleRepo.AddRole(role)

	displayName := "Updated Role"
	req := &UpdateRoleRequest{
		RoleID:      entities.RoleID("role123"),
		DisplayName: &displayName,
		RequestContext: RequestContext{
			ActorID:   entities.UserID("actor123"),
			IPAddress: net.IPv4(127, 0, 0, 1),
			UserAgent: "TestAgent/1.0",
		},
	}

	result, err := roleUseCase.UpdateRole(context.Background(), req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected result, got nil")
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test DeleteRole method
func TestRoleUseCase_DeleteRole(t *testing.T) {
	roleUseCase, roleRepo, _, _, _, _, eventPub, _ := setupRoleUseCase()

	// Setup test data
	role := createTestRole()
	role.ID = entities.RoleID("role123")
	roleRepo.AddRole(role)

	err := roleUseCase.DeleteRole(context.Background(), entities.RoleID("role123"), RequestContext{
		ActorID:   entities.UserID("actor123"),
		IPAddress: net.IPv4(127, 0, 0, 1),
		UserAgent: "TestAgent/1.0",
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test AssignRoleToUser method
func TestRoleUseCase_AssignRoleToUser(t *testing.T) {
	roleUseCase, roleRepo, userRepo, _, _, _, eventPub, _ := setupRoleUseCase()

	// Setup test data
	role := createTestRole()
	role.ID = entities.RoleID("role123")
	role.Name = "test_role"
	roleRepo.AddRole(role)

	user := createTestUser()
	user.ID = entities.UserID("user123")
	user.RoleIDs = []string{} // No existing roles
	userRepo.AddUser(user)

	req := &AssignRoleRequest{
		RoleID: entities.RoleID("role123"),
		UserID: entities.UserID("user123"),
		RequestContext: RequestContext{
			ActorID:   entities.UserID("actor123"),
			IPAddress: net.IPv4(127, 0, 0, 1),
			UserAgent: "TestAgent/1.0",
		},
	}

	err := roleUseCase.AssignRoleToUser(context.Background(), req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test RevokeRoleFromUser method
func TestRoleUseCase_RevokeRoleFromUser(t *testing.T) {
	roleUseCase, roleRepo, userRepo, _, _, _, eventPub, _ := setupRoleUseCase()

	// Setup test data
	role := createTestRole()
	role.ID = entities.RoleID("role123")
	role.Name = "test_role"
	roleRepo.AddRole(role)

	user := createTestUser()
	user.ID = entities.UserID("user123")
	user.RoleIDs = []string{"test_role", "other_role"}
	userRepo.AddUser(user)

	err := roleUseCase.RevokeRoleFromUser(context.Background(), entities.RoleID("role123"), entities.UserID("user123"), RequestContext{
		ActorID:   entities.UserID("actor123"),
		IPAddress: net.IPv4(127, 0, 0, 1),
		UserAgent: "TestAgent/1.0",
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test ListRoles method
func TestRoleUseCase_ListRoles(t *testing.T) {
	roleUseCase, roleRepo, _, _, _, _, _, _ := setupRoleUseCase()

	// Setup test data
	role1 := createTestRole()
	role1.ID = entities.RoleID("role1")
	role1.Name = "role1"
	roleRepo.AddRole(role1)

	role2 := createTestRole()
	role2.ID = entities.RoleID("role2")
	role2.Name = "role2"
	roleRepo.AddRole(role2)

	result, err := roleUseCase.ListRoles(context.Background(), RequestContext{
		ActorID:   entities.UserID("actor123"),
		IPAddress: net.IPv4(127, 0, 0, 1),
		UserAgent: "TestAgent/1.0",
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(result) != 2 {
		t.Errorf("Expected 2 roles, got %d", len(result))
	}
}

// Test GetUserRoles method
func TestRoleUseCase_GetUserRoles(t *testing.T) {
	roleUseCase, roleRepo, _, _, _, _, _, _ := setupRoleUseCase()

	// Setup test data
	role1 := createTestRole()
	role1.ID = entities.RoleID("role1")
	role1.Name = "role1"
	roleRepo.AddRole(role1)

	result, err := roleUseCase.GetUserRoles(context.Background(), entities.UserID("user123"), RequestContext{
		ActorID:   entities.UserID("actor123"),
		IPAddress: net.IPv4(127, 0, 0, 1),
		UserAgent: "TestAgent/1.0",
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(result) == 0 {
		t.Error("Expected at least one role")
	}
}

// Test helper methods
func TestRoleUseCase_HelperMethods(t *testing.T) {
	roleUseCase, _, _, _, _, _, _, _ := setupRoleUseCase()

	t.Run("to_role_response", func(t *testing.T) {
		role := createTestRole()
		role.ID = entities.RoleID("test_id")
		userCount := int64(5)

		response := roleUseCase.toRoleResponse(role, userCount)

		if response.ID != role.ID {
			t.Errorf("Expected ID %s, got %s", role.ID, response.ID)
		}
		if response.Name != role.Name {
			t.Errorf("Expected name %s, got %s", role.Name, response.Name)
		}
		if response.UserCount != userCount {
			t.Errorf("Expected user count %d, got %d", userCount, response.UserCount)
		}
	})

	t.Run("is_valid_permission", func(t *testing.T) {
		tests := []struct {
			permission entities.Permission
			expected   bool
		}{
			{"users:read", true},
			{"users:write", true},
			{"invalid", false},
			{"", false},
		}

		for _, test := range tests {
			result := roleUseCase.isValidPermission(test.permission)
			if result != test.expected {
				t.Errorf("Permission %s: expected %v, got %v", test.permission, test.expected, result)
			}
		}
	})
}

// Utility functions
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}
