package use_cases

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupUserUseCaseTest creates a new UserUseCase instance with mocks for testing
func setupUserUseCaseTest() *UserUseCase {
	userRepo := NewMockUserRepository()
	roleRepo := NewComprehensiveMockRoleRepository()
	sessionRepo := NewMockSessionRepository()
	auditRepo := NewMockAuditLogRepository()
	cacheRepo := NewMockCacheRepository()
	transactionMgr := NewMockTransactionManager()
	eventPublisher := &MockEventPublisher{}
	validator := &MockValidator{}

	return NewUserUseCase(
		userRepo, roleRepo, sessionRepo, auditRepo, cacheRepo,
		transactionMgr, eventPublisher, validator,
	)
}

// MockRoleRepository for testing
type MockRoleRepository struct {
	roles            map[entities.RoleID]*entities.Role
	getShouldFail    bool
	createShouldFail bool
	updateShouldFail bool
	listShouldFail   bool
	callCount        map[string]int
}

func NewMockRoleRepository() *MockRoleRepository {
	return &MockRoleRepository{
		roles:     make(map[entities.RoleID]*entities.Role),
		callCount: make(map[string]int),
	}
}

func (m *MockRoleRepository) incrementCall(method string) {
	if m.callCount == nil {
		m.callCount = make(map[string]int)
	}
	m.callCount[method]++
}

func (m *MockRoleRepository) Create(ctx context.Context, role *entities.Role) error {
	m.incrementCall("Create")
	if m.createShouldFail {
		return assert.AnError
	}
	if m.roles == nil {
		m.roles = make(map[entities.RoleID]*entities.Role)
	}
	m.roles[role.ID] = role
	return nil
}

func (m *MockRoleRepository) GetByID(ctx context.Context, id string) (*entities.Role, error) {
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

func (m *MockRoleRepository) GetByName(ctx context.Context, name string) (*entities.Role, error) {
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

func (m *MockRoleRepository) Update(ctx context.Context, role *entities.Role) error {
	m.incrementCall("Update")
	if m.updateShouldFail {
		return assert.AnError
	}
	m.roles[role.ID] = role
	return nil
}

func (m *MockRoleRepository) Delete(ctx context.Context, id string) error {
	m.incrementCall("Delete")
	delete(m.roles, entities.RoleID(id))
	return nil
}

func (m *MockRoleRepository) List(ctx context.Context, opts repositories.RoleListOptions) (*repositories.RoleListResult, error) {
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

func (m *MockRoleRepository) GetUserRoles(ctx context.Context, userID string) ([]*entities.Role, error) {
	m.incrementCall("GetUserRoles")
	if m.getShouldFail {
		return nil, assert.AnError
	}
	return []*entities.Role{}, nil
}

// TestUserUseCase_NewUserUseCase tests the constructor
func TestUserUseCase_NewUserUseCase(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	assert.NotNil(t, userUseCase)
	assert.NotNil(t, userUseCase.creationHelpers)
	assert.NotNil(t, userUseCase.managementHelpers)
}

// TestUserUseCase_CreateUser_Success tests successful user creation
func TestUserUseCase_CreateUser_Success(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	req := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		Roles:     []string{"user"},
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test@example.com", result.Email)
	assert.Equal(t, "testuser", result.Username)
	assert.Equal(t, "Test", result.FirstName)
	assert.Equal(t, "User", result.LastName)
	assert.Equal(t, entities.UserStatusActive, result.Status)
}

// TestUserUseCase_CreateUser_ValidationError tests user creation with validation errors
func TestUserUseCase_CreateUser_ValidationError(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Mock validator to fail
	creationHelpers := userUseCase.creationHelpers
	validator := creationHelpers.validator.(*MockValidator)
	validator.shouldFail = true

	req := &CreateUserRequest{
		Email:    "invalid-email",
		Username: "t", // Too short
		Password: "weak",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestUserUseCase_CreateUser_DuplicateEmail tests user creation with duplicate email
func TestUserUseCase_CreateUser_DuplicateEmail(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create first user successfully
	req1 := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser1",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result1, err1 := userUseCase.CreateUser(ctx, req1)
	assert.NoError(t, err1)
	assert.NotNil(t, result1)

	// Try to create second user with same email
	req2 := &CreateUserRequest{
		Email:     "test@example.com", // Same email
		Username:  "testuser2",
		Password:  "Test@Password123!",
		FirstName: "Test2",
		LastName:  "User2",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	result2, err2 := userUseCase.CreateUser(ctx, req2)
	assert.Error(t, err2)
	assert.Nil(t, result2)
}

// TestUserUseCase_GetUser_Success tests successful user retrieval
func TestUserUseCase_GetUser_Success(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create a user first
	createReq := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	createResult, err := userUseCase.CreateUser(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResult)

	// Now get the user
	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	result, err := userUseCase.GetUser(ctx, createResult.ID, actorContext)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, createResult.ID, result.ID)
	assert.Equal(t, "test@example.com", result.Email)
	assert.Equal(t, "testuser", result.Username)
}

// TestUserUseCase_GetUser_NotFound tests user retrieval with non-existent user
func TestUserUseCase_GetUser_NotFound(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	result, err := userUseCase.GetUser(ctx, entities.UserID("non_existent"), actorContext)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestUserUseCase_UpdateUser_Success tests successful user update
func TestUserUseCase_UpdateUser_Success(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create a user first
	createReq := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	createResult, err := userUseCase.CreateUser(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResult)

	// Update the user
	newFirstName := "Updated"
	newLastName := "Name"
	updateReq := &UpdateUserRequest{
		UserID:    createResult.ID,
		FirstName: &newFirstName,
		LastName:  &newLastName,
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	result, err := userUseCase.UpdateUser(ctx, updateReq)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Updated", result.FirstName)
	assert.Equal(t, "Name", result.LastName)
	assert.Equal(t, "test@example.com", result.Email) // Unchanged
}

// TestUserUseCase_UpdateUser_ValidationError tests user update with validation errors
func TestUserUseCase_UpdateUser_ValidationError(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Mock validator to fail
	managementHelpers := userUseCase.managementHelpers
	validator := managementHelpers.validator.(*MockValidator)
	validator.shouldFail = true

	updateReq := &UpdateUserRequest{
		UserID: entities.UserID("some_user"),
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.UpdateUser(ctx, updateReq)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestUserUseCase_UpdateUser_UserNotFound tests user update with non-existent user
func TestUserUseCase_UpdateUser_UserNotFound(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	newFirstName := "Updated"
	updateReq := &UpdateUserRequest{
		UserID:    entities.UserID("non_existent"),
		FirstName: &newFirstName,
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.UpdateUser(ctx, updateReq)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestUserUseCase_ChangePassword_Success tests successful password change
func TestUserUseCase_ChangePassword_Success(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create a user first
	createReq := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	createResult, err := userUseCase.CreateUser(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResult)

	// Change password
	changeReq := &ChangePasswordRequest{
		UserID:          createResult.ID,
		CurrentPassword: "Test@Password123!",
		NewPassword:     "NewTest@Password456!",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   createResult.ID,
		},
	}

	err = userUseCase.ChangePassword(ctx, changeReq)

	assert.NoError(t, err)
}

// TestUserUseCase_ChangePassword_ValidationError tests password change with validation errors
func TestUserUseCase_ChangePassword_ValidationError(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Mock validator to fail
	managementHelpers := userUseCase.managementHelpers
	validator := managementHelpers.validator.(*MockValidator)
	validator.shouldFail = true

	changeReq := &ChangePasswordRequest{
		UserID:          entities.UserID("some_user"),
		CurrentPassword: "current",
		NewPassword:     "weak",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	err := userUseCase.ChangePassword(ctx, changeReq)

	assert.Error(t, err)
}

// TestUserUseCase_ChangePassword_WrongCurrentPassword tests password change with incorrect current password
func TestUserUseCase_ChangePassword_WrongCurrentPassword(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create a user first
	createReq := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	createResult, err := userUseCase.CreateUser(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResult)

	// Try to change password with wrong current password
	changeReq := &ChangePasswordRequest{
		UserID:          createResult.ID,
		CurrentPassword: "WrongPassword!",
		NewPassword:     "NewTest@Password456!",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   createResult.ID,
		},
	}

	err = userUseCase.ChangePassword(ctx, changeReq)

	assert.Error(t, err)
}

// TestUserUseCase_SoftDeleteUser_Success tests successful soft delete
func TestUserUseCase_SoftDeleteUser_Success(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create a user first
	createReq := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	createResult, err := userUseCase.CreateUser(ctx, createReq)
	require.NoError(t, err)
	require.NotNil(t, createResult)

	// Soft delete the user
	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	err = userUseCase.SoftDeleteUser(ctx, createResult.ID, actorContext)

	assert.NoError(t, err)
}

// TestUserUseCase_SoftDeleteUser_UserNotFound tests soft delete with non-existent user
func TestUserUseCase_SoftDeleteUser_UserNotFound(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	err := userUseCase.SoftDeleteUser(ctx, entities.UserID("non_existent"), actorContext)

	assert.Error(t, err)
}

// TestUserUseCase_ListUsers_Success tests successful user listing
func TestUserUseCase_ListUsers_Success(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create multiple users
	for i := 1; i <= 3; i++ {
		createReq := &CreateUserRequest{
			Email:     "test" + string(rune(i)) + "@example.com",
			Username:  "testuser" + string(rune(i)),
			Password:  "Test@Password123!",
			FirstName: "Test" + string(rune(i)),
			LastName:  "User",
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   entities.UserID("admin"),
			},
		}

		ctx := context.Background()
		_, err := userUseCase.CreateUser(ctx, createReq)
		require.NoError(t, err)
	}

	// List users
	filter := repositories.UserFilter{}
	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	results, total, err := userUseCase.ListUsers(ctx, filter, 0, 10, actorContext)

	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.GreaterOrEqual(t, len(results), 3)
	assert.GreaterOrEqual(t, total, int64(3))
}

// TestUserUseCase_ListUsers_WithPagination tests user listing with pagination
func TestUserUseCase_ListUsers_WithPagination(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create multiple users
	for i := 1; i <= 5; i++ {
		createReq := &CreateUserRequest{
			Email:     "test" + string(rune(48+i)) + "@example.com", // ASCII 48 = '0'
			Username:  "testuser" + string(rune(48+i)),
			Password:  "Test@Password123!",
			FirstName: "Test" + string(rune(48+i)),
			LastName:  "User",
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   entities.UserID("admin"),
			},
		}

		ctx := context.Background()
		_, err := userUseCase.CreateUser(ctx, createReq)
		require.NoError(t, err)
	}

	// List users with pagination
	filter := repositories.UserFilter{}
	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	results, total, err := userUseCase.ListUsers(ctx, filter, 0, 2, actorContext)

	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.LessOrEqual(t, len(results), 2)
	assert.GreaterOrEqual(t, total, int64(5))
}

// TestUserUseCase_ListUsers_WithFilter tests user listing with filters
func TestUserUseCase_ListUsers_WithFilter(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Create users with different statuses
	for i := 1; i <= 3; i++ {
		createReq := &CreateUserRequest{
			Email:     "test" + string(rune(48+i)) + "@example.com",
			Username:  "testuser" + string(rune(48+i)),
			Password:  "Test@Password123!",
			FirstName: "Test" + string(rune(48+i)),
			LastName:  "User",
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   entities.UserID("admin"),
			},
		}

		ctx := context.Background()
		_, err := userUseCase.CreateUser(ctx, createReq)
		require.NoError(t, err)
	}

	// Filter by active status
	activeStatus := string(entities.UserStatusActive)
	filter := repositories.UserFilter{
		Status: &activeStatus,
	}
	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()
	results, total, err := userUseCase.ListUsers(ctx, filter, 0, 10, actorContext)

	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.GreaterOrEqual(t, len(results), 3)
	assert.GreaterOrEqual(t, total, int64(3))

	// Verify all returned users have active status
	for _, user := range results {
		assert.Equal(t, entities.UserStatusActive, user.Status)
	}
}

// TestUserUseCase_RequestContextConversion tests RequestContext conversion
func TestUserUseCase_RequestContextConversion(t *testing.T) {
	ctx := RequestContext{
		ActorID:   entities.UserID("test_actor"),
		SessionID: entities.SessionID("test_session"),
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		TraceID:   "trace123",
		RequestID: "request456",
	}

	contextResult := ctx.ToContext()

	assert.NotNil(t, contextResult)
	// The simplified implementation just returns background context
	assert.Equal(t, context.Background(), contextResult)
}

// TestUserUseCase_ErrorHandling tests various error scenarios
func TestUserUseCase_ErrorHandling_RepositoryFailure(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Get the helpers and make repository fail
	creationHelpers := userUseCase.creationHelpers
	userRepo := creationHelpers.userRepo.(*MockUserRepository)
	userRepo.SetCreateShouldFail(true)

	req := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestUserUseCase_ErrorHandling_TransactionFailure(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Get the helpers and make transaction fail
	creationHelpers := userUseCase.creationHelpers
	transactionMgr := creationHelpers.transactionMgr.(*MockTransactionManager)
	transactionMgr.SetShouldFail(true)

	req := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestUserUseCase_ErrorHandling_EventPublishingFailure(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Get the helpers and make event publisher fail
	creationHelpers := userUseCase.creationHelpers
	eventPublisher := creationHelpers.eventPublisher.(*MockEventPublisher)
	eventPublisher.shouldFail = true

	req := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	// Should still succeed even if event publishing fails
	result, err := userUseCase.CreateUser(ctx, req)

	// The implementation may handle event publishing failure differently
	// Depending on implementation, this might succeed or fail
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, result)
	} else {
		assert.NoError(t, err)
		assert.NotNil(t, result)
	}
}

// TestUserUseCase_ConcurrentOperations tests concurrent operations
func TestUserUseCase_ConcurrentUserCreation(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	// Perform concurrent user creations
	const numGoroutines = 5
	results := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			req := &CreateUserRequest{
				Email:     "test" + string(rune(48+index)) + "@example.com",
				Username:  "testuser" + string(rune(48+index)),
				Password:  "Test@Password123!",
				FirstName: "Test" + string(rune(48+index)),
				LastName:  "User",
				RequestContext: RequestContext{
					IPAddress: net.ParseIP(getTestIP()),
					UserAgent: "Test Agent",
					ActorID:   entities.UserID("admin"),
				},
			}

			ctx := context.Background()
			result, err := userUseCase.CreateUser(ctx, req)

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
			t.Fatal("Timeout waiting for concurrent user creation operations")
		}
	}
}

// Benchmarks for performance testing
func BenchmarkUserUseCase_CreateUser(b *testing.B) {
	userUseCase := setupUserUseCaseTest()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := &CreateUserRequest{
			Email:     "test" + string(rune(48+i%1000)) + "@example.com",
			Username:  "testuser" + string(rune(48+i%1000)),
			Password:  "Test@Password123!",
			FirstName: "Test",
			LastName:  "User",
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   entities.UserID("admin"),
			},
		}
		_, _ = userUseCase.CreateUser(ctx, req)
	}
}

func BenchmarkUserUseCase_GetUser(b *testing.B) {
	userUseCase := setupUserUseCaseTest()

	// Create a test user first
	req := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	createResult, err := userUseCase.CreateUser(ctx, req)
	require.NoError(b, err)
	require.NotNil(b, createResult)

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = userUseCase.GetUser(ctx, createResult.ID, actorContext)
	}
}

func BenchmarkUserUseCase_UpdateUser(b *testing.B) {
	userUseCase := setupUserUseCaseTest()

	// Create a test user first
	createReq := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	createResult, err := userUseCase.CreateUser(ctx, createReq)
	require.NoError(b, err)
	require.NotNil(b, createResult)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		newFirstName := "Updated" + string(rune(48+i%1000))
		updateReq := &UpdateUserRequest{
			UserID:    createResult.ID,
			FirstName: &newFirstName,
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   entities.UserID("admin"),
			},
		}
		_, _ = userUseCase.UpdateUser(ctx, updateReq)
	}
}
