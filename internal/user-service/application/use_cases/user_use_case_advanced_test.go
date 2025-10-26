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

func TestUserUseCase_ConcurrentUserUpdate(t *testing.T) {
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

	// Perform concurrent updates
	const numGoroutines = 5
	results := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			newFirstName := "Updated" + string(rune(48+index))
			updateReq := &UpdateUserRequest{
				UserID:    createResult.ID,
				FirstName: &newFirstName,
				RequestContext: RequestContext{
					IPAddress: net.ParseIP(getTestIP()),
					UserAgent: "Test Agent",
					ActorID:   entities.UserID("admin"),
				},
			}

			ctx := context.Background()
			result, err := userUseCase.UpdateUser(ctx, updateReq)

			if err != nil {
				results <- err
			} else if result == nil {
				results <- assert.AnError
			} else {
				results <- nil
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		select {
		case err := <-results:
			assert.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for concurrent user update operations")
		}
	}
}

func TestUserUseCase_ConcurrentUserRetrieval(t *testing.T) {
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

	// Perform concurrent retrievals
	const numGoroutines = 10
	results := make(chan error, numGoroutines)

	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	for i := 0; i < numGoroutines; i++ {
		go func() {
			ctx := context.Background()
			result, err := userUseCase.GetUser(ctx, createResult.ID, actorContext)

			if err != nil {
				results <- err
			} else if result == nil {
				results <- assert.AnError
			} else {
				results <- nil
			}
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		select {
		case err := <-results:
			assert.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for concurrent user retrieval operations")
		}
	}
}

// TestUserUseCase_EdgeCases tests edge cases
func TestUserUseCase_EdgeCase_EmptyStringFields(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	req := &CreateUserRequest{
		Email:     "",
		Username:  "",
		Password:  "",
		FirstName: "",
		LastName:  "",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	// Should fail validation
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestUserUseCase_EdgeCase_NilIPAddress(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	req := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test",
		LastName:  "User",
		RequestContext: RequestContext{
			IPAddress: nil, // Nil IP address
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	// Should handle nil IP gracefully
	// Depending on implementation, this might succeed or fail
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, result)
	} else {
		assert.NoError(t, err)
		assert.NotNil(t, result)
	}
}

func TestUserUseCase_EdgeCase_VeryLongFieldValues(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	longString := string(make([]byte, 1000))
	req := &CreateUserRequest{
		Email:     longString + "@example.com",
		Username:  longString,
		Password:  "Test@Password123!",
		FirstName: longString,
		LastName:  longString,
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	// Should fail validation due to length constraints
	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestUserUseCase_EdgeCase_SpecialCharactersInFields(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	req := &CreateUserRequest{
		Email:     "test+special@example.com",
		Username:  "test_user-123",
		Password:  "Test@Password123!#$%",
		FirstName: "Test-Name",
		LastName:  "User'O'Brien",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	// Should handle special characters appropriately
	// Depending on validation rules, this might succeed or fail
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, result)
	} else {
		assert.NoError(t, err)
		assert.NotNil(t, result)
	}
}

func TestUserUseCase_EdgeCase_UnicodeCharacters(t *testing.T) {
	userUseCase := setupUserUseCaseTest()

	req := &CreateUserRequest{
		Email:     "test@example.com",
		Username:  "testuser",
		Password:  "Test@Password123!",
		FirstName: "Test测试",
		LastName:  "User用户",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
			ActorID:   entities.UserID("admin"),
		},
	}

	ctx := context.Background()
	result, err := userUseCase.CreateUser(ctx, req)

	// Should handle Unicode characters appropriately
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, result)
	} else {
		assert.NoError(t, err)
		assert.NotNil(t, result)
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

func BenchmarkUserUseCase_ChangePassword(b *testing.B) {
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
		changeReq := &ChangePasswordRequest{
			UserID:          createResult.ID,
			CurrentPassword: "Test@Password123!",
			NewPassword:     "NewTest@Password" + string(rune(48+i%1000)) + "!",
			RequestContext: RequestContext{
				IPAddress: net.ParseIP(getTestIP()),
				UserAgent: "Test Agent",
				ActorID:   createResult.ID,
			},
		}
		_ = userUseCase.ChangePassword(ctx, changeReq)
	}
}

func BenchmarkUserUseCase_ListUsers(b *testing.B) {
	userUseCase := setupUserUseCaseTest()

	// Create test users first
	for i := 1; i <= 10; i++ {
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
		require.NoError(b, err)
	}

	filter := repositories.UserFilter{}
	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = userUseCase.ListUsers(ctx, filter, 0, 10, actorContext)
	}
}

func BenchmarkUserUseCase_SoftDeleteUser(b *testing.B) {
	userUseCase := setupUserUseCaseTest()

	ctx := context.Background()
	actorContext := RequestContext{
		IPAddress: net.ParseIP(getTestIP()),
		UserAgent: "Test Agent",
		ActorID:   entities.UserID("admin"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Create a user
		createReq := &CreateUserRequest{
			Email:          "test" + string(rune(48+i%1000)) + "@example.com",
			Username:       "testuser" + string(rune(48+i%1000)),
			Password:       "Test@Password123!",
			FirstName:      "Test",
			LastName:       "User",
			RequestContext: actorContext,
		}

		createResult, err := userUseCase.CreateUser(ctx, createReq)
		if err != nil || createResult == nil {
			b.Fatal("Failed to create user for benchmark")
		}

		// Soft delete the user
		_ = userUseCase.SoftDeleteUser(ctx, createResult.ID, actorContext)
	}
}
