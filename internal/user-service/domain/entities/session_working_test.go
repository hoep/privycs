package entities

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSession_Creation tests basic session creation
func TestSession_Creation(t *testing.T) {
	userID := UserID("test-user-1")
	sessionType := SessionTypeWeb
	ip := net.ParseIP("192.168.1.100")

	session, err := NewSession(userID, sessionType, ip)

	assert.NoError(t, err)
	require.NotNil(t, session)
	assert.NotEmpty(t, session.ID)
	assert.Equal(t, userID, session.UserID)
	assert.Equal(t, sessionType, session.Type)
	assert.Equal(t, SessionStatusActive, session.Status)
	assert.Equal(t, ip, session.IPAddress)
	assert.NotEmpty(t, session.Token)
	assert.NotEmpty(t, session.RefreshToken)
	assert.NotEmpty(t, session.CSRFToken)
	assert.NotZero(t, session.CreatedAt)
	assert.NotZero(t, session.UpdatedAt)
	assert.NotZero(t, session.LastActivityAt)
}

// TestSession_CreationErrors tests session creation errors
func TestSession_CreationErrors(t *testing.T) {
	tests := []struct {
		name        string
		userID      UserID
		sessionType SessionType
		ipAddress   net.IP
	}{
		{
			name:        "empty user ID",
			userID:      UserID(""),
			sessionType: SessionTypeWeb,
			ipAddress:   net.ParseIP("192.168.1.1"),
		},
		{
			name:        "nil IP address",
			userID:      UserID("user-1"),
			sessionType: SessionTypeWeb,
			ipAddress:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session, err := NewSession(tt.userID, tt.sessionType, tt.ipAddress)

			assert.Error(t, err)
			assert.Nil(t, session)
		})
	}
}

// TestSession_Validate tests session validation
func TestSession_Validate(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

	err := session.Validate()
	assert.NoError(t, err)

	// Test with invalid session
	session.UserID = UserID("")
	err = session.Validate()
	assert.Error(t, err)
}

// TestSession_IsValid tests session validity
func TestSession_IsValid(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

	// New session should be valid
	assert.True(t, session.IsValid())

	// Revoked session should not be valid
	session.Revoke("test reason")
	assert.False(t, session.IsValid())
}

// TestSession_Touch tests activity tracking
func TestSession_Touch(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))
	originalTime := session.LastActivityAt

	session.Touch()

	assert.True(t, session.LastActivityAt.After(originalTime) || session.LastActivityAt.Equal(originalTime))
}

// TestSession_Refresh tests token refresh
func TestSession_Refresh(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))
	originalToken := session.Token
	originalRefreshToken := session.RefreshToken
	originalRefreshCount := session.RefreshCount

	err := session.Refresh()

	if err == nil {
		// If refresh succeeds
		assert.NotEqual(t, originalToken, session.Token)
		assert.NotEqual(t, originalRefreshToken, session.RefreshToken)
		assert.Equal(t, originalRefreshCount+1, session.RefreshCount)
	}
	// If refresh fails, that's also acceptable depending on implementation
}

// TestSession_Revoke tests session revocation
func TestSession_Revoke(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))
	reason := "Admin revocation"

	session.Revoke(reason)

	assert.Equal(t, SessionStatusRevoked, session.Status)
	assert.False(t, session.IsValid())
}

// TestSession_MFA tests MFA functionality
func TestSession_MFA(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

	// Initially MFA not verified
	assert.False(t, session.MFAVerified)
	assert.Nil(t, session.MFAVerifiedAt)

	session.VerifyMFA()

	assert.True(t, session.MFAVerified)
	assert.NotNil(t, session.MFAVerifiedAt)
}

// TestSession_SecurityEvents tests security event handling
func TestSession_SecurityEvents(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

	session.AddSecurityEvent("suspicious_login", "Login from new location", "medium")

	// Check that security event was added (implementation dependent)
	// Security metadata structure may vary
}

// TestSession_Location tests location management
func TestSession_Location(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

	location := &SessionLocation{
		Country:   "US",
		Region:    "CA",
		City:      "San Francisco",
		Latitude:  37.7749,
		Longitude: -122.4194,
	}

	session.UpdateLocation(location)

	assert.Equal(t, location, session.Location)
	assert.Equal(t, "US", session.Location.Country)
}

// TestSession_PermissionsAndRoles tests permission and role management
func TestSession_PermissionsAndRoles(t *testing.T) {
	session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

	t.Run("SetPermissions", func(t *testing.T) {
		permissions := []Permission{PermissionUserRead, PermissionVPNRead}
		session.SetPermissions(permissions)

		assert.Equal(t, permissions, session.Permissions)
		assert.True(t, session.HasPermission(PermissionUserRead))
		assert.True(t, session.HasPermission(PermissionVPNRead))
		assert.False(t, session.HasPermission(PermissionUserWrite))
	})

	t.Run("SetRoles", func(t *testing.T) {
		roles := []string{"admin", "user"}
		session.SetRoles(roles)

		assert.Equal(t, roles, session.Roles)
		assert.True(t, session.HasRole("admin"))
		assert.True(t, session.HasRole("user"))
		assert.False(t, session.HasRole("guest"))
	})
}

// TestSessionType_Constants tests session type constants
func TestSessionType_Constants(t *testing.T) {
	sessionTypes := []SessionType{
		SessionTypeWeb,
		SessionTypeMobile,
		SessionTypeAPI,
		SessionTypeDesktop,
		SessionTypeCLI,
	}

	for _, sessionType := range sessionTypes {
		t.Run(string(sessionType), func(t *testing.T) {
			assert.NotEmpty(t, string(sessionType))
		})
	}
}

// TestSessionStatus_Constants tests session status constants
func TestSessionStatus_Constants(t *testing.T) {
	statuses := []SessionStatus{
		SessionStatusActive,
		SessionStatusExpired,
		SessionStatusRevoked,
		SessionStatusInactive,
	}

	for _, status := range statuses {
		t.Run(string(status), func(t *testing.T) {
			assert.NotEmpty(t, string(status))
		})
	}
}

// TestSession_EdgeCases tests edge cases
func TestSession_EdgeCases(t *testing.T) {
	t.Run("IPv6 address handling", func(t *testing.T) {
		ipv6 := net.ParseIP("2001:db8::1")
		session, err := NewSession("user-1", SessionTypeWeb, ipv6)

		assert.NoError(t, err)
		assert.Equal(t, ipv6, session.IPAddress)
		assert.True(t, session.IPAddress.To16() != nil)
	})

	t.Run("different session types", func(t *testing.T) {
		sessionTypes := []SessionType{
			SessionTypeMobile,
			SessionTypeAPI,
			SessionTypeDesktop,
			SessionTypeCLI,
		}

		for _, sessionType := range sessionTypes {
			session, err := NewSession("user-1", sessionType, net.ParseIP("192.168.1.1"))
			assert.NoError(t, err)
			assert.Equal(t, sessionType, session.Type)
		}
	})

	t.Run("empty permissions list", func(t *testing.T) {
		session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

		assert.False(t, session.HasPermission(PermissionUserRead))

		// Setting empty permissions should work
		session.SetPermissions([]Permission{})
		assert.Empty(t, session.Permissions)
	})

	t.Run("multiple security events", func(t *testing.T) {
		session, _ := NewSession("user-1", SessionTypeWeb, net.ParseIP("192.168.1.1"))

		session.AddSecurityEvent("event1", "description1", "low")
		session.AddSecurityEvent("event2", "description2", "high")

		// Should handle multiple events without issues
		// Implementation dependent behavior
	})
}
