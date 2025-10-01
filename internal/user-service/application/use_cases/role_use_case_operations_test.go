package use_cases

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/stretchr/testify/assert"
)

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
