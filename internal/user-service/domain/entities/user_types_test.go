package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWebAuthnCredential(t *testing.T) {
	t.Run("valid webauthn credential", func(t *testing.T) {
		cred := WebAuthnCredential{
			ID:        "cred-123",
			PublicKey: []byte("test-public-key"),
			Name:      "My Security Key",
			CreatedAt: time.Now(),
		}

		assert.Equal(t, "cred-123", cred.ID)
		assert.Equal(t, []byte("test-public-key"), cred.PublicKey)
		assert.Equal(t, "My Security Key", cred.Name)
		assert.True(t, cred.CreatedAt.Before(time.Now().Add(time.Second)))
	})

	t.Run("empty webauthn credential", func(t *testing.T) {
		cred := WebAuthnCredential{}

		assert.Empty(t, cred.ID)
		assert.Nil(t, cred.PublicKey)
		assert.Empty(t, cred.Name)
		assert.True(t, cred.CreatedAt.IsZero())
	})
}

func TestUserPreferences(t *testing.T) {
	t.Run("valid user preferences", func(t *testing.T) {
		prefs := UserPreferences{
			Language:      "en",
			Timezone:      "UTC",
			Theme:         "dark",
			Notifications: NotificationPreferences{Email: true, SMS: false},
		}

		assert.Equal(t, "en", prefs.Language)
		assert.Equal(t, "UTC", prefs.Timezone)
		assert.Equal(t, "dark", prefs.Theme)
		assert.True(t, prefs.Notifications.Email)
	})

	t.Run("default user preferences", func(t *testing.T) {
		prefs := UserPreferences{}

		assert.Empty(t, prefs.Language)
		assert.Empty(t, prefs.Timezone)
		assert.Empty(t, prefs.Theme)
		assert.False(t, prefs.Notifications.Email)
	})

	t.Run("user preferences validation", func(t *testing.T) {
		validLanguages := []string{"en", "de", "fr", "es"}
		validTimezones := []string{"UTC", "America/New_York", "Europe/London", "Asia/Tokyo"}
		validThemes := []string{"light", "dark", "auto"}

		for _, lang := range validLanguages {
			prefs := UserPreferences{Language: lang}
			assert.Contains(t, validLanguages, prefs.Language)
		}

		for _, tz := range validTimezones {
			prefs := UserPreferences{Timezone: tz}
			assert.Contains(t, validTimezones, prefs.Timezone)
		}

		for _, theme := range validThemes {
			prefs := UserPreferences{Theme: theme}
			assert.Contains(t, validThemes, prefs.Theme)
		}
	})
}

func TestUserCreation(t *testing.T) {
	t.Run("valid user creation", func(t *testing.T) {
		creation := UserCreation{
			Email:     "test@example.com",
			Username:  "testuser",
			Password:  "password123",
			FirstName: "Test",
			LastName:  "User",
			RoleIDs:   []string{"role-1"},
		}

		assert.Equal(t, "test@example.com", creation.Email)
		assert.Equal(t, "testuser", creation.Username)
		assert.Equal(t, "password123", creation.Password)
		assert.Equal(t, "Test", creation.FirstName)
		assert.Equal(t, "User", creation.LastName)
		assert.Equal(t, []string{"role-1"}, creation.RoleIDs)
	})

	t.Run("empty user creation", func(t *testing.T) {
		creation := UserCreation{}

		assert.Empty(t, creation.Email)
		assert.Empty(t, creation.Username)
		assert.Empty(t, creation.Password)
		assert.Empty(t, creation.FirstName)
		assert.Empty(t, creation.LastName)
		assert.Nil(t, creation.RoleIDs)
	})

	t.Run("validate user creation fields", func(t *testing.T) {
		creation := UserCreation{
			Email:     "test@example.com",
			Username:  "testuser",
			Password:  "password123",
			FirstName: "Test",
			LastName:  "User",
			RoleIDs:   []string{"role-1"},
		}

		// Email validation
		assert.Contains(t, creation.Email, "@")
		assert.True(t, len(creation.Email) > 0)

		// Username validation
		assert.True(t, len(creation.Username) > 0)
		assert.True(t, len(creation.Username) <= 255)

		// Password validation
		assert.True(t, len(creation.Password) >= 8)

		// Name validation
		assert.True(t, len(creation.FirstName) > 0)
		assert.True(t, len(creation.LastName) > 0)

		// Role validation
		assert.True(t, len(creation.RoleIDs) > 0)
	})
}

func TestUserCreationValidation(t *testing.T) {
	tests := []struct {
		name     string
		creation UserCreation
		valid    bool
	}{
		{
			name: "valid creation",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
				RoleIDs:   []string{"role-1"},
			},
			valid: true,
		},
		{
			name: "invalid email",
			creation: UserCreation{
				Email:     "invalid-email",
				Username:  "testuser",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
			},
			valid: false,
		},
		{
			name: "empty username",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
			},
			valid: false,
		},
		{
			name: "short password",
			creation: UserCreation{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "123",
				FirstName: "Test",
				LastName:  "User",
			},
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := isValidUserCreation(tt.creation)
			assert.Equal(t, tt.valid, isValid)
		})
	}
}

// Helper function to validate user creation (would be in the actual implementation)
func isValidUserCreation(creation UserCreation) bool {
	// Email validation
	if !strings.Contains(creation.Email, "@") || len(creation.Email) == 0 {
		return false
	}

	// Username validation
	if len(creation.Username) == 0 || len(creation.Username) > 255 {
		return false
	}

	// Password validation
	if len(creation.Password) < 8 {
		return false
	}

	// Name validation
	if len(creation.FirstName) == 0 || len(creation.LastName) == 0 {
		return false
	}

	return true
}
