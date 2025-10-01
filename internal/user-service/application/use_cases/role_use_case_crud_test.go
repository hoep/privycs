package use_cases

import (
	"context"
	"net"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/stretchr/testify/assert"
)

// setupRoleUseCaseTest creates a new RoleUseCase instance with mocks for testing
func setupRoleUseCaseTest() *RoleUseCase {
	roleRepo := NewComprehensiveMockRoleRepository()
	userRepo := NewMockUserRepository()
	auditRepo := NewMockAuditLogRepository()
	cacheRepo := NewMockCacheRepository()
	transactionMgr := NewMockTransactionManager()
	eventPublisher := &MockEventPublisher{}
	validator := &MockValidator{}

	return NewRoleUseCase(
		roleRepo, userRepo, auditRepo, cacheRepo, transactionMgr,
		eventPublisher, validator,
	)
}

// createTestRole creates a valid test role for testing
func createTestRole(name, displayName string) *entities.Role {
	role, err := entities.NewRole(name, displayName, "Test role description")
	if err != nil {
		panic(err)
	}
	role.Permissions = []entities.Permission{"users:read", "users:write"}
	role.Priority = 100
	role.MaxUsers = 1000
	return role
}

// TestRoleUseCase_NewRoleUseCase tests the constructor
func TestRoleUseCase_NewRoleUseCase(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	assert.NotNil(t, roleUseCase)
	assert.NotNil(t, roleUseCase.roleRepo)
	assert.NotNil(t, roleUseCase.userRepo)
	assert.NotNil(t, roleUseCase.auditRepo)
	assert.NotNil(t, roleUseCase.cacheRepo)
	assert.NotNil(t, roleUseCase.transactionMgr)
	assert.NotNil(t, roleUseCase.eventPublisher)
	assert.NotNil(t, roleUseCase.validator)
}

// TestRoleUseCase_CreateRole_Success tests successful role creation
func TestRoleUseCase_CreateRole_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	eventPublisher := roleUseCase.eventPublisher.(*MockEventPublisher)

	req := &CreateRoleRequest{
		Name:        "test_role",
		DisplayName: "Test Role",
		Description: "Test role description",
		Permissions: []entities.Permission{"users:read", "users:write"},
		Priority:    100,
		MaxUsers:    1000,
		IsDefault:   false,
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := roleUseCase.CreateRole(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test_role", result.Name)
	assert.Equal(t, "Test Role", result.DisplayName)
	assert.Equal(t, "Test role description", result.Description)
	assert.Equal(t, req.Permissions, result.Permissions)
	assert.Equal(t, 100, result.Priority)
	assert.Equal(t, 1000, result.MaxUsers)
	assert.False(t, result.IsDefault)
	assert.False(t, result.IsSystem)

	// Verify event was published
	events := eventPublisher.GetPublishedEvents()
	assert.Contains(t, events, "role.created")
}

// TestRoleUseCase_CreateRole_ValidationError tests role creation with validation errors
func TestRoleUseCase_CreateRole_ValidationError(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	validator := roleUseCase.validator.(*MockValidator)
	validator.shouldFail = true

	req := &CreateRoleRequest{
		Name:        "x", // Too short
		DisplayName: "",  // Empty
		Description: "",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := roleUseCase.CreateRole(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "validation failed")
}

// TestRoleUseCase_CreateRole_RepositoryError tests role creation with repository error
func TestRoleUseCase_CreateRole_RepositoryError(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	roleRepo.createShouldFail = true

	req := &CreateRoleRequest{
		Name:        "test_role",
		DisplayName: "Test Role",
		Description: "Test role description",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := roleUseCase.CreateRole(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestRoleUseCase_GetRole_Success tests successful role retrieval
func TestRoleUseCase_GetRole_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)

	// Create and add test role
	testRole := createTestRole("test_role", "Test Role")
	roleRepo.roles[testRole.ID] = testRole

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	result, err := roleUseCase.GetRole(ctx, testRole.ID, actorContext)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, testRole.ID, result.ID)
	assert.Equal(t, "test_role", result.Name)
	assert.Equal(t, "Test Role", result.DisplayName)
}

// TestRoleUseCase_GetRole_NotFound tests role retrieval with non-existent role
func TestRoleUseCase_GetRole_NotFound(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	result, err := roleUseCase.GetRole(ctx, entities.RoleID("non_existent"), actorContext)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestRoleUseCase_UpdateRole_Success tests successful role update
func TestRoleUseCase_UpdateRole_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	eventPublisher := roleUseCase.eventPublisher.(*MockEventPublisher)

	// Create and add test role
	testRole := createTestRole("test_role", "Test Role")
	roleRepo.roles[testRole.ID] = testRole

	newDisplayName := "Updated Role"
	newDescription := "Updated description"
	newPermissions := []entities.Permission{"users:read", "users:write", "users:delete"}
	newPriority := 200
	newMaxUsers := 2000

	req := &UpdateRoleRequest{
		RoleID:      testRole.ID,
		DisplayName: &newDisplayName,
		Description: &newDescription,
		Permissions: newPermissions,
		Priority:    &newPriority,
		MaxUsers:    &newMaxUsers,
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := roleUseCase.UpdateRole(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Updated Role", result.DisplayName)
	assert.Equal(t, "Updated description", result.Description)
	assert.Equal(t, newPermissions, result.Permissions)
	assert.Equal(t, 200, result.Priority)
	assert.Equal(t, 2000, result.MaxUsers)

	// Verify event was published
	events := eventPublisher.GetPublishedEvents()
	assert.Contains(t, events, "role.updated")
}

// TestRoleUseCase_UpdateRole_ValidationError tests role update with validation errors
func TestRoleUseCase_UpdateRole_ValidationError(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	validator := roleUseCase.validator.(*MockValidator)
	validator.shouldFail = true

	req := &UpdateRoleRequest{
		RoleID: entities.RoleID("some_role"),
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := roleUseCase.UpdateRole(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "validation failed")
}

// TestRoleUseCase_UpdateRole_RoleNotFound tests role update with non-existent role
func TestRoleUseCase_UpdateRole_RoleNotFound(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	newDisplayName := "Updated Role"
	req := &UpdateRoleRequest{
		RoleID:      entities.RoleID("non_existent"),
		DisplayName: &newDisplayName,
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := roleUseCase.UpdateRole(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestRoleUseCase_DeleteRole_Success tests successful role deletion
func TestRoleUseCase_DeleteRole_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	eventPublisher := roleUseCase.eventPublisher.(*MockEventPublisher)

	// Create and add test role
	testRole := createTestRole("test_role", "Test Role")
	testRole.IsSystem = false // Ensure it's not a system role
	roleRepo.roles[testRole.ID] = testRole

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	err := roleUseCase.DeleteRole(ctx, testRole.ID, actorContext)

	assert.NoError(t, err)

	// Verify event was published
	events := eventPublisher.GetPublishedEvents()
	assert.Contains(t, events, "role.deleted")
}

// TestRoleUseCase_DeleteRole_SystemRole tests deletion of system role (should fail)
func TestRoleUseCase_DeleteRole_SystemRole(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)

	// Create and add test role as system role
	testRole := createTestRole("system_role", "System Role")
	testRole.IsSystem = true
	roleRepo.roles[testRole.ID] = testRole

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	err := roleUseCase.DeleteRole(ctx, testRole.ID, actorContext)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot delete system role")
}

// TestRoleUseCase_DeleteRole_RoleNotFound tests deletion of non-existent role
func TestRoleUseCase_DeleteRole_RoleNotFound(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	err := roleUseCase.DeleteRole(ctx, entities.RoleID("non_existent"), actorContext)

	assert.Error(t, err)
}

// TestRoleUseCase_ListRoles_Success tests successful role listing
func TestRoleUseCase_ListRoles_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)

	// Create and add multiple test roles
	for i := 1; i <= 3; i++ {
		testRole := createTestRole("role_"+string(rune(48+i)), "Role "+string(rune(48+i)))
		roleRepo.roles[testRole.ID] = testRole
	}

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	results, err := roleUseCase.ListRoles(ctx, actorContext)

	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.GreaterOrEqual(t, len(results), 3)
}

// TestRoleUseCase_ListRoles_RepositoryError tests role listing with repository error
func TestRoleUseCase_ListRoles_RepositoryError(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	roleRepo.listShouldFail = true

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	results, err := roleUseCase.ListRoles(ctx, actorContext)

	assert.Error(t, err)
	assert.Nil(t, results)
}

// TestRoleUseCase_GetUserRoles_Success tests successful user roles retrieval
func TestRoleUseCase_GetUserRoles_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	results, err := roleUseCase.GetUserRoles(ctx, entities.UserID("test_user"), actorContext)

	assert.NoError(t, err)
	assert.NotNil(t, results)
}

// TestRoleUseCase_GetUserRoles_RepositoryError tests user roles retrieval with repository error
func TestRoleUseCase_GetUserRoles_RepositoryError(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	roleRepo.getShouldFail = true

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	results, err := roleUseCase.GetUserRoles(ctx, entities.UserID("test_user"), actorContext)

	assert.Error(t, err)
	assert.Nil(t, results)
}

// TestRoleUseCase_toRoleResponse tests response conversion
func TestRoleUseCase_toRoleResponse(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	testRole := createTestRole("test_role", "Test Role")
	testRole.IsSystem = true
	testRole.IsDefault = false
	testRole.Conditions = []entities.RoleCondition{}
	testRole.Metadata = map[string]interface{}{"key": "value"}

	response := roleUseCase.toRoleResponse(testRole, 100)

	assert.NotNil(t, response)
	assert.Equal(t, testRole.ID, response.ID)
	assert.Equal(t, "test_role", response.Name)
	assert.Equal(t, "Test Role", response.DisplayName)
	assert.Equal(t, testRole.Description, response.Description)
	assert.Equal(t, testRole.Permissions, response.Permissions)
	assert.Equal(t, testRole.Priority, response.Priority)
	assert.True(t, response.IsSystem)
	assert.False(t, response.IsDefault)
	assert.Equal(t, testRole.MaxUsers, response.MaxUsers)
	assert.Equal(t, int64(100), response.UserCount)
	assert.Equal(t, testRole.Conditions, response.Conditions)
	assert.Equal(t, testRole.Metadata, response.Metadata)
}

// TestRoleUseCase_isValidPermission tests permission validation
func TestRoleUseCase_isValidPermission(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	testCases := []struct {
		permission entities.Permission
		expected   bool
	}{
		{"users:read", true},
		{"users:write", true},
		{"users:delete", true},
		{"users:*", true},
		{"roles:read", true},
		{"vpn:*", true},
		{"admin:*", true},
		{"system:*", true},
		{"invalid:permission", false},
		{"", false},
		{"justtext", false},
	}

	for _, tc := range testCases {
		result := roleUseCase.isValidPermission(tc.permission)
		assert.Equal(t, tc.expected, result, "Permission: %s", tc.permission)
	}
}

// TestRoleUseCase_ErrorHandling tests various error scenarios
func TestRoleUseCase_ErrorHandling_RepositoryFailure(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	roleRepo.createShouldFail = true

	req := &CreateRoleRequest{
		Name:        "test_role",
		DisplayName: "Test Role",
		Description: "Test role description",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := roleUseCase.CreateRole(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestRoleUseCase_ErrorHandling_EventPublisherFailure(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	eventPublisher := roleUseCase.eventPublisher.(*MockEventPublisher)
	eventPublisher.shouldFail = true

	req := &CreateRoleRequest{
		Name:        "test_role",
		DisplayName: "Test Role",
		Description: "Test role description",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	// Should still succeed even if event publishing fails
	result, err := roleUseCase.CreateRole(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
}
