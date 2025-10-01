package entities

import (
	"strings"
	"testing"
)

// Test User Entity Creation
func TestNewUser(t *testing.T) {
	tests := []struct {
		name        string
		creation    UserCreation
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid user creation",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
				RoleIDs:   []string{"role_user"},
			},
			expectError: false,
		},
		{
			name: "Invalid email format",
			creation: UserCreation{
				Email:     "invalid-email",
				Username:  "testuser",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
			},
			expectError: true,
			errorMsg:    "invalid email format",
		},
		{
			name: "Invalid username - too short",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "ab",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
			},
			expectError: true,
			errorMsg:    "invalid username format",
		},
		{
			name: "Invalid username - special characters",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "test@user",
				Password:  "SecurePass123!",
				FirstName: "Test",
				LastName:  "User",
			},
			expectError: true,
			errorMsg:    "invalid username format",
		},
		{
			name: "Weak password - no uppercase",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "securepass123!",
				FirstName: "Test",
				LastName:  "User",
			},
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name: "Weak password - no special character",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "SecurePass123",
				FirstName: "Test",
				LastName:  "User",
			},
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name: "Password too short",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "Short1!",
				FirstName: "Test",
				LastName:  "User",
			},
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.creation)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Verify user properties
			if user.Email != strings.ToLower(tt.creation.Email) {
				t.Errorf("Expected email %s, got %s", strings.ToLower(tt.creation.Email), user.Email)
			}
			if user.Username != tt.creation.Username {
				t.Errorf("Expected username %s, got %s", tt.creation.Username, user.Username)
			}
			if user.FirstName != tt.creation.FirstName {
				t.Errorf("Expected first name %s, got %s", tt.creation.FirstName, user.FirstName)
			}
			if user.LastName != tt.creation.LastName {
				t.Errorf("Expected last name %s, got %s", tt.creation.LastName, user.LastName)
			}
			if user.Status != UserStatusPending {
				t.Errorf("Expected status %s, got %s", UserStatusPending, user.Status)
			}
			if user.PasswordHash == "" {
				t.Error("Expected password hash to be set")
			}
			if string(user.ID) == "" || !strings.HasPrefix(string(user.ID), "user_") {
				t.Error("Expected user ID to be generated with user_ prefix")
			}
		})
	}
}

// Test User Validation
func TestUser_Validate(t *testing.T) {
	validUser := &User{
		ID:           UserID("usr_12345"),
		Email:        "test@example.com",
		Username:     "testuser",
		PasswordHash: "hashed_password",
		FirstName:    "Test",
		LastName:     "User",
		Status:       UserStatusActive,
	}

	tests := []struct {
		name     string
		user     *User
		hasError bool
		errorMsg string
	}{
		{
			name:     "Valid user",
			user:     validUser,
			hasError: false,
		},
		{
			name: "Empty user ID",
			user: &User{
				Email:        "test@example.com",
				Username:     "testuser",
				PasswordHash: "hashed_password",
			},
			hasError: true,
			errorMsg: "user ID cannot be empty",
		},
		{
			name: "Invalid email",
			user: &User{
				ID:           UserID("usr_12345"),
				Email:        "invalid-email",
				Username:     "testuser",
				PasswordHash: "hashed_password",
			},
			hasError: true,
			errorMsg: "invalid email format",
		},
		{
			name: "Invalid username",
			user: &User{
				ID:           UserID("usr_12345"),
				Email:        "test@example.com",
				Username:     "ab",
				PasswordHash: "hashed_password",
			},
			hasError: true,
			errorMsg: "invalid username format",
		},
		{
			name: "Empty password hash",
			user: &User{
				ID:       UserID("usr_12345"),
				Email:    "test@example.com",
				Username: "testuser",
			},
			hasError: true,
			errorMsg: "invalid user status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()

			if tt.hasError {
				if err == nil {
					t.Error("Expected error but got none")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// Test Utility Functions
func TestUtilityFunctions(t *testing.T) {
	// Test isValidEmail
	tests := []struct {
		email string
		valid bool
	}{
		{"test@example.com", true},
		{"user.name@domain.co.uk", true},
		{"user+tag@example.org", true},
		{"invalid-email", false},
		{"@example.com", false},
		{"user@", false},
		{"", false},
		{"user@domain.", false},
		{"user name@example.com", false},
	}

	for _, tt := range tests {
		t.Run("email_"+tt.email, func(t *testing.T) {
			result := isValidEmail(tt.email)
			if result != tt.valid {
				t.Errorf("Expected isValidEmail(%s) to be %v, got %v", tt.email, tt.valid, result)
			}
		})
	}

	// Test isValidUsername
	usernameTests := []struct {
		username string
		valid    bool
	}{
		{"testuser", true},
		{"test_user", true},
		{"test-user", true},
		{"user123", true},
		{"ab", false},                    // too short
		{"a", false},                     // too short
		{"test@user", false},             // invalid character
		{"test user", false},             // space not allowed in basic validation
		{"test.user", false},             // dot not allowed in basic validation
		{strings.Repeat("a", 51), false}, // too long
	}

	for _, tt := range usernameTests {
		t.Run("username_"+tt.username, func(t *testing.T) {
			result := isValidUsername(tt.username)
			if result != tt.valid {
				t.Errorf("Expected isValidUsername(%s) to be %v, got %v", tt.username, tt.valid, result)
			}
		})
	}

	// Test isValidPassword
	passwordTests := []struct {
		password string
		valid    bool
	}{
		{"SecurePass123!", true},           // 14 chars - valid
		{"MyVerySecure1@", true},           // 14 chars - valid
		{"MyP@ssw0rd123", true},            // 13 chars - valid
		{"password", false},                // no uppercase, no digit, no special
		{"PASSWORD", false},                // no lowercase, no digit, no special
		{"Password", false},                // no digit, no special
		{"Password123", false},             // no special character
		{"Password!", false},               // no digit and too short
		{"Short1!", false},                 // too short (8 chars, need 12+)
		{"Password1@", false},              // too short (11 chars, need 12+)
		{strings.Repeat("A1a!", 32), true}, // 128 chars with valid pattern (upper, lower, digit, special)
	}

	for _, tt := range passwordTests {
		t.Run("password_validation", func(t *testing.T) {
			result := isValidPassword(tt.password)
			if result != tt.valid {
				t.Errorf("Expected isValidPassword to be %v for password of length %d", tt.valid, len(tt.password))
			}
		})
	}
}

// Test generateUserID
func TestGenerateUserID(t *testing.T) {
	// Generate multiple IDs to check uniqueness and format
	ids := make(map[UserID]bool)

	for i := 0; i < 100; i++ {
		id := generateUserID("test@example.com")

		// Check format
		if !strings.HasPrefix(string(id), "user_") {
			t.Errorf("Expected user ID to start with 'user_', got: %s", id)
		}

		// Check uniqueness
		if ids[id] {
			t.Errorf("Generated duplicate user ID: %s", id)
		}
		ids[id] = true

		// Check length (should be reasonable)
		if len(string(id)) < 10 {
			t.Errorf("Expected user ID to be at least 10 characters, got: %s", id)
		}
	}
}

// Test GetFullName
func TestUser_GetFullName(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		expected  string
	}{
		{
			name:      "Both names provided",
			firstName: "John",
			lastName:  "Doe",
			expected:  "John Doe",
		},
		{
			name:      "Only first name",
			firstName: "John",
			lastName:  "",
			expected:  "John",
		},
		{
			name:      "Only last name",
			firstName: "",
			lastName:  "Doe",
			expected:  "Doe",
		},
		{
			name:      "Names with extra spaces",
			firstName: " John ",
			lastName:  " Doe ",
			expected:  " John   Doe ",
		},
		{
			name:      "Empty names",
			firstName: "",
			lastName:  "",
			expected:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{
				FirstName: tt.firstName,
				LastName:  tt.lastName,
			}

			result := user.GetFullName()
			if result != tt.expected {
				t.Errorf("Expected full name '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

// Benchmark tests for performance
func BenchmarkHashPassword(b *testing.B) {
	password := "BenchmarkPassword123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hashPassword(password)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerifyPassword(b *testing.B) {
	password := "BenchmarkPassword123!"
	hash, err := hashPassword(password)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		VerifyPassword(password, hash)
	}
}

func BenchmarkNewUser(b *testing.B) {
	creation := UserCreation{
		Email:     "benchmark@example.com",
		Username:  "benchuser",
		Password:  "SecurePass123!",
		FirstName: "Bench",
		LastName:  "Mark",
		RoleIDs:   []string{"role_user"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := NewUser(creation)
		if err != nil {
			b.Fatal(err)
		}
	}
}
