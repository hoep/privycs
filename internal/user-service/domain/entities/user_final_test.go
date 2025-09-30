package entities

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUser_NewUserBasicFinal tests basic user creation
func TestUser_NewUserBasicFinal(t *testing.T) {
	email := "test@example.com"
	username := "testuser"

	user, err := NewUserBasic(email, username)

	assert.NoError(t, err)
	require.NotNil(t, user)
	assert.NotEmpty(t, user.ID)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, username, user.Username)
	assert.Equal(t, UserStatusPending, user.Status)
	assert.False(t, user.EmailVerified)
	assert.False(t, user.MFAEnabled)
	assert.NotZero(t, user.CreatedAt)
	assert.NotZero(t, user.UpdatedAt)
}

// TestUser_NewUserBasicErrorsFinal tests user creation errors
func TestUser_NewUserBasicErrorsFinal(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		username string
	}{
		{
			name:     "empty email",
			email:    "",
			username: "testuser",
		},
		{
			name:     "empty username",
			email:    "test@example.com",
			username: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUserBasic(tt.email, tt.username)

			assert.Error(t, err)
			assert.Nil(t, user)
		})
	}
}

// TestUser_NewUserWithCreationFinal tests user creation with UserCreation struct
func TestUser_NewUserWithCreationFinal(t *testing.T) {
	creation := UserCreation{
		Email:     "test@example.com",
		Username:  "testuser",
		FirstName: "Test",
		LastName:  "User",
		Password:  "SecureP@ssw0rd123!",
	}

	user, err := NewUser(creation)

	assert.NoError(t, err)
	require.NotNil(t, user)
	assert.NotEmpty(t, user.ID)
	assert.Equal(t, creation.Email, user.Email)
	assert.Equal(t, creation.Username, user.Username)
	assert.Equal(t, UserStatusPending, user.Status)
}

// TestUser_ValidateFinal tests user validation
func TestUser_ValidateFinal(t *testing.T) {
	user, _ := NewUserBasic("test@example.com", "testuser")

	err := user.Validate()
	assert.NoError(t, err)
}

// TestUser_IsLockedFinal tests user lock status
func TestUser_IsLockedFinal(t *testing.T) {
	user, _ := NewUserBasic("test@example.com", "testuser")

	// Initially should not be locked
	assert.False(t, user.IsLocked())
}

// TestUser_RecordFailedAttemptFinal tests failed attempt recording
func TestUser_RecordFailedAttemptFinal(t *testing.T) {
	user, _ := NewUserBasic("test@example.com", "testuser")
	originalAttempts := user.FailedAttempts

	user.RecordFailedAttempt()

	assert.Equal(t, originalAttempts+1, user.FailedAttempts)
}

// TestUser_ClearFailedAttemptsFinal tests clearing failed attempts via login
func TestUser_ClearFailedAttemptsFinal(t *testing.T) {
	user, _ := NewUserBasic("test@example.com", "testuser")
	user.RecordFailedAttempt()
	user.RecordFailedAttempt()

	// UpdateLastLogin clears failed attempts
	user.UpdateLastLogin()

	assert.Equal(t, 0, user.FailedAttempts)
}

// TestUser_UpdateLastLoginFinal tests last login update
func TestUser_UpdateLastLoginFinal(t *testing.T) {
	user, _ := NewUserBasic("test@example.com", "testuser")

	user.UpdateLastLogin()

	assert.NotNil(t, user.LastLoginAt)
}

// TestUserStatus_ConstantsFinal tests UserStatus constants
func TestUserStatus_ConstantsFinal(t *testing.T) {
	validStatuses := []UserStatus{
		UserStatusActive,
		UserStatusInactive,
		UserStatusSuspended,
		UserStatusLocked,
		UserStatusDeleted,
		UserStatusPending,
	}

	for _, status := range validStatuses {
		t.Run(string(status), func(t *testing.T) {
			assert.NotEmpty(t, string(status))
		})
	}
}

// TestMFAType_ConstantsFinal tests MFAType constants
func TestMFAType_ConstantsFinal(t *testing.T) {
	validTypes := []MFAType{
		MFATypeNone,
		MFATypeTOTP,
		MFATypeWebAuthn,
		MFATypeSMS,
		MFATypeEmail,
	}

	for _, mfaType := range validTypes {
		t.Run(string(mfaType), func(t *testing.T) {
			assert.NotEmpty(t, string(mfaType))
		})
	}
}

// TestUser_EdgeCasesFinal tests basic edge cases
func TestUser_EdgeCasesFinal(t *testing.T) {
	t.Run("invalid email format", func(t *testing.T) {
		user, err := NewUserBasic("invalid-email", "testuser")

		assert.Error(t, err)
		assert.Nil(t, user)
	})

	t.Run("multiple failed attempts", func(t *testing.T) {
		user, _ := NewUserBasic("test@example.com", "testuser")

		for i := 0; i < 3; i++ {
			user.RecordFailedAttempt()
		}

		assert.Equal(t, 3, user.FailedAttempts)
	})

	t.Run("user with roles", func(t *testing.T) {
		user, _ := NewUserBasic("test@example.com", "testuser")
		user.Roles = []string{"admin", "user"}

		assert.Contains(t, user.Roles, "admin")
		assert.Contains(t, user.Roles, "user")
		assert.Len(t, user.Roles, 2)
	})

	t.Run("user with permissions", func(t *testing.T) {
		user, _ := NewUserBasic("test@example.com", "testuser")
		user.Permissions = []string{"read", "write"}

		assert.Contains(t, user.Permissions, "read")
		assert.Contains(t, user.Permissions, "write")
		assert.Len(t, user.Permissions, 2)
	})

	t.Run("user with metadata", func(t *testing.T) {
		user, _ := NewUserBasic("test@example.com", "testuser")
		user.Metadata = map[string]interface{}{
			"department": "IT",
			"level":      5,
		}

		assert.Equal(t, "IT", user.Metadata["department"])
		assert.Equal(t, 5, user.Metadata["level"])
	})
}
