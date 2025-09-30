package entities

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAuditLog_Creation tests basic audit log creation
func TestAuditLog_Creation(t *testing.T) {
	userID := UserID("test-user-1")
	actorID := UserID("admin-user")
	action := AuditActionUserCreated
	resource := "users/test-user-1"

	auditLog, err := NewAuditLog(action, resource, userID, actorID)

	assert.NoError(t, err)
	require.NotNil(t, auditLog)
	assert.NotEmpty(t, auditLog.ID)
	assert.Equal(t, userID, auditLog.UserID)
	assert.Equal(t, actorID, auditLog.ActorID)
	assert.Equal(t, action, auditLog.Action)
	assert.Equal(t, resource, auditLog.Resource)
	assert.True(t, auditLog.Success)
	assert.NotZero(t, auditLog.Timestamp)
}

// TestAuditLog_CreationErrors tests audit log creation errors
func TestAuditLog_CreationErrors(t *testing.T) {
	tests := []struct {
		name     string
		action   AuditAction
		resource string
		userID   UserID
		actorID  UserID
	}{
		{
			name:     "empty resource",
			action:   AuditActionLogin,
			resource: "",
			userID:   UserID("user"),
			actorID:  UserID("actor"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auditLog, err := NewAuditLog(tt.action, tt.resource, tt.userID, tt.actorID)

			assert.Error(t, err)
			assert.Nil(t, auditLog)
		})
	}
}

// TestAuditLog_SetSuccess tests the SetSuccess method
func TestAuditLog_SetSuccess(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))

	// Test setting failure
	auditLog.SetSuccess(false, "Authentication failed")
	assert.False(t, auditLog.Success)
	assert.Equal(t, "Authentication failed", auditLog.Message)

	// Test setting success
	auditLog.SetSuccess(true, "Authentication successful")
	assert.True(t, auditLog.Success)
	assert.Equal(t, "Authentication successful", auditLog.Message)
}

// TestAuditLog_AddDetail tests adding details
func TestAuditLog_AddDetail(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))

	auditLog.AddDetail("session_id", "session-123")
	auditLog.AddDetail("user_agent", "Mozilla/5.0")
	auditLog.AddDetail("count", 42)

	assert.Equal(t, "session-123", auditLog.Details["session_id"])
	assert.Equal(t, "Mozilla/5.0", auditLog.Details["user_agent"])
	assert.Equal(t, 42, auditLog.Details["count"])
}

// TestAuditLog_SetChanges tests setting changes
func TestAuditLog_SetChanges(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionUserUpdated, "users/1", UserID("user-1"), UserID("admin-1"))

	before := map[string]interface{}{
		"email": "old@example.com",
		"name":  "Old Name",
	}
	after := map[string]interface{}{
		"email": "new@example.com",
		"name":  "New Name",
	}

	auditLog.SetChanges(before, after)

	require.NotNil(t, auditLog.Changes)
	assert.Equal(t, before, auditLog.Changes.Before)
	assert.Equal(t, after, auditLog.Changes.After)
}

// TestAuditLog_SetCompliance tests compliance metadata
func TestAuditLog_SetCompliance(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionUserExported, "users/export", UserID("user-1"), UserID("admin-1"))

	classification := "PII"
	regulations := []string{"GDPR", "CCPA"}
	legalBasis := "consent"

	auditLog.SetCompliance(classification, regulations, legalBasis)

	assert.Equal(t, classification, auditLog.Compliance.DataClassification)
	assert.Equal(t, regulations, auditLog.Compliance.Regulations)
	assert.Equal(t, legalBasis, auditLog.Compliance.LegalBasis)
}

// TestAuditLog_SetRisk tests risk metadata
func TestAuditLog_SetRisk(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))

	score := float32(0.75)
	indicators := []string{"unusual_location", "new_device"}

	auditLog.SetRisk(score, indicators)

	assert.Equal(t, score, auditLog.Risk.Score)
	assert.Equal(t, indicators, auditLog.Risk.Indicators)
}

// TestAuditLog_SetLocation tests location setting
func TestAuditLog_SetLocation(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))

	location := &AuditLocation{
		Country:   "US",
		Region:    "CA",
		City:      "San Francisco",
		Latitude:  37.7749,
		Longitude: -122.4194,
		ISP:       "Example ISP",
	}

	auditLog.SetLocation(location)

	assert.Equal(t, location, auditLog.Location)
	assert.Equal(t, "US", auditLog.Location.Country)
	assert.Equal(t, "CA", auditLog.Location.Region)
	assert.Equal(t, "San Francisco", auditLog.Location.City)
}

// TestAuditLog_Validate tests audit log validation
func TestAuditLog_Validate(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))

	err := auditLog.Validate()
	assert.NoError(t, err)

	// Test with missing required field
	auditLog.Action = AuditAction("")
	err = auditLog.Validate()
	assert.Error(t, err)
}

// TestAuditLog_ToJSON tests JSON serialization
func TestAuditLog_ToJSON(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))
	auditLog.AddDetail("test", "value")

	jsonData, err := auditLog.ToJSON()

	assert.NoError(t, err)
	assert.NotEmpty(t, jsonData)
	assert.Contains(t, string(jsonData), "user-1")
	assert.Contains(t, string(jsonData), string(AuditActionLogin))
}

// TestAuditLog_IsRetentionExpired tests retention check
func TestAuditLog_IsRetentionExpired(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))

	// Should not be expired for a newly created audit log
	assert.False(t, auditLog.IsRetentionExpired())
}

// TestAuditLog_Anonymize tests anonymization
func TestAuditLog_Anonymize(t *testing.T) {
	auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))
	auditLog.IPAddress = net.ParseIP("192.168.1.100")
	auditLog.UserAgent = "Mozilla/5.0"
	auditLog.AddDetail("sensitive", "data")

	auditLog.Anonymize()

	// Check that PII fields have been anonymized
	assert.True(t, len(auditLog.UserAgent) == 0 || auditLog.UserAgent == "anonymized")
	// IP address might be zeroed or anonymized depending on implementation
}

// TestAuditAction_ConstantsBasic tests audit action constants
func TestAuditAction_ConstantsBasic(t *testing.T) {
	actions := []AuditAction{
		AuditActionLogin,
		AuditActionLogout,
		AuditActionLoginFailed,
		AuditActionUserCreated,
		AuditActionUserUpdated,
		AuditActionUserDeleted,
		AuditActionRoleCreated,
		AuditActionRoleUpdated,
		AuditActionRoleDeleted,
	}

	for _, action := range actions {
		t.Run(string(action), func(t *testing.T) {
			assert.NotEmpty(t, string(action))
			assert.Contains(t, string(action), ".")
		})
	}
}

// TestAuditLog_EdgeCasesBasic tests basic edge cases
func TestAuditLog_EdgeCasesBasic(t *testing.T) {
	t.Run("very long resource name", func(t *testing.T) {
		longResource := "users/very-long-user-id-that-might-be-generated-by-some-systems"
		auditLog, err := NewAuditLog(AuditActionUserUpdated, longResource, UserID("user-1"), UserID("admin-1"))

		assert.NoError(t, err)
		assert.Equal(t, longResource, auditLog.Resource)
	})

	t.Run("empty details operations", func(t *testing.T) {
		auditLog, _ := NewAuditLog(AuditActionLogin, "auth/sessions", UserID("user-1"), UserID("admin-1"))

		// Adding details should work
		auditLog.AddDetail("key", "value")
		assert.Equal(t, "value", auditLog.Details["key"])
	})
}
