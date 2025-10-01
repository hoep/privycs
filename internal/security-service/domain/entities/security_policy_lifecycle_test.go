package entities

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSecurityPolicy_Activate(t *testing.T) {
	tests := []struct {
		name         string
		setupPolicy  func() *SecurityPolicy
		updatedBy    string
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_activation",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				rule := PolicyRule{
					ID:         testRuleID,
					Name:       "Test Rule",
					Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
					Action:     PolicyActionAllow,
					Priority:   100,
				}
				policy.AddRule(rule)
				return policy
			},
			updatedBy: "activator-user",
			wantErr:   false,
		},
		{
			name: "activation_without_rules",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				return policy
			},
			updatedBy:    "activator-user",
			wantErr:      true,
			errorPattern: "cannot activate policy without rules",
		},
		{
			name: "activation_of_archived_policy",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				rule := PolicyRule{
					ID:         testRuleID,
					Name:       "Test Rule",
					Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
					Action:     PolicyActionAllow,
					Priority:   100,
				}
				policy.AddRule(rule)
				policy.Archive("archiver")
				return policy
			},
			updatedBy:    "activator-user",
			wantErr:      true,
			errorPattern: "cannot activate archived policy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := tt.setupPolicy()
			initialUpdatedAt := policy.UpdatedAt
			initialStatus := policy.Status
			time.Sleep(1 * time.Millisecond)

			err := policy.Activate(tt.updatedBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Activate() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Activate() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify status didn't change on error
				if policy.Status != initialStatus {
					t.Errorf("Activate() status changed on error: got %v, want %v", policy.Status, initialStatus)
				}
				return
			}

			if err != nil {
				t.Errorf("Activate() unexpected error = %v", err)
				return
			}

			// Verify activation
			if policy.Status != PolicyStatusActive {
				t.Errorf("Activate() status = %v, want %v", policy.Status, PolicyStatusActive)
			}
			if policy.UpdatedBy != tt.updatedBy {
				t.Errorf("Activate() updatedBy = %v, want %v", policy.UpdatedBy, tt.updatedBy)
			}
			if !policy.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("Activate() UpdatedAt was not updated")
			}
		})
	}
}

func TestSecurityPolicy_Deactivate(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
	rule := PolicyRule{
		ID:         testRuleID,
		Name:       "Test Rule",
		Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
		Action:     PolicyActionAllow,
		Priority:   100,
	}
	policy.AddRule(rule)
	policy.Activate("activator")

	initialUpdatedAt := policy.UpdatedAt
	time.Sleep(1 * time.Millisecond)

	updatedBy := "deactivator-user"
	policy.Deactivate(updatedBy)

	if policy.Status != PolicyStatusInactive {
		t.Errorf("Deactivate() status = %v, want %v", policy.Status, PolicyStatusInactive)
	}
	if policy.UpdatedBy != updatedBy {
		t.Errorf("Deactivate() updatedBy = %v, want %v", policy.UpdatedBy, updatedBy)
	}
	if !policy.UpdatedAt.After(initialUpdatedAt) {
		t.Errorf("Deactivate() UpdatedAt was not updated")
	}
}

func TestSecurityPolicy_Archive(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	initialUpdatedAt := policy.UpdatedAt
	time.Sleep(1 * time.Millisecond)

	updatedBy := "archiver-user"
	policy.Archive(updatedBy)

	if policy.Status != PolicyStatusArchived {
		t.Errorf("Archive() status = %v, want %v", policy.Status, PolicyStatusArchived)
	}
	if policy.UpdatedBy != updatedBy {
		t.Errorf("Archive() updatedBy = %v, want %v", policy.UpdatedBy, updatedBy)
	}
	if !policy.UpdatedAt.After(initialUpdatedAt) {
		t.Errorf("Archive() UpdatedAt was not updated")
	}
}

func TestSecurityPolicy_IncrementVersion(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	initialVersion := policy.Version
	initialUpdatedAt := policy.UpdatedAt
	time.Sleep(1 * time.Millisecond)

	policy.IncrementVersion()

	if policy.Version != initialVersion+1 {
		t.Errorf("IncrementVersion() version = %v, want %v", policy.Version, initialVersion+1)
	}
	if !policy.UpdatedAt.After(initialUpdatedAt) {
		t.Errorf("IncrementVersion() UpdatedAt was not updated")
	}
}

func TestSecurityPolicy_TagManagement(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	// Test AddTag
	tag1 := "security"
	tag2 := "compliance"

	policy.AddTag(tag1)
	if len(policy.Tags) != 1 || policy.Tags[0] != tag1 {
		t.Errorf("AddTag() failed to add tag: got %v", policy.Tags)
	}

	policy.AddTag(tag2)
	if len(policy.Tags) != 2 {
		t.Errorf("AddTag() failed to add second tag: got %v", policy.Tags)
	}

	// Test adding duplicate tag
	policy.AddTag(tag1)
	if len(policy.Tags) != 2 {
		t.Errorf("AddTag() added duplicate tag: got %v", policy.Tags)
	}

	// Test RemoveTag
	policy.RemoveTag(tag1)
	if len(policy.Tags) != 1 || policy.Tags[0] != tag2 {
		t.Errorf("RemoveTag() failed to remove tag: got %v", policy.Tags)
	}

	// Test removing nonexistent tag
	policy.RemoveTag("nonexistent")
	if len(policy.Tags) != 1 {
		t.Errorf("RemoveTag() removed wrong tag: got %v", policy.Tags)
	}
}

func TestSecurityPolicy_ComplianceData(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	key := "gdpr.category"
	value := "personal_data"

	policy.SetComplianceData(key, value)

	if policy.ComplianceData[key] != value {
		t.Errorf("SetComplianceData() failed: got %v, want %v", policy.ComplianceData[key], value)
	}

	// Test overwriting value
	newValue := "sensitive_data"
	policy.SetComplianceData(key, newValue)

	if policy.ComplianceData[key] != newValue {
		t.Errorf("SetComplianceData() failed to overwrite: got %v, want %v", policy.ComplianceData[key], newValue)
	}
}

func TestSecurityPolicy_IsActive(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
	rule := PolicyRule{
		ID:         testRuleID,
		Name:       "Test Rule",
		Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
		Action:     PolicyActionAllow,
		Priority:   100,
	}
	policy.AddRule(rule)

	// Test inactive initially
	if policy.IsActive() {
		t.Errorf("IsActive() expected false for pending policy")
	}

	// Test active after activation
	policy.Activate("activator")
	if !policy.IsActive() {
		t.Errorf("IsActive() expected true for active policy")
	}

	// Test inactive after deactivation
	policy.Deactivate("deactivator")
	if policy.IsActive() {
		t.Errorf("IsActive() expected false for inactive policy")
	}
}

func TestSecurityPolicy_ToJSON(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
	rule := PolicyRule{
		ID:         testRuleID,
		Name:       "Test Rule",
		Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
		Action:     PolicyActionAllow,
		Priority:   100,
	}
	policy.AddRule(rule)

	jsonStr, err := policy.ToJSON()
	if err != nil {
		t.Errorf("ToJSON() unexpected error = %v", err)
		return
	}

	if jsonStr == "" {
		t.Errorf("ToJSON() returned empty string")
		return
	}

	// Test JSON can be unmarshalled
	var unmarshalledPolicy SecurityPolicy
	err = json.Unmarshal([]byte(jsonStr), &unmarshalledPolicy)
	if err != nil {
		t.Errorf("ToJSON() produced invalid JSON: %v", err)
		return
	}

	// Basic validation
	if unmarshalledPolicy.ID != policy.ID {
		t.Errorf("ToJSON() ID mismatch: got %v, want %v", unmarshalledPolicy.ID, policy.ID)
	}
	if unmarshalledPolicy.Name != policy.Name {
		t.Errorf("ToJSON() Name mismatch: got %v, want %v", unmarshalledPolicy.Name, policy.Name)
	}
}
