package use_cases

import (
	"context"
	"net"
	"testing"
	"time"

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

// TestRoleUseCase_AssignRoleToUser_Success tests successful role assignment
func TestRoleUseCase_AssignRoleToUser_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	userRepo := roleUseCase.userRepo.(*MockUserRepository)
	eventPublisher := roleUseCase.eventPublisher.(*MockEventPublisher)

	// Create and add test role
	testRole := createTestRole("test_role", "Test Role")
	roleRepo.roles[testRole.ID] = testRole

	// Create and add test user
	testUser := createTestUser("test@example.com", "testuser")
	userRepo.AddUser(testUser)

	req := &AssignRoleRequest{
		RoleID: testRole.ID,
		UserID: testUser.ID,
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	err := roleUseCase.AssignRoleToUser(ctx, req)

	assert.NoError(t, err)

	// Verify event was published
	events := eventPublisher.GetPublishedEvents()
	assert.Contains(t, events, "user.role_assigned")
}

// TestRoleUseCase_AssignRoleToUser_ValidationError tests role assignment with validation errors
func TestRoleUseCase_AssignRoleToUser_ValidationError(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	validator := roleUseCase.validator.(*MockValidator)
	validator.shouldFail = true

	req := &AssignRoleRequest{
		RoleID: entities.RoleID("some_role"),
		UserID: entities.UserID("some_user"),
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	err := roleUseCase.AssignRoleToUser(ctx, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
}

// TestRoleUseCase_AssignRoleToUser_RoleNotFound tests role assignment with non-existent role
func TestRoleUseCase_AssignRoleToUser_RoleNotFound(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	req := &AssignRoleRequest{
		RoleID: entities.RoleID("non_existent_role"),
		UserID: entities.UserID("some_user"),
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	err := roleUseCase.AssignRoleToUser(ctx, req)

	assert.Error(t, err)
}

// TestRoleUseCase_AssignRoleToUser_UserNotFound tests role assignment with non-existent user
func TestRoleUseCase_AssignRoleToUser_UserNotFound(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)

	// Create and add test role
	testRole := createTestRole("test_role", "Test Role")
	roleRepo.roles[testRole.ID] = testRole

	req := &AssignRoleRequest{
		RoleID: testRole.ID,
		UserID: entities.UserID("non_existent_user"),
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	err := roleUseCase.AssignRoleToUser(ctx, req)

	assert.Error(t, err)
}

// TestRoleUseCase_RevokeRoleFromUser_Success tests successful role revocation
func TestRoleUseCase_RevokeRoleFromUser_Success(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	userRepo := roleUseCase.userRepo.(*MockUserRepository)
	eventPublisher := roleUseCase.eventPublisher.(*MockEventPublisher)

	// Create and add test role
	testRole := createTestRole("test_role", "Test Role")
	roleRepo.roles[testRole.ID] = testRole

	// Create and add test user
	testUser := createTestUser("test@example.com", "testuser")
	userRepo.AddUser(testUser)

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	err := roleUseCase.RevokeRoleFromUser(ctx, testRole.ID, testUser.ID, actorContext)

	assert.NoError(t, err)

	// Verify event was published
	events := eventPublisher.GetPublishedEvents()
	assert.Contains(t, events, "user.role_revoked")
}

// TestRoleUseCase_RevokeRoleFromUser_RoleNotFound tests role revocation with non-existent role
func TestRoleUseCase_RevokeRoleFromUser_RoleNotFound(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	err := roleUseCase.RevokeRoleFromUser(ctx, entities.RoleID("non_existent"), entities.UserID("user"), actorContext)

	assert.Error(t, err)
}

// TestRoleUseCase_RevokeRoleFromUser_UserNotFound tests role revocation with non-existent user
func TestRoleUseCase_RevokeRoleFromUser_UserNotFound(t *testing.T) {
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
	err := roleUseCase.RevokeRoleFromUser(ctx, testRole.ID, entities.UserID("non_existent"), actorContext)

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

// TestRoleUseCase_HelperMethods tests helper methods
func TestRoleUseCase_createAndConfigureRole(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	req := &CreateRoleRequest{
		Name:        "test_role",
		DisplayName: "Test Role",
		Description: "Test description",
		Permissions: []entities.Permission{"users:read"},
		Priority:    100,
		MaxUsers:    500,
		IsDefault:   true,
		Conditions:  []entities.RoleCondition{},
		Metadata:    map[string]interface{}{"key": "value"},
	}

	role, err := roleUseCase.createAndConfigureRole(req)

	assert.NoError(t, err)
	assert.NotNil(t, role)
	assert.Equal(t, "test_role", role.Name)
	assert.Equal(t, "Test Role", role.DisplayName)
	assert.Equal(t, "Test description", role.Description)
	assert.Equal(t, req.Permissions, role.Permissions)
	assert.Equal(t, 100, role.Priority)
	assert.Equal(t, 500, role.MaxUsers)
	assert.True(t, role.IsDefault)
	assert.Equal(t, req.Conditions, role.Conditions)
	assert.Equal(t, req.Metadata, role.Metadata)
}

func TestRoleUseCase_applyRoleUpdates(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	role := createTestRole("test_role", "Test Role")

	newDisplayName := "Updated Role"
	newDescription := "Updated description"
	newPermissions := []entities.Permission{"users:*"}
	newPriority := 200
	newMaxUsers := 1000
	newConditions := []entities.RoleCondition{}
	newMetadata := map[string]interface{}{"updated": "true"}

	req := &UpdateRoleRequest{
		DisplayName: &newDisplayName,
		Description: &newDescription,
		Permissions: newPermissions,
		Priority:    &newPriority,
		MaxUsers:    &newMaxUsers,
		Conditions:  newConditions,
		Metadata:    newMetadata,
	}

	roleUseCase.applyRoleUpdates(req, role)

	assert.Equal(t, "Updated Role", role.DisplayName)
	assert.Equal(t, "Updated description", role.Description)
	assert.Equal(t, newPermissions, role.Permissions)
	assert.Equal(t, 200, role.Priority)
	assert.Equal(t, 1000, role.MaxUsers)
	assert.Equal(t, newConditions, role.Conditions)
	assert.Equal(t, newMetadata, role.Metadata)
}

func TestRoleUseCase_applyRoleUpdates_NilFields(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	role := createTestRole("test_role", "Test Role")
	originalDisplayName := role.DisplayName
	originalDescription := role.Description
	originalPriority := role.Priority
	originalMaxUsers := role.MaxUsers

	// Request with nil fields should not update those fields
	req := &UpdateRoleRequest{
		DisplayName: nil,
		Description: nil,
		Permissions: nil,
		Priority:    nil,
		MaxUsers:    nil,
		Conditions:  nil,
		Metadata:    nil,
	}

	roleUseCase.applyRoleUpdates(req, role)

	assert.Equal(t, originalDisplayName, role.DisplayName)
	assert.Equal(t, originalDescription, role.Description)
	assert.Equal(t, originalPriority, role.Priority)
	assert.Equal(t, originalMaxUsers, role.MaxUsers)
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

// TestRoleUseCase_ConcurrentOperations tests concurrent operations
func TestRoleUseCase_ConcurrentRoleCreation(t *testing.T) {
	roleUseCase := setupRoleUseCaseTest()

	// Perform concurrent role creations
	const numGoroutines = 5
	results := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			req := &CreateRoleRequest{
				Name:        "role_" + string(rune(48+index)),
				DisplayName: "Role " + string(rune(48+index)),
				Description: "Test role " + string(rune(48+index)),
				RequestContext: RequestContext{
					IPAddress: net.ParseIP(getTestIP()),
					UserAgent: "Test Agent",
					ActorID:   entities.UserID("admin"),
				},
			}

			ctx := context.Background()
			result, err := roleUseCase.CreateRole(ctx, req)

			if err != nil {
				results <- err
			} else if result == nil {
				results <- assert.AnError
			} else {
				results <- nil
			}
		}(i)
	}

	// Wait for all goroutines to complete and verify success
	for i := 0; i < numGoroutines; i++ {
		select {
		case err := <-results:
			assert.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for concurrent role creation operations")
		}
	}
}

// Benchmarks for performance testing
func BenchmarkRoleUseCase_CreateRole(b *testing.B) {
	roleUseCase := setupRoleUseCaseTest()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := &CreateRoleRequest{
			Name:        "role_" + string(rune(48+i%1000)),
			DisplayName: "Role " + string(rune(48+i%1000)),
			Description: "Test role",
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   entities.UserID("admin"),
			},
		}
		_, _ = roleUseCase.CreateRole(ctx, req)
	}
}

func BenchmarkRoleUseCase_GetRole(b *testing.B) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)

	// Create test role
	testRole := createTestRole("test_role", "Test Role")
	roleRepo.roles[testRole.ID] = testRole

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = roleUseCase.GetRole(ctx, testRole.ID, actorContext)
	}
}

func BenchmarkRoleUseCase_AssignRoleToUser(b *testing.B) {
	roleUseCase := setupRoleUseCaseTest()
	roleRepo := roleUseCase.roleRepo.(*ComprehensiveMockRoleRepository)
	userRepo := roleUseCase.userRepo.(*MockUserRepository)

	// Create test role and user
	testRole := createTestRole("test_role", "Test Role")
	roleRepo.roles[testRole.ID] = testRole
	testUser := createTestUser("test@example.com", "testuser")
	userRepo.AddUser(testUser)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := &AssignRoleRequest{
			RoleID: testRole.ID,
			UserID: testUser.ID,
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   entities.UserID("admin"),
			},
		}
		_ = roleUseCase.AssignRoleToUser(ctx, req)
	}
}
