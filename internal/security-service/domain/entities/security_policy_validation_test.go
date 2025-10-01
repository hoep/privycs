package entities

import (
	"fmt"
	"strings"
	"testing"
)

func TestSecurityPolicy_Validate(t *testing.T) {
	tests := []struct {
		name         string
		setupPolicy  func() *SecurityPolicy
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_policy",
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
			wantErr: false,
		},
		{
			name: "invalid_empty_id",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				policy.ID = ""
				return policy
			},
			wantErr:      true,
			errorPattern: "policy ID is required",
		},
		{
			name: "invalid_timeout",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				policy.TimeoutMs = 50000 // Too high
				return policy
			},
			wantErr:      true,
			errorPattern: "timeout must be between 1 and 30000 milliseconds",
		},
		{
			name: "invalid_rule",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				invalidRule := PolicyRule{
					ID:       testRuleID,
					Name:     "Ab", // Too short
					Action:   PolicyActionAllow,
					Priority: 100,
				}
				// Bypass normal validation by directly manipulating the slice
				policy.Rules = []PolicyRule{invalidRule}
				return policy
			},
			wantErr:      true,
			errorPattern: "invalid rule",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := tt.setupPolicy()

			err := policy.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Validate() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

// Test policy condition validation
func TestPolicyCondition_Validation(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	tests := []struct {
		name         string
		condition    PolicyCondition
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_condition",
			condition: PolicyCondition{
				Field:    "user.role",
				Operator: "eq",
				Value:    "admin",
			},
			wantErr: false,
		},
		{
			name: "empty_field",
			condition: PolicyCondition{
				Operator: "eq",
				Value:    "admin",
			},
			wantErr:      true,
			errorPattern: "field is required",
		},
		{
			name: "empty_operator",
			condition: PolicyCondition{
				Field: "user.role",
				Value: "admin",
			},
			wantErr:      true,
			errorPattern: "operator is required",
		},
		{
			name: "nil_value",
			condition: PolicyCondition{
				Field:    "user.role",
				Operator: "eq",
				Value:    nil,
			},
			wantErr:      true,
			errorPattern: "value is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := PolicyRule{
				ID:         "test-condition-rule",
				Name:       "Test Condition Rule",
				Conditions: []PolicyCondition{tt.condition},
				Action:     PolicyActionAllow,
				Priority:   100,
			}

			err := policy.AddRule(rule)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddRule() expected error for invalid condition but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("AddRule() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("AddRule() unexpected error for valid condition = %v", err)
			}
		})
	}
}

// Test edge cases and error conditions
func TestSecurityPolicy_EdgeCases(t *testing.T) {
	// Test with maximum timeout
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
	policy.TimeoutMs = 30000

	err := policy.Validate()
	if err != nil {
		t.Errorf("Validate() failed with max timeout: %v", err)
	}

	// Test with minimum timeout
	policy.TimeoutMs = 1
	err = policy.Validate()
	if err != nil {
		t.Errorf("Validate() failed with min timeout: %v", err)
	}

	// Test with maximum rule priority
	rule := PolicyRule{
		ID:         testRuleID,
		Name:       "Max Priority Rule",
		Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
		Action:     PolicyActionAllow,
		Priority:   1000,
	}

	err = policy.AddRule(rule)
	if err != nil {
		t.Errorf("AddRule() failed with max priority: %v", err)
	}

	// Test with minimum rule priority
	rule2 := PolicyRule{
		ID:         "min-priority-rule",
		Name:       "Min Priority Rule",
		Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
		Action:     PolicyActionAllow,
		Priority:   1,
	}

	err = policy.AddRule(rule2)
	if err != nil {
		t.Errorf("AddRule() failed with min priority: %v", err)
	}
}

func BenchmarkSecurityPolicy_Validate(b *testing.B) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
	rule := PolicyRule{
		ID:         testRuleID,
		Name:       "Test Rule",
		Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
		Action:     PolicyActionAllow,
		Priority:   100,
	}
	policy.AddRule(rule)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		policy.Validate()
	}
}

// Test advanced validation scenarios
func TestSecurityPolicy_ComplexValidation(t *testing.T) {
	tests := []struct {
		name         string
		setupPolicy  func() *SecurityPolicy
		wantErr      bool
		errorPattern string
	}{
		{
			name: "policy_with_multiple_valid_rules",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				for i := 0; i < 5; i++ {
					rule := PolicyRule{
						ID:         fmt.Sprintf("rule-%d", i),
						Name:       fmt.Sprintf("Test Rule %d", i),
						Conditions: []PolicyCondition{{Field: "user.role", Operator: "eq", Value: "admin"}},
						Action:     PolicyActionAllow,
						Priority:   100 + i,
					}
					policy.AddRule(rule)
				}
				return policy
			},
			wantErr: false,
		},
		{
			name: "policy_with_zero_timeout",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				policy.TimeoutMs = 0
				return policy
			},
			wantErr:      true,
			errorPattern: "timeout must be between",
		},
		{
			name: "policy_with_negative_timeout",
			setupPolicy: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)
				policy.TimeoutMs = -100
				return policy
			},
			wantErr:      true,
			errorPattern: "timeout must be between",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := tt.setupPolicy()
			err := policy.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Validate() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

// Test condition operator validation
func TestPolicyCondition_OperatorValidation(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	validOperators := []string{"eq", "ne", "gt", "lt", "gte", "lte", "in", "nin", "contains", "regex"}

	for i, operator := range validOperators {
		t.Run(fmt.Sprintf("operator_%s", operator), func(t *testing.T) {
			rule := PolicyRule{
				ID:   fmt.Sprintf("test-operator-rule-%d", i),
				Name: fmt.Sprintf("Test Operator Rule %d", i),
				Conditions: []PolicyCondition{
					{
						Field:    "user.role",
						Operator: operator,
						Value:    "admin",
					},
				},
				Action:   PolicyActionAllow,
				Priority: 100 + i,
			}

			err := policy.AddRule(rule)
			if err != nil {
				t.Errorf("AddRule() failed for valid operator %s: %v", operator, err)
			}
		})
	}
}

// Test condition value type validation
func TestPolicyCondition_ValueTypeValidation(t *testing.T) {
	policy, _ := NewSecurityPolicy("Test Policy", "Description", PolicyTypeAccess, testPolicyUserID)

	tests := []struct {
		name      string
		value     interface{}
		wantErr   bool
		ruleIndex int
	}{
		{
			name:      "string_value",
			value:     "admin",
			wantErr:   false,
			ruleIndex: 0,
		},
		{
			name:      "int_value",
			value:     42,
			wantErr:   false,
			ruleIndex: 1,
		},
		{
			name:      "bool_value",
			value:     true,
			wantErr:   false,
			ruleIndex: 2,
		},
		{
			name:      "array_value",
			value:     []string{"admin", "user"},
			wantErr:   false,
			ruleIndex: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := PolicyRule{
				ID:   fmt.Sprintf("test-value-rule-%d", tt.ruleIndex),
				Name: fmt.Sprintf("Test Value Rule %d", tt.ruleIndex),
				Conditions: []PolicyCondition{
					{
						Field:    "user.role",
						Operator: "eq",
						Value:    tt.value,
					},
				},
				Action:   PolicyActionAllow,
				Priority: 100 + tt.ruleIndex,
			}

			err := policy.AddRule(rule)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddRule() expected error for value type %T but got nil", tt.value)
				}
				return
			}

			if err != nil {
				t.Errorf("AddRule() unexpected error for valid value type %T: %v", tt.value, err)
			}
		})
	}
}
