package entities

import (
	"net"
	"strings"
	"testing"
	"time"
)

// ULTRATHINK Test Coverage for Policy Entity
// Following comprehensive test patterns with security validation

func TestNewPolicy_ValidInput_CreatesPolicy(t *testing.T) {
	name := "Test Policy"
	policyType := PolicyTypeAllow
	effect := EffectAllow

	policy, err := NewPolicy(name, policyType, effect)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if policy == nil {
		t.Fatal("Expected policy to be created")
	}

	if policy.Name != name {
		t.Errorf("Expected name %s, got %s", name, policy.Name)
	}

	if policy.Type != policyType {
		t.Errorf("Expected type %s, got %s", policyType, policy.Type)
	}

	if policy.Effect != effect {
		t.Errorf("Expected effect %s, got %s", effect, policy.Effect)
	}

	if policy.ID == "" {
		t.Error("Expected policy ID to be generated")
	}

	if policy.Priority != 1000 {
		t.Errorf("Expected default priority 1000, got %d", policy.Priority)
	}

	if !policy.Enabled {
		t.Error("Expected policy to be enabled by default")
	}

	if policy.Version != 1 {
		t.Errorf("Expected version 1, got %d", policy.Version)
	}

	if policy.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if policy.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}
}

func TestNewPolicy_EmptyName_ReturnsError(t *testing.T) {
	_, err := NewPolicy("", PolicyTypeAllow, EffectAllow)

	if err == nil {
		t.Error("Expected error for empty name")
	}

	expectedError := "policy name cannot be empty"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestNewPolicy_InvalidPolicyType_ReturnsError(t *testing.T) {
	_, err := NewPolicy("Test", PolicyType("invalid"), EffectAllow)

	if err == nil {
		t.Error("Expected error for invalid policy type")
	}

	expectedError := "invalid policy type"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestNewPolicy_InvalidPolicyEffect_ReturnsError(t *testing.T) {
	_, err := NewPolicy("Test", PolicyTypeAllow, PolicyEffect("invalid"))

	if err == nil {
		t.Error("Expected error for invalid policy effect")
	}

	expectedError := "invalid policy effect"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestPolicy_Validate_ValidPolicy_NoError(t *testing.T) {
	policy, _ := NewPolicy("Valid Policy", PolicyTypeAllow, EffectAllow)

	err := policy.Validate()

	if err != nil {
		t.Errorf("Expected no error for valid policy, got %v", err)
	}
}

func TestPolicy_Validate_InvalidPolicy_ReturnsErrors(t *testing.T) {
	testCases := []struct {
		name        string
		setupPolicy func() *Policy
		expectedErr string
	}{
		{
			name: "Empty ID",
			setupPolicy: func() *Policy {
				policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
				policy.ID = ""
				return policy
			},
			expectedErr: "policy ID cannot be empty",
		},
		{
			name: "Empty Name",
			setupPolicy: func() *Policy {
				policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
				policy.Name = ""
				return policy
			},
			expectedErr: "policy name cannot be empty",
		},
		{
			name: "Invalid Type",
			setupPolicy: func() *Policy {
				policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
				policy.Type = PolicyType("invalid")
				return policy
			},
			expectedErr: "invalid policy type",
		},
		{
			name: "Invalid Effect",
			setupPolicy: func() *Policy {
				policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
				policy.Effect = PolicyEffect("invalid")
				return policy
			},
			expectedErr: "invalid policy effect",
		},
		{
			name: "Negative Priority",
			setupPolicy: func() *Policy {
				policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
				policy.Priority = -1
				return policy
			},
			expectedErr: "policy priority cannot be negative",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			policy := tc.setupPolicy()
			err := policy.Validate()

			if err == nil {
				t.Error("Expected validation error")
			}

			if !strings.Contains(err.Error(), tc.expectedErr) {
				t.Errorf("Expected error to contain '%s', got %s", tc.expectedErr, err.Error())
			}
		})
	}
}

func TestPolicy_Evaluate_DisabledPolicy_ReturnsError(t *testing.T) {
	policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
	policy.Enabled = false

	ctx := PolicyContext{}
	result, err := policy.Evaluate(ctx)

	if err == nil {
		t.Error("Expected error for disabled policy")
	}

	if result {
		t.Error("Expected result to be false")
	}

	expectedError := "policy Test is disabled"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}
}

func TestPolicy_Evaluate_AllowPolicy_ReturnsTrue(t *testing.T) {
	policy, _ := NewPolicy("Test Allow", PolicyTypeAllow, EffectAllow)

	// Add a simple rule that should match
	rule := PolicyRule{
		ID:       "rule1",
		Field:    "user.id",
		Operator: "equals",
		Value:    "user123",
	}
	policy.AddRule(rule)

	ctx := PolicyContext{
		User: &PolicyUser{
			ID: "user123",
		},
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !result {
		t.Error("Expected allow policy to return true")
	}
}

func TestPolicy_Evaluate_DenyPolicy_ReturnsTrue(t *testing.T) {
	policy, _ := NewPolicy("Test Deny", PolicyTypeDeny, EffectDeny)

	// Add a rule that should match for deny
	rule := PolicyRule{
		ID:       "rule1",
		Field:    "request.ip",
		Operator: "equals",
		Value:    "192.168.1.1",
	}
	policy.AddRule(rule)

	ctx := PolicyContext{
		Request: &PolicyRequest{
			IP: net.ParseIP("192.168.1.1"),
		},
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// For deny policies, when condition matches, evaluation returns false (deny)
	if result {
		t.Error("Expected deny policy to return false when IP matches (deny effect)")
	}
}

func TestPolicy_Evaluate_RequireAuthPolicy_ValidUser_ReturnsTrue(t *testing.T) {
	policy, _ := NewPolicy("Auth Required", PolicyTypeRequireAuth, EffectAllow)

	ctx := PolicyContext{
		User: &PolicyUser{
			ID:       "user123",
			Verified: true,
		},
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !result {
		t.Error("Expected auth policy to return true for valid user")
	}
}

func TestPolicy_Evaluate_RequireAuthPolicy_NoUser_ReturnsFalse(t *testing.T) {
	policy, _ := NewPolicy("Auth Required", PolicyTypeRequireAuth, EffectAllow)

	ctx := PolicyContext{
		User: nil,
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result {
		t.Error("Expected auth policy to return false for no user")
	}
}

func TestPolicy_Evaluate_RequireMFAPolicy_MFAEnabled_ReturnsTrue(t *testing.T) {
	policy, _ := NewPolicy("MFA Required", PolicyTypeRequireMFA, EffectAllow)

	ctx := PolicyContext{
		User: &PolicyUser{
			ID:         "user123",
			MFAEnabled: true,
		},
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !result {
		t.Error("Expected MFA policy to return true when MFA enabled")
	}
}

func TestPolicy_Evaluate_RequireMFAPolicy_MFADisabled_ReturnsFalse(t *testing.T) {
	policy, _ := NewPolicy("MFA Required", PolicyTypeRequireMFA, EffectAllow)

	ctx := PolicyContext{
		User: &PolicyUser{
			ID:         "user123",
			MFAEnabled: false,
		},
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result {
		t.Error("Expected MFA policy to return false when MFA disabled")
	}
}

func TestPolicy_Evaluate_IPFilterPolicy_MatchingIP_ReturnsTrue(t *testing.T) {
	policy, _ := NewPolicy("IP Filter", PolicyTypeIPFilter, EffectAllow)

	rule := PolicyRule{
		ID:       "ip_rule",
		Field:    "request.ip",
		Operator: "equals",
		Value:    "192.168.1.100",
	}
	policy.AddRule(rule)

	ctx := PolicyContext{
		Request: &PolicyRequest{
			IP: net.ParseIP("192.168.1.100"),
		},
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !result {
		t.Error("Expected IP filter to return true for matching IP")
	}
}

func TestPolicy_Evaluate_IPFilterPolicy_NonMatchingIP_ReturnsFalse(t *testing.T) {
	policy, _ := NewPolicy("IP Filter", PolicyTypeIPFilter, EffectAllow)

	rule := PolicyRule{
		ID:       "ip_rule",
		Field:    "request.ip",
		Operator: "equals",
		Value:    "192.168.1.100",
	}
	policy.AddRule(rule)

	ctx := PolicyContext{
		Request: &PolicyRequest{
			IP: net.ParseIP("10.0.0.1"),
		},
	}

	result, err := policy.Evaluate(ctx)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result {
		t.Error("Expected IP filter to return false for non-matching IP")
	}
}

func TestPolicy_AddRule_ValidRule_Success(t *testing.T) {
	policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
	originalVersion := policy.Version
	originalUpdateTime := policy.UpdatedAt

	rule := PolicyRule{
		ID:       "test_rule",
		Field:    "user.role",
		Operator: "equals",
		Value:    "admin",
	}

	time.Sleep(1 * time.Millisecond) // Ensure timestamp difference
	err := policy.AddRule(rule)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(policy.Rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(policy.Rules))
	}

	if policy.Rules[0].ID != rule.ID {
		t.Errorf("Expected rule ID %s, got %s", rule.ID, policy.Rules[0].ID)
	}

	if policy.Version != originalVersion+1 {
		t.Errorf("Expected version to increment, got %d", policy.Version)
	}

	if !policy.UpdatedAt.After(originalUpdateTime) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

func TestPolicy_AddRule_InvalidRule_ReturnsError(t *testing.T) {
	policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)

	rule := PolicyRule{
		ID:       "test_rule",
		Field:    "", // Empty field should be invalid
		Operator: "equals",
		Value:    "admin",
	}

	err := policy.AddRule(rule)

	if err == nil {
		t.Error("Expected error for invalid rule")
	}

	if len(policy.Rules) != 0 {
		t.Errorf("Expected 0 rules, got %d", len(policy.Rules))
	}
}

func TestPolicy_AddCondition_ValidCondition_Success(t *testing.T) {
	policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
	originalVersion := policy.Version

	condition := PolicyCondition{
		ID:     "test_condition",
		Type:   "time",
		Value:  "09:00-17:00",
		Active: true,
	}

	err := policy.AddCondition(condition)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(policy.Conditions) != 1 {
		t.Errorf("Expected 1 condition, got %d", len(policy.Conditions))
	}

	if policy.Version != originalVersion+1 {
		t.Errorf("Expected version to increment, got %d", policy.Version)
	}
}

func TestPolicy_AddAction_ValidAction_Success(t *testing.T) {
	policy, _ := NewPolicy("Test", PolicyTypeAllow, EffectAllow)
	originalVersion := policy.Version

	action := PolicyAction{
		ID:     "test_action",
		Type:   "log",
		Target: "audit_log",
	}

	err := policy.AddAction(action)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(policy.Actions) != 1 {
		t.Errorf("Expected 1 action, got %d", len(policy.Actions))
	}

	if policy.Version != originalVersion+1 {
		t.Errorf("Expected version to increment, got %d", policy.Version)
	}
}

// ULTRATHINK: Edge Case Tests

func TestPolicy_GeneratePolicyID_DeterministicButUnique(t *testing.T) {
	name1 := "Test Policy"
	name2 := "Test Policy"

	id1 := generatePolicyID(name1)
	time.Sleep(1 * time.Nanosecond) // Ensure different timestamp
	id2 := generatePolicyID(name2)

	if id1 == id2 {
		t.Error("Expected different policy IDs for same name at different times")
	}

	if !strings.Contains(string(id1), "test_policy") {
		t.Error("Expected policy ID to contain normalized name")
	}
}

func TestIsValidPolicyType_AllValidTypes(t *testing.T) {
	validTypes := []PolicyType{
		PolicyTypeAllow,
		PolicyTypeDeny,
		PolicyTypeRequireAuth,
		PolicyTypeRequireMFA,
		PolicyTypeRateLimit,
		PolicyTypeIPFilter,
		PolicyTypeTimeWindow,
		PolicyTypeGeoLocation,
		PolicyTypeCustom,
	}

	for _, policyType := range validTypes {
		if !isValidPolicyType(policyType) {
			t.Errorf("Expected %s to be valid policy type", policyType)
		}
	}
}

func TestIsValidPolicyType_InvalidType_ReturnsFalse(t *testing.T) {
	invalidType := PolicyType("invalid_type")

	if isValidPolicyType(invalidType) {
		t.Error("Expected invalid policy type to return false")
	}
}

// ULTRATHINK: Value Comparison Tests

func TestEqualValues_CaseSensitive(t *testing.T) {
	testCases := []struct {
		a             interface{}
		b             interface{}
		caseSensitive bool
		expected      bool
	}{
		{"Hello", "hello", true, false},
		{"Hello", "hello", false, true},
		{"Test", "Test", true, true},
		{123, 123, true, true},
		{123, "123", true, false},
	}

	for _, tc := range testCases {
		result := equalValues(tc.a, tc.b, tc.caseSensitive)
		if result != tc.expected {
			t.Errorf("equalValues(%v, %v, %v) = %v, expected %v", tc.a, tc.b, tc.caseSensitive, result, tc.expected)
		}
	}
}

func TestContainsValue_StringContains(t *testing.T) {
	testCases := []struct {
		a             interface{}
		b             interface{}
		caseSensitive bool
		expected      bool
	}{
		{"Hello World", "World", true, true},
		{"Hello World", "world", true, false},
		{"Hello World", "world", false, true},
		{[]string{"admin", "user"}, "admin", true, true},
		{[]string{"admin", "user"}, "guest", true, false},
	}

	for _, tc := range testCases {
		result := containsValue(tc.a, tc.b, tc.caseSensitive)
		if result != tc.expected {
			t.Errorf("containsValue(%v, %v, %v) = %v, expected %v", tc.a, tc.b, tc.caseSensitive, result, tc.expected)
		}
	}
}

func TestMatchesPattern_RegexMatching(t *testing.T) {
	testCases := []struct {
		value    string
		pattern  string
		expected bool
	}{
		{"user@example.com", `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`, true},
		{"invalid-email", `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`, false},
		{"GET", "^(GET|POST|PUT|DELETE)$", true},
		{"INVALID", "^(GET|POST|PUT|DELETE)$", false},
	}

	for _, tc := range testCases {
		result := matchesPattern(tc.value, tc.pattern)
		if result != tc.expected {
			t.Errorf("matchesPattern(%s, %s) = %v, expected %v", tc.value, tc.pattern, result, tc.expected)
		}
	}
}

func TestIPMatches_SingleIP(t *testing.T) {
	ip := net.ParseIP("192.168.1.100")

	testCases := []struct {
		pattern  interface{}
		expected bool
	}{
		{"192.168.1.100", true},
		{"192.168.1.101", false},
		{"192.168.1.0/24", true},
		{"10.0.0.0/8", false},
		{[]string{"192.168.1.100", "10.0.0.1"}, true},
		{[]string{"192.168.1.101", "10.0.0.1"}, false},
	}

	for _, tc := range testCases {
		result := ipMatches(ip, tc.pattern)
		if result != tc.expected {
			t.Errorf("ipMatches(%s, %v) = %v, expected %v", ip.String(), tc.pattern, result, tc.expected)
		}
	}
}

// ULTRATHINK: Field Value Extraction Tests

func TestGetFieldValue_UserFields(t *testing.T) {
	ctx := PolicyContext{
		User: &PolicyUser{
			ID:         "user123",
			Email:      "user@example.com",
			Roles:      []string{"admin", "user"},
			MFAEnabled: true,
			Verified:   true,
			Attributes: map[string]interface{}{
				"department": "engineering",
			},
		},
	}

	testCases := []struct {
		field    string
		expected interface{}
	}{
		{"user.id", "user123"},
		{"user.email", "user@example.com"},
		{"user.roles", []string{"admin", "user"}},
		{"user.mfa_enabled", true},
		{"user.verified", true},
		{"user.department", "engineering"},
		{"user.nonexistent", nil},
		{"invalid.field", nil},
	}

	for _, tc := range testCases {
		result := getFieldValue(tc.field, ctx)

		// Special handling for slice comparison
		if tc.field == "user.roles" {
			resultSlice, ok := result.([]string)
			expectedSlice, ok2 := tc.expected.([]string)
			if !ok || !ok2 {
				t.Errorf("Type assertion failed for field %s", tc.field)
				continue
			}
			if len(resultSlice) != len(expectedSlice) {
				t.Errorf("getFieldValue(%s) length mismatch", tc.field)
				continue
			}
			for i := range resultSlice {
				if resultSlice[i] != expectedSlice[i] {
					t.Errorf("getFieldValue(%s)[%d] = %v, expected %v", tc.field, i, resultSlice[i], expectedSlice[i])
				}
			}
		} else {
			if result != tc.expected {
				t.Errorf("getFieldValue(%s) = %v, expected %v", tc.field, result, tc.expected)
			}
		}
	}
}

func TestGetFieldValue_RequestFields(t *testing.T) {
	ctx := PolicyContext{
		Request: &PolicyRequest{
			Method:    "POST",
			Path:      "/api/users",
			IP:        net.ParseIP("192.168.1.100"),
			UserAgent: "Mozilla/5.0",
			Protocol:  "HTTPS",
		},
	}

	testCases := []struct {
		field    string
		expected interface{}
	}{
		{"request.method", "POST"},
		{"request.path", "/api/users"},
		{"request.ip", "192.168.1.100"},
		{"request.user_agent", "Mozilla/5.0"},
		{"request.protocol", "HTTPS"},
		{"request.nonexistent", nil},
	}

	for _, tc := range testCases {
		result := getFieldValue(tc.field, ctx)
		if result != tc.expected {
			t.Errorf("getFieldValue(%s) = %v, expected %v", tc.field, result, tc.expected)
		}
	}
}

// ULTRATHINK: Concurrent Safety Tests

func TestPolicy_ConcurrentEvaluation(t *testing.T) {
	policy, _ := NewPolicy("Concurrent Test", PolicyTypeAllow, EffectAllow)

	rule := PolicyRule{
		ID:       "concurrent_rule",
		Field:    "user.id",
		Operator: "equals",
		Value:    "user123",
	}
	policy.AddRule(rule)

	ctx := PolicyContext{
		User: &PolicyUser{
			ID: "user123",
		},
	}

	const numGoroutines = 50
	results := make(chan bool, numGoroutines)
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			result, err := policy.Evaluate(ctx)
			results <- result
			errors <- err
		}()
	}

	// Collect results
	for i := 0; i < numGoroutines; i++ {
		result := <-results
		err := <-errors

		if err != nil {
			t.Errorf("Concurrent evaluation error: %v", err)
		}

		if !result {
			t.Error("Expected concurrent evaluation to return true")
		}
	}
}

// ULTRATHINK: Security Edge Cases

func TestPolicy_SecurityEdgeCases(t *testing.T) {
	t.Run("SQL Injection in Field Names", func(t *testing.T) {
		policy, _ := NewPolicy("Security Test", PolicyTypeAllow, EffectAllow)

		// Attempt SQL injection in field name
		maliciousRule := PolicyRule{
			ID:       "malicious",
			Field:    "user.id'; DROP TABLE users; --",
			Operator: "equals",
			Value:    "admin",
		}

		err := policy.AddRule(maliciousRule)
		if err != nil {
			t.Errorf("Rule validation should not fail for field content: %v", err)
		}

		// The rule should be added but field value extraction should return nil
		ctx := PolicyContext{
			User: &PolicyUser{ID: "admin"},
		}

		result := getFieldValue(maliciousRule.Field, ctx)
		if result != nil {
			t.Error("Expected malicious field name to return nil")
		}
	})

	t.Run("XSS in Policy Name", func(t *testing.T) {
		maliciousName := "<script>alert('xss')</script>"

		policy, err := NewPolicy(maliciousName, PolicyTypeAllow, EffectAllow)
		if err != nil {
			t.Errorf("Expected policy creation to succeed with malicious name: %v", err)
		}

		// Name should be stored as-is (sanitization happens at presentation layer)
		if policy.Name != maliciousName {
			t.Errorf("Expected name to be preserved: got %s", policy.Name)
		}
	})

	t.Run("Regex DoS Prevention", func(t *testing.T) {
		// Test potential ReDoS pattern
		maliciousPattern := "(a+)+"

		result := matchesPattern("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa!", maliciousPattern)

		// This test should complete quickly - if it hangs, we have a ReDoS vulnerability
		// Pattern (a+)+ will match "aaaaa..." strings, so result should be true
		if !result {
			t.Error("Pattern should match the string with many 'a' characters")
		}
	})
}

// ULTRATHINK: Performance Tests

func BenchmarkPolicy_Evaluate(b *testing.B) {
	policy, _ := NewPolicy("Benchmark", PolicyTypeAllow, EffectAllow)

	rule := PolicyRule{
		ID:       "bench_rule",
		Field:    "user.role",
		Operator: "equals",
		Value:    "admin",
	}
	policy.AddRule(rule)

	ctx := PolicyContext{
		User: &PolicyUser{
			Attributes: map[string]interface{}{
				"role": "admin",
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		policy.Evaluate(ctx)
	}
}

func BenchmarkGetFieldValue(b *testing.B) {
	ctx := PolicyContext{
		User: &PolicyUser{
			ID:    "user123",
			Email: "user@example.com",
			Attributes: map[string]interface{}{
				"department": "engineering",
				"level":      "senior",
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getFieldValue("user.department", ctx)
	}
}
