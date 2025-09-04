package use_cases

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// Test helper functions for user use case
func createTestUserCreationRequest() *CreateUserRequest {
	return &CreateUserRequest{
		Email:          "test@example.com",
		Username:       "testuser",
		Password:       "securepassword123",
		FirstName:      "Test",
		LastName:       "User",
		Roles:          []string{"user"},
		RequestContext: createTestRequestContext(),
	}
}

func createTestUpdateUserRequest(userID entities.UserID) *UpdateUserRequest {
	firstName := "Updated"
	lastName := "User"
	displayName := "Updated User"

	return &UpdateUserRequest{
		UserID:         userID,
		FirstName:      &firstName,
		LastName:       &lastName,
		DisplayName:    &displayName,
		RequestContext: createTestRequestContext(),
	}
}

func createTestChangePasswordRequest(userID entities.UserID) *ChangePasswordRequest {
	return &ChangePasswordRequest{
		UserID:          userID,
		CurrentPassword: "testpassword123",
		NewPassword:     "newsecurepassword456",
		RequestContext:  createTestRequestContext(),
	}
}

func setupUserUseCase() (*UserUseCase, *MockUserRepository, *MockRoleRepository, *MockSessionRepository, *MockAuditLogRepository, *MockCacheRepository, *MockTransactionManager, *MockEventPublisher, *MockValidator) {
	userRepo := NewMockUserRepository()
	roleRepo := NewMockRoleRepository()
	sessionRepo := NewMockSessionRepository()
	auditRepo := NewMockAuditLogRepository()
	cacheRepo := NewMockCacheRepository()
	txMgr := NewMockTransactionManager()
	eventPub := &MockEventPublisher{}
	validator := &MockValidator{}

	userUseCase := NewUserUseCase(
		userRepo,
		roleRepo,
		sessionRepo,
		auditRepo,
		cacheRepo,
		txMgr,
		eventPub,
		validator,
	)

	return userUseCase, userRepo, roleRepo, sessionRepo, auditRepo, cacheRepo, txMgr, eventPub, validator
}

// Test CreateUser method
func TestUserUseCase_CreateUser(t *testing.T) {
	tests := []struct {
		name           string
		request        *CreateUserRequest
		setupMocks     func(*MockValidator)
		expectedError  string
		expectedEvents int
	}{
		{
			name:           "successful_user_creation",
			request:        createTestUserCreationRequest(),
			setupMocks:     func(validator *MockValidator) {},
			expectedError:  "",
			expectedEvents: 1,
		},
		{
			name:    "user_creation_validation_failure",
			request: createTestUserCreationRequest(),
			setupMocks: func(validator *MockValidator) {
				validator.shouldFail = true
			},
			expectedError:  "validation failed",
			expectedEvents: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userUseCase, _, _, _, _, _, _, eventPub, validator := setupUserUseCase()

			// Setup mocks
			if tt.setupMocks != nil {
				tt.setupMocks(validator)
			}

			// Execute create user
			result, err := userUseCase.CreateUser(context.Background(), tt.request)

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
					return
				}

				// Verify user response
				if result.Email != tt.request.Email {
					t.Errorf("Expected email %s, got %s", tt.request.Email, result.Email)
				}
				if result.Username != tt.request.Username {
					t.Errorf("Expected username %s, got %s", tt.request.Username, result.Username)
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

// Test GetUser method
func TestUserUseCase_GetUser(t *testing.T) {
	userUseCase, userRepo, _, _, _, _, _, _, _ := setupUserUseCase()

	// Setup test data
	user := createTestUser()
	user.ID = entities.UserID("user123")
	userRepo.AddUser(user)

	result, err := userUseCase.GetUser(context.Background(), entities.UserID("user123"), createTestRequestContext())

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Error("Expected result, got nil")
	} else {
		if result.ID != entities.UserID("user123") {
			t.Errorf("Expected user ID user123, got %s", result.ID)
		}
	}
}

// Test UpdateUser method
func TestUserUseCase_UpdateUser(t *testing.T) {
	userUseCase, userRepo, _, _, _, _, _, eventPub, _ := setupUserUseCase()

	// Setup test data
	user := createTestUser()
	user.ID = entities.UserID("user123")
	userRepo.AddUser(user)

	req := createTestUpdateUserRequest(entities.UserID("user123"))

	result, err := userUseCase.UpdateUser(context.Background(), req)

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

// Test ChangePassword method
func TestUserUseCase_ChangePassword(t *testing.T) {
	userUseCase, userRepo, _, sessionRepo, _, _, _, eventPub, _ := setupUserUseCase()

	// Setup test data
	user := createTestUser()
	user.ID = entities.UserID("user123")
	userRepo.AddUser(user)

	req := createTestChangePasswordRequest(entities.UserID("user123"))

	err := userUseCase.ChangePassword(context.Background(), req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify sessions were revoked
	if sessionRepo.GetCallCount("RevokeAllByUser") == 0 {
		t.Error("Expected sessions to be revoked after password change")
	}

	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test SoftDeleteUser method
func TestUserUseCase_SoftDeleteUser(t *testing.T) {
	userUseCase, userRepo, _, sessionRepo, _, _, _, eventPub, _ := setupUserUseCase()

	// Setup test data
	user := createTestUser()
	user.ID = entities.UserID("user123")
	userRepo.AddUser(user)

	err := userUseCase.SoftDeleteUser(context.Background(), entities.UserID("user123"), createTestRequestContext())

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify sessions were revoked
	if sessionRepo.GetCallCount("RevokeAllByUser") == 0 {
		t.Error("Expected sessions to be revoked after user deletion")
	}

	if len(eventPub.GetPublishedEvents()) == 0 {
		t.Error("Expected at least one event to be published")
	}
}

// Test ListUsers method
func TestUserUseCase_ListUsers(t *testing.T) {
	userUseCase, userRepo, _, _, _, _, _, _, _ := setupUserUseCase()

	// Setup test data
	for i := 0; i < 3; i++ {
		user := createTestUser()
		user.ID = entities.UserID("user" + string(rune(i+48)))
		user.Email = "user" + string(rune(i+48)) + "@example.com"
		user.Username = "user" + string(rune(i+48))
		userRepo.AddUser(user)
	}

	result, total, err := userUseCase.ListUsers(context.Background(), repositories.UserFilter{}, 0, 10, createTestRequestContext())

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(result) != 3 {
		t.Errorf("Expected 3 users, got %d", len(result))
	}
	if total != 3 {
		t.Errorf("Expected total 3, got %d", total)
	}
}

// Test helper methods
func TestUserUseCase_HelperMethods(t *testing.T) {
	userUseCase, _, _, _, _, _, _, _, _ := setupUserUseCase()

	t.Run("to_user_response", func(t *testing.T) {
		user := createTestUser()
		user.ID = entities.UserID("test_id")

		response := userUseCase.toUserResponse(user)

		if response.ID != user.ID {
			t.Errorf("Expected ID %s, got %s", user.ID, response.ID)
		}
		if response.Email != user.Email {
			t.Errorf("Expected email %s, got %s", user.Email, response.Email)
		}
	})

	t.Run("to_user_response_with_nil_preferences", func(t *testing.T) {
		user := createTestUser()
		user.Preferences = nil

		response := userUseCase.toUserResponse(user)

		// Should handle nil preferences gracefully
		if response == nil {
			t.Error("Expected response, got nil")
		}
	})

	t.Run("user_to_map", func(t *testing.T) {
		user := createTestUser()
		userMap := userUseCase.userToMap(user)

		if userMap["first_name"] != user.FirstName {
			t.Errorf("Expected first_name %s, got %s", user.FirstName, userMap["first_name"])
		}
		if userMap["last_name"] != user.LastName {
			t.Errorf("Expected last_name %s, got %s", user.LastName, userMap["last_name"])
		}
	})
}
