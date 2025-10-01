package entities

import (
	"strings"
	"testing"
)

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
