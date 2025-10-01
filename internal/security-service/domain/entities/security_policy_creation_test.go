package entities

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Test data constants
const (
	testPolicyUserID = "test-user-123"
	testPolicyName   = "Test Security Policy"
	testRuleID       = "test-rule-001"
)

func TestNewSecurityPolicy(t *testing.T) {
	tests := []struct {
		name         string
		policyName   string
		description  string
		policyType   PolicyType
		createdBy    string
		wantErr      bool
		errorPattern string
	}{
		{
			name:        "valid_policy_creation",
			policyName:  "Valid Policy Name",
			description: "A valid test policy",
			policyType:  PolicyTypeAccess,
			createdBy:   testPolicyUserID,
			wantErr:     false,
		},
		{
			name:         "empty_policy_name",
			policyName:   "",
			description:  "Description",
			policyType:   PolicyTypeAccess,
			createdBy:    testPolicyUserID,
			wantErr:      true,
			errorPattern: "invalid policy name",
		},
		{
			name:         "short_policy_name",
			policyName:   "Ab",
			description:  "Description",
			policyType:   PolicyTypeAccess,
			createdBy:    testPolicyUserID,
			wantErr:      true,
			errorPattern: "name must be between 3 and 100 characters",
		},
		{
			name:         "long_policy_name",
			policyName:   strings.Repeat("A", 101),
			description:  "Description",
			policyType:   PolicyTypeAccess,
			createdBy:    testPolicyUserID,
			wantErr:      true,
			errorPattern: "name must be between 3 and 100 characters",
		},
		{
			name:         "empty_policy_type",
			policyName:   "Valid Name",
			description:  "Description",
			policyType:   "",
			createdBy:    testPolicyUserID,
			wantErr:      true,
			errorPattern: "policy type is required",
		},
		{
			name:         "empty_created_by",
			policyName:   "Valid Name",
			description:  "Description",
			policyType:   PolicyTypeAccess,
			createdBy:    "",
			wantErr:      true,
			errorPattern: "created by is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, err := NewSecurityPolicy(tt.policyName, tt.description, tt.policyType, tt.createdBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewSecurityPolicy() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("NewSecurityPolicy() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("NewSecurityPolicy() unexpected error = %v", err)
				return
			}

			if policy == nil {
				t.Errorf("NewSecurityPolicy() returned nil policy")
				return
			}

			// Validate created policy
			if policy.Name != tt.policyName {
				t.Errorf("NewSecurityPolicy() name = %v, want %v", policy.Name, tt.policyName)
			}
			if policy.Description != tt.description {
				t.Errorf("NewSecurityPolicy() description = %v, want %v", policy.Description, tt.description)
			}
			if policy.Type != tt.policyType {
				t.Errorf("NewSecurityPolicy() type = %v, want %v", policy.Type, tt.policyType)
			}
			if policy.CreatedBy != tt.createdBy {
				t.Errorf("NewSecurityPolicy() createdBy = %v, want %v", policy.CreatedBy, tt.createdBy)
			}
			if policy.Status != PolicyStatusPending {
				t.Errorf("NewSecurityPolicy() status = %v, want %v", policy.Status, PolicyStatusPending)
			}
			if policy.Version != 1 {
				t.Errorf("NewSecurityPolicy() version = %v, want %v", policy.Version, 1)
			}
			if policy.EvaluationMode != "strict" {
				t.Errorf("NewSecurityPolicy() evaluationMode = %v, want %v", policy.EvaluationMode, "strict")
			}
			if policy.TimeoutMs != 5000 {
				t.Errorf("NewSecurityPolicy() timeoutMs = %v, want %v", policy.TimeoutMs, 5000)
			}
		})
	}
}

func TestSecurityPolicy_AddRule(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	validRule := PolicyRule{
		ID:          testRuleID,
		Name:        "Test Rule",
		Description: "A test rule",
		Conditions: []PolicyCondition{
			{
				Field:    "user.role",
				Operator: "eq",
				Value:    "admin",
			},
		},
		Action:   PolicyActionAllow,
		Priority: 100,
		Metadata: map[string]string{"test": "value"},
	}

	tests := []struct {
		name         string
		rule         PolicyRule
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_rule_addition",
			rule:    validRule,
			wantErr: false,
		},
		{
			name:         "duplicate_rule_id",
			rule:         validRule, // Same ID as already added
			wantErr:      true,
			errorPattern: "rule with ID test-rule-001 already exists",
		},
		{
			name: "invalid_rule_empty_id",
			rule: PolicyRule{
				Name: "Test Rule",
				Conditions: []PolicyCondition{
					{Field: "user.role", Operator: "eq", Value: "admin"},
				},
				Action:   PolicyActionAllow,
				Priority: 100,
			},
			wantErr:      true,
			errorPattern: "rule ID is required",
		},
		{
			name: "invalid_rule_short_name",
			rule: PolicyRule{
				ID:   "different-id",
				Name: "Ab",
				Conditions: []PolicyCondition{
					{Field: "user.role", Operator: "eq", Value: "admin"},
				},
				Action:   PolicyActionAllow,
				Priority: 100,
			},
			wantErr:      true,
			errorPattern: "rule name must be between 3 and 100 characters",
		},
		{
			name: "invalid_rule_no_conditions",
			rule: PolicyRule{
				ID:       "different-id-2",
				Name:     "Test Rule Without Conditions",
				Action:   PolicyActionAllow,
				Priority: 100,
			},
			wantErr:      true,
			errorPattern: "rule must have at least one condition",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialRuleCount := len(policy.Rules)
			initialUpdatedAt := policy.UpdatedAt
			time.Sleep(1 * time.Millisecond) // Ensure time difference

			err := policy.AddRule(tt.rule)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddRule() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("AddRule() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify rule count didn't change on error
				if len(policy.Rules) != initialRuleCount {
					t.Errorf("AddRule() rule count changed on error: got %v, want %v", len(policy.Rules), initialRuleCount)
				}
				return
			}

			if err != nil {
				t.Errorf("AddRule() unexpected error = %v", err)
				return
			}

			// Verify rule was added
			if len(policy.Rules) != initialRuleCount+1 {
				t.Errorf("AddRule() rule count = %v, want %v", len(policy.Rules), initialRuleCount+1)
			}

			// Verify UpdatedAt was updated
			if !policy.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("AddRule() UpdatedAt was not updated")
			}

			// Verify the rule was added correctly
			found := false
			for _, rule := range policy.Rules {
				if rule.ID == tt.rule.ID {
					found = true
					if rule.Name != tt.rule.Name {
						t.Errorf("AddRule() rule name = %v, want %v", rule.Name, tt.rule.Name)
					}
					break
				}
			}
			if !found {
				t.Errorf("AddRule() rule with ID %v not found in policy", tt.rule.ID)
			}
		})
	}
}

func TestSecurityPolicy_RemoveRule(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	rule := PolicyRule{
		ID:          testRuleID,
		Name:        "Test Rule",
		Description: "A test rule",
		Conditions: []PolicyCondition{
			{Field: "user.role", Operator: "eq", Value: "admin"},
		},
		Action:   PolicyActionAllow,
		Priority: 100,
	}

	policy.AddRule(rule)

	tests := []struct {
		name         string
		ruleID       string
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_rule_removal",
			ruleID:  testRuleID,
			wantErr: false,
		},
		{
			name:         "nonexistent_rule",
			ruleID:       "nonexistent-rule",
			wantErr:      true,
			errorPattern: "rule with ID nonexistent-rule not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialRuleCount := len(policy.Rules)
			initialUpdatedAt := policy.UpdatedAt
			time.Sleep(1 * time.Millisecond)

			err := policy.RemoveRule(tt.ruleID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("RemoveRule() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("RemoveRule() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("RemoveRule() unexpected error = %v", err)
				return
			}

			// Verify rule was removed
			if len(policy.Rules) != initialRuleCount-1 {
				t.Errorf("RemoveRule() rule count = %v, want %v", len(policy.Rules), initialRuleCount-1)
			}

			// Verify UpdatedAt was updated
			if !policy.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("RemoveRule() UpdatedAt was not updated")
			}

			// Verify the rule was actually removed
			for _, rule := range policy.Rules {
				if rule.ID == tt.ruleID {
					t.Errorf("RemoveRule() rule with ID %v still exists", tt.ruleID)
				}
			}
		})
	}
}

func TestSecurityPolicy_UpdateRule(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	originalRule := PolicyRule{
		ID:          testRuleID,
		Name:        "Original Rule",
		Description: "Original description",
		Conditions: []PolicyCondition{
			{Field: "user.role", Operator: "eq", Value: "admin"},
		},
		Action:   PolicyActionAllow,
		Priority: 100,
	}

	policy.AddRule(originalRule)

	updatedRule := PolicyRule{
		ID:          "different-id", // This should be overridden
		Name:        "Updated Rule",
		Description: "Updated description",
		Conditions: []PolicyCondition{
			{Field: "user.role", Operator: "eq", Value: "user"},
		},
		Action:   PolicyActionDeny,
		Priority: 200,
	}

	tests := []struct {
		name         string
		ruleID       string
		updatedRule  PolicyRule
		wantErr      bool
		errorPattern string
	}{
		{
			name:        "valid_rule_update",
			ruleID:      testRuleID,
			updatedRule: updatedRule,
			wantErr:     false,
		},
		{
			name:         "nonexistent_rule",
			ruleID:       "nonexistent-rule",
			updatedRule:  updatedRule,
			wantErr:      true,
			errorPattern: "rule with ID nonexistent-rule not found",
		},
		{
			name:   "invalid_updated_rule",
			ruleID: testRuleID,
			updatedRule: PolicyRule{
				ID:   "temp-id", // Will be overridden by UpdateRule method
				Name: "Ab",      // Too short (2 characters instead of minimum 3)
				Conditions: []PolicyCondition{
					{Field: "user.role", Operator: "eq", Value: "admin"},
				},
				Action:   PolicyActionAllow,
				Priority: 100,
			},
			wantErr:      true,
			errorPattern: "rule name must be between 3 and 100 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialUpdatedAt := policy.UpdatedAt
			time.Sleep(1 * time.Millisecond)

			err := policy.UpdateRule(tt.ruleID, tt.updatedRule)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateRule() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("UpdateRule() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateRule() unexpected error = %v", err)
				return
			}

			// Verify UpdatedAt was updated
			if !policy.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("UpdateRule() UpdatedAt was not updated")
			}

			// Verify the rule was updated correctly
			found := false
			for _, rule := range policy.Rules {
				if rule.ID == tt.ruleID {
					found = true
					if rule.Name != tt.updatedRule.Name {
						t.Errorf("UpdateRule() rule name = %v, want %v", rule.Name, tt.updatedRule.Name)
					}
					if rule.Description != tt.updatedRule.Description {
						t.Errorf("UpdateRule() rule description = %v, want %v", rule.Description, tt.updatedRule.Description)
					}
					if rule.Action != tt.updatedRule.Action {
						t.Errorf("UpdateRule() rule action = %v, want %v", rule.Action, tt.updatedRule.Action)
					}
					if rule.Priority != tt.updatedRule.Priority {
						t.Errorf("UpdateRule() rule priority = %v, want %v", rule.Priority, tt.updatedRule.Priority)
					}
					// Verify ID consistency
					if rule.ID != tt.ruleID {
						t.Errorf("UpdateRule() rule ID changed: got %v, want %v", rule.ID, tt.ruleID)
					}
					break
				}
			}
			if !found {
				t.Errorf("UpdateRule() rule with ID %v not found", tt.ruleID)
			}
		})
	}
}

// Test all policy types
func TestPolicyTypes(t *testing.T) {
	policyTypes := []PolicyType{
		PolicyTypeAccess,
		PolicyTypeFirewall,
		PolicyTypeNetwork,
		PolicyTypeData,
		PolicyTypeCompliance,
	}

	for _, policyType := range policyTypes {
		t.Run(string(policyType), func(t *testing.T) {
			policy, err := NewSecurityPolicy("Test Policy", "Description", policyType, testPolicyUserID)
			if err != nil {
				t.Errorf("NewSecurityPolicy() with type %v failed: %v", policyType, err)
				return
			}

			if policy.Type != policyType {
				t.Errorf("NewSecurityPolicy() type = %v, want %v", policy.Type, policyType)
			}
		})
	}
}

// Test all policy actions
func TestPolicyActions(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	actions := []PolicyAction{
		PolicyActionAllow,
		PolicyActionDeny,
		PolicyActionLog,
		PolicyActionAlert,
		PolicyActionBlock,
	}

	for i, action := range actions {
		t.Run(string(action), func(t *testing.T) {
			rule := PolicyRule{
				ID:         fmt.Sprintf("test-rule-%d", i),
				Name:       fmt.Sprintf("Test Rule %d", i),
				Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
				Action:     action,
				Priority:   100 + i,
			}

			err := policy.AddRule(rule)
			if err != nil {
				t.Errorf("AddRule() with action %v failed: %v", action, err)
				return
			}

			// Verify the action was set correctly
			for _, addedRule := range policy.Rules {
				if addedRule.ID == rule.ID && addedRule.Action != action {
					t.Errorf("AddRule() action = %v, want %v", addedRule.Action, action)
				}
			}
		})
	}
}

// Benchmark tests for performance validation
func BenchmarkNewSecurityPolicy(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
	}
}

func BenchmarkSecurityPolicy_AddRule(b *testing.B) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rule := PolicyRule{
			ID:         fmt.Sprintf("rule-%d", i),
			Name:       fmt.Sprintf("Rule %d", i),
			Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
			Action:     PolicyActionAllow,
			Priority:   100,
		}
		policy.AddRule(rule)
	}
}
