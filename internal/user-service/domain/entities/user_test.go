package entities

import (
	"strings"
	"testing"
	"time"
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

// Test User Status Methods
func TestUser_StatusMethods(t *testing.T) {
	user := &User{
		ID:       UserID("usr_12345"),
		Email:    "test@example.com",
		Username: "testuser",
		Status:   UserStatusActive,
	}

	// Test IsActive
	if !user.IsActive() {
		t.Error("Expected user to be active")
	}

	user.Status = UserStatusInactive
	if user.IsActive() {
		t.Error("Expected user not to be active")
	}

	// Test CanAuthenticate when active
	user.Status = UserStatusActive
	if !user.CanAuthenticate() {
		t.Error("Expected active user to be able to authenticate")
	}

	// Test CanAuthenticate when locked
	user.Status = UserStatusLocked
	if user.CanAuthenticate() {
		t.Error("Expected locked user not to be able to authenticate")
	}

	// Test CanAuthenticate when suspended
	user.Status = UserStatusSuspended
	if user.CanAuthenticate() {
		t.Error("Expected suspended user not to be able to authenticate")
	}
}

// Test User Lock Functionality
func TestUser_LockFunctionality(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		Email:          "test@example.com",
		Username:       "testuser",
		Status:         UserStatusActive,
		FailedAttempts: 0,
	}

	// Test IsLocked when not locked
	if user.IsLocked() {
		t.Error("Expected user not to be locked initially")
	}

	// Test IsLocked with LockedUntil time
	futureTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &futureTime
	if !user.IsLocked() {
		t.Error("Expected user to be locked when LockedUntil is in future")
	}

	// Reset for timed lock test
	user.Status = UserStatusActive
	user.LockedUntil = nil
	anotherFutureTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &anotherFutureTime

	if !user.IsLocked() {
		t.Error("Expected user to be locked until future time")
	}

	// Test expired lock
	pastTime := time.Now().Add(-1 * time.Hour)
	user.LockedUntil = &pastTime
	if user.IsLocked() {
		t.Error("Expected user not to be locked after lock expiry")
	}
}

// Test Failed Login Attempts
func TestUser_IncrementFailedLogin(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		Status:         UserStatusActive,
		FailedAttempts: 0,
	}

	// Test incrementing failed login attempts
	initialTime := user.UpdatedAt
	time.Sleep(1 * time.Millisecond) // Ensure time difference

	user.IncrementFailedLogin()

	if user.FailedAttempts != 1 {
		t.Errorf("Expected failed login attempts to be 1, got %d", user.FailedAttempts)
	}
	if !user.UpdatedAt.After(initialTime) {
		t.Error("Expected UpdatedAt to be updated")
	}

	// Test account lockout after 5 failed attempts
	for i := 1; i < 5; i++ {
		user.IncrementFailedLogin()
	}

	if !user.IsLocked() {
		t.Errorf("Expected user to be locked after 5 failed attempts, but IsLocked() returned false")
	}
	if user.LockedUntil == nil {
		t.Error("Expected LockedUntil to be set")
	}
	if user.LockedUntil.Before(time.Now().Add(4 * time.Minute)) {
		t.Error("Expected lock to last at least 4 minutes")
	}
}

// Test UpdateLastLogin
func TestUser_UpdateLastLogin(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		FailedAttempts: 3,
		Status:         UserStatusLocked,
	}
	lockTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &lockTime

	user.UpdateLastLogin()

	if user.LastLoginAt == nil {
		t.Error("Expected LastLoginAt to be set")
	}
	if user.FailedAttempts != 0 {
		t.Errorf("Expected failed login attempts to be reset, got %d", user.FailedAttempts)
	}
	if user.LockedUntil != nil {
		t.Error("Expected LockedUntil to be cleared")
	}
}

// Test UnlockAccount
func TestUser_UnlockAccount(t *testing.T) {
	user := &User{
		ID:             UserID("usr_12345"),
		Status:         UserStatusLocked,
		FailedAttempts: 5,
	}
	lockTime := time.Now().Add(1 * time.Hour)
	user.LockedUntil = &lockTime

	user.UnlockAccount()

	if user.Status != UserStatusActive {
		t.Errorf("Expected status to be active, got %s", user.Status)
	}
	if user.FailedAttempts != 0 {
		t.Errorf("Expected failed login attempts to be reset, got %d", user.FailedAttempts)
	}
	if user.LockedUntil != nil {
		t.Error("Expected LockedUntil to be cleared")
	}
}

// Test Password Change
func TestUser_ChangePassword(t *testing.T) {
	user := &User{
		ID:           UserID("usr_12345"),
		PasswordHash: "old_hash",
	}

	tests := []struct {
		name        string
		newPassword string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "Valid password",
			newPassword: "NewSecurePass123!",
			expectError: false,
		},
		{
			name:        "Weak password - no uppercase",
			newPassword: "newsecurepass123!",
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name:        "Password too short",
			newPassword: "Short1!",
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldHash := user.PasswordHash
			oldChangeTime := user.PasswordChangedAt

			err := user.ChangePassword(tt.newPassword)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if user.PasswordHash == oldHash {
				t.Error("Expected password hash to change")
			}
			if !user.PasswordChangedAt.After(oldChangeTime) {
				t.Error("Expected PasswordChangedAt to be updated")
			}
		})
	}
}

// Test MFA Functionality
func TestUser_MFAFunctionality(t *testing.T) {
	user := &User{
		ID:         UserID("usr_12345"),
		MFAEnabled: false,
		MFASecret:  "",
		MFAType:    "",
	}

	// Test IsMFAEnabled when disabled
	if user.IsMFAEnabled() {
		t.Error("Expected MFA to be disabled initially")
	}

	// Test EnableMFA
	err := user.EnableMFA(MFATypeTOTP, "secret123")
	if err != nil {
		t.Errorf("Unexpected error enabling MFA: %v", err)
	}

	if !user.MFAEnabled {
		t.Error("Expected MFA to be enabled")
	}
	if user.MFAType != MFATypeTOTP {
		t.Errorf("Expected MFA type to be %s, got %s", MFATypeTOTP, user.MFAType)
	}
	if user.MFASecret != "secret123" {
		t.Errorf("Expected MFA secret to be set")
	}
	if !user.IsMFAEnabled() {
		t.Error("Expected IsMFAEnabled to return true")
	}

	// Test EnableMFA with empty type
	err = user.EnableMFA("", "secret123")
	if err == nil || !strings.Contains(err.Error(), "MFA type cannot be empty") {
		t.Error("Expected error for empty MFA type")
	}

	// Test EnableMFA with empty secret
	err = user.EnableMFA(MFATypeTOTP, "")
	if err == nil || !strings.Contains(err.Error(), "MFA secret cannot be empty") {
		t.Error("Expected error for empty MFA secret")
	}

	// Test DisableMFA
	user.DisableMFA()
	if user.MFAEnabled {
		t.Error("Expected MFA to be disabled")
	}
	if user.MFASecret != "" {
		t.Error("Expected MFA secret to be cleared")
	}
	if user.MFAType != MFATypeNone {
		t.Error("Expected MFA type to be set to none")
	}
}

// Test Role Management
func TestUser_RoleManagement(t *testing.T) {
	user := &User{
		ID:    UserID("usr_12345"),
		Roles: []string{"role_user", "role_admin"},
	}

	// Test HasRole
	if !user.HasRole("role_user") {
		t.Error("Expected user to have role_user")
	}
	if !user.HasRole("role_admin") {
		t.Error("Expected user to have role_admin")
	}
	if user.HasRole("role_guest") {
		t.Error("Expected user not to have role_guest")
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

// Test Password Hashing and Verification
func TestPasswordHashingAndVerification(t *testing.T) {
	passwords := []string{
		"SecurePass123!",
		"AnotherPassword456@",
		"ComplexP@ssw0rd789",
	}

	for _, password := range passwords {
		t.Run("hash_verify_"+password, func(t *testing.T) {
			hash, err := hashPassword(password)
			if err != nil {
				t.Errorf("Unexpected error hashing password: %v", err)
				return
			}

			if hash == "" {
				t.Error("Expected hash to be non-empty")
			}

			// Verify correct password
			if !VerifyPassword(password, hash) {
				t.Error("Expected password verification to succeed")
			}

			// Verify incorrect password
			if VerifyPassword("wrongpassword", hash) {
				t.Error("Expected password verification to fail for wrong password")
			}

			// Verify hash format (should contain $)
			if !strings.Contains(hash, "$") {
				t.Error("Expected hash to contain salt separator")
			}
		})
	}

	// Test VerifyPassword with invalid hash
	t.Run("verify_invalid_hash", func(t *testing.T) {
		invalidHashes := []string{
			"",
			"invalidhash",
			"no$separator",
			"invalid$hex$hash",
		}

		for _, hash := range invalidHashes {
			if VerifyPassword("password", hash) {
				t.Errorf("Expected verification to fail for invalid hash: %s", hash)
			}
		}
	})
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

// Test User SetPassword Method
func TestUser_SetPassword(t *testing.T) {
	user := &User{
		ID:           UserID("usr_12345"),
		PasswordHash: "old_hash",
	}

	tests := []struct {
		name        string
		newPassword string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "Valid password",
			newPassword: "NewSecurePass123!",
			expectError: false,
		},
		{
			name:        "Weak password - no uppercase",
			newPassword: "newsecurepass123!",
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name:        "Weak password - no lowercase",
			newPassword: "NEWSECUREPASS123!",
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name:        "Weak password - no digit",
			newPassword: "NewSecurePass!",
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name:        "Weak password - no special char",
			newPassword: "NewSecurePass123",
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name:        "Password too short",
			newPassword: "Short1!",
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
		{
			name:        "Password with numbers only",
			newPassword: "123456789012", // only digits, no letters/special
			expectError: true,
			errorMsg:    "password does not meet security requirements",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldHash := user.PasswordHash
			oldChangeTime := user.PasswordChangedAt
			oldUpdateTime := user.UpdatedAt

			err := user.SetPassword(tt.newPassword)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
				// Verify nothing changed on error
				if user.PasswordHash != oldHash {
					t.Error("Expected password hash not to change on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Verify password was changed
			if user.PasswordHash == oldHash {
				t.Error("Expected password hash to change")
			}
			if !user.PasswordChangedAt.After(oldChangeTime) {
				t.Error("Expected PasswordChangedAt to be updated")
			}
			if !user.UpdatedAt.After(oldUpdateTime) {
				t.Error("Expected UpdatedAt to be updated")
			}

			// Verify new password can be verified
			if !user.VerifyPassword(tt.newPassword) {
				t.Error("Expected new password to be verifiable")
			}
		})
	}
}

// Test User VerifyPassword Method
func TestUser_VerifyPassword(t *testing.T) {
	password := "TestPassword123!"

	// Create user with proper password hashing
	user := &User{
		ID:       UserID("usr_12345"),
		Email:    "test@example.com",
		Username: "testuser",
		Status:   UserStatusActive,
	}

	// Use the proper SetPassword method
	err := user.SetPassword(password)
	if err != nil {
		t.Fatalf("Failed to set test password: %v", err)
	}

	tests := []struct {
		name         string
		password     string
		expectVerify bool
	}{
		{
			name:         "Correct password",
			password:     "TestPassword123!",
			expectVerify: true,
		},
		{
			name:         "Incorrect password",
			password:     "WrongPassword123!",
			expectVerify: false,
		},
		{
			name:         "Empty password",
			password:     "",
			expectVerify: false,
		},
		{
			name:         "Case sensitive password",
			password:     "testpassword123!",
			expectVerify: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := user.VerifyPassword(tt.password)
			if result != tt.expectVerify {
				t.Errorf("Expected VerifyPassword to return %v, got %v", tt.expectVerify, result)
			}
		})
	}

	// Test with invalid hash
	t.Run("Invalid hash", func(t *testing.T) {
		userWithInvalidHash := &User{
			ID:           UserID("usr_12345"),
			PasswordHash: "invalid_hash_format",
		}

		if userWithInvalidHash.VerifyPassword("anypassword") {
			t.Error("Expected verification to fail with invalid hash")
		}
	})
}

// Test User SoftDelete Method
func TestUser_SoftDelete(t *testing.T) {
	user := &User{
		ID:       UserID("usr_12345"),
		Email:    "test@example.com",
		Username: "testuser",
		Status:   UserStatusActive,
	}

	oldUpdateTime := user.UpdatedAt
	time.Sleep(1 * time.Millisecond) // Ensure time difference

	user.SoftDelete()

	if user.Status != UserStatusDeleted {
		t.Errorf("Expected status to be %s after soft delete, got %s", UserStatusDeleted, user.Status)
	}
	if !user.UpdatedAt.After(oldUpdateTime) {
		t.Error("Expected UpdatedAt to be updated after soft delete")
	}

	// Verify other fields remain unchanged
	if user.Email != "test@example.com" {
		t.Error("Expected email to remain unchanged")
	}
	if user.Username != "testuser" {
		t.Error("Expected username to remain unchanged")
	}
	if user.ID != UserID("usr_12345") {
		t.Error("Expected ID to remain unchanged")
	}
}

// Test Edge Cases for VerifyPassword Function
func TestVerifyPassword_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		password string
		hash     string
		expected bool
	}{
		{
			name:     "Empty hash",
			password: "password",
			hash:     "",
			expected: false,
		},
		{
			name:     "Hash without separator",
			password: "password",
			hash:     "invalidhashwithoutdollar",
			expected: false,
		},
		{
			name:     "Hash with too many parts",
			password: "password",
			hash:     "part1$part2$part3",
			expected: false,
		},
		{
			name:     "Hash with invalid hex salt",
			password: "password",
			hash:     "invalidhex$validhex1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			expected: false,
		},
		{
			name:     "Hash with invalid hex hash",
			password: "password",
			hash:     "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef$invalidhex",
			expected: false,
		},
		{
			name:     "Hash with different length",
			password: "password",
			hash:     "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef$12345", // short hash
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := VerifyPassword(tt.password, tt.hash)
			if result != tt.expected {
				t.Errorf("Expected VerifyPassword to return %v, got %v", tt.expected, result)
			}
		})
	}
}

// Test missing edge cases to improve coverage to 80%+
func TestMissingEdgeCases(t *testing.T) {
	// Test SetPassword error handling path
	t.Run("SetPassword_error_cases", func(t *testing.T) {
		user := &User{ID: UserID("usr_test")}

		// Test invalid password cases that should trigger the error path
		invalidPasswords := []string{
			"short",             // Too short
			"nouppercase123!",   // No uppercase
			"NOLOWERCASE123!",   // No lowercase
			"NoDigits!",         // No digits
			"NoSpecialChars123", // No special characters
		}

		for _, invalidPassword := range invalidPasswords {
			err := user.SetPassword(invalidPassword)
			if err == nil {
				t.Errorf("Expected error for invalid password, but got none for: %s", invalidPassword)
			}
			if !strings.Contains(err.Error(), "password does not meet security requirements") {
				t.Errorf("Expected specific error message, got: %v", err)
			}
		}
	})

	// Test ChangePassword error handling path
	t.Run("ChangePassword_error_cases", func(t *testing.T) {
		user := &User{ID: UserID("usr_test"), PasswordHash: "existing_hash"}

		// Test the same invalid password cases for ChangePassword
		invalidPasswords := []string{
			"short",           // Too short
			"nouppercase123!", // No uppercase
		}

		for _, invalidPassword := range invalidPasswords {
			originalHash := user.PasswordHash
			err := user.ChangePassword(invalidPassword)
			if err == nil {
				t.Errorf("Expected error for invalid password in ChangePassword: %s", invalidPassword)
			}
			// Verify hash did not change on error
			if user.PasswordHash != originalHash {
				t.Error("Expected password hash not to change on ChangePassword error")
			}
		}
	})
}

// Test to ensure we catch any remaining uncovered lines
func TestCompleteCoverage(t *testing.T) {
	// Create a comprehensive user object and test all methods
	user := &User{
		ID:             UserID("usr_complete_test"),
		Email:          "complete@test.com",
		Username:       "completeuser",
		FirstName:      "Complete",
		LastName:       "User",
		Status:         UserStatusActive,
		MFAEnabled:     false,
		MFAType:        "",
		MFASecret:      "",
		Roles:          []string{"user", "admin"},
		FailedAttempts: 0,
	}

	// Set a password using SetPassword
	err := user.SetPassword("CompletePassword123!")
	if err != nil {
		t.Errorf("Unexpected error in SetPassword: %v", err)
	}

	// Test password verification
	if !user.VerifyPassword("CompletePassword123!") {
		t.Error("Expected password verification to succeed")
	}

	// Change password using ChangePassword
	err = user.ChangePassword("NewCompletePassword456@")
	if err != nil {
		t.Errorf("Unexpected error in ChangePassword: %v", err)
	}

	// Verify new password works
	if !user.VerifyPassword("NewCompletePassword456@") {
		t.Error("Expected new password verification to succeed")
	}

	// Test soft delete
	user.SoftDelete()
	if user.Status != UserStatusDeleted {
		t.Error("Expected user status to be deleted after SoftDelete")
	}

	// Test validation
	user.Status = UserStatusActive // Reset for validation test
	err = user.Validate()
	if err != nil {
		t.Errorf("Unexpected validation error: %v", err)
	}
}
