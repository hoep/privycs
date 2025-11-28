package entities

import (
	"net"
	"strings"
	"testing"
)

// TestACL_CheckPermission tests permission checking with various scenarios
func TestACL_CheckPermission(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}

	// Create ACL with deny default
	denyACL, _ := NewACL("Deny ACL", "ACL with deny default", resource, EffectDeny, testCreatedBy)

	// Create ACL with allow default
	allowACL, _ := NewACL("Allow ACL", "ACL with allow default", resource, EffectAllow, testCreatedBy)

	// Test principals
	adminPrincipal := Principal{
		Type:       PrincipalTypeUser,
		Identifier: "admin-user",
		Name:       "Admin User",
	}

	regularPrincipal := Principal{
		Type:       PrincipalTypeUser,
		Identifier: "regular-user",
		Name:       "Regular User",
	}

	// Create entries
	allowAdminEntry := ACLEntry{
		ID:          "allow-admin-entry",
		Principal:   adminPrincipal,
		Resource:    resource,
		Permissions: []Permission{PermissionAll},
		Effect:      EffectAllow,
		Priority:    100,
	}

	denyRegularUserEntry := ACLEntry{
		ID:          "deny-regular-entry",
		Principal:   regularPrincipal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectDeny,
		Priority:    200,
	}

	// Entry with time restrictions
	timeRestrictedEntry := ACLEntry{
		ID:          "time-restricted-entry",
		Principal:   regularPrincipal,
		Resource:    resource,
		Permissions: []Permission{PermissionWrite},
		Effect:      EffectAllow,
		Priority:    150,
		ValidFrom:   testNow().Add(-1 * testHour), // Valid from 1 hour ago
		ValidTo:     testNow().Add(1 * testHour),  // Valid until 1 hour from now
	}

	// Entry with conditions
	conditionalEntry := ACLEntry{
		ID:          "conditional-entry",
		Principal:   regularPrincipal,
		Resource:    resource,
		Permissions: []Permission{PermissionExecute},
		Effect:      EffectAllow,
		Priority:    120,
		Conditions: []Condition{
			{
				Field:    "source_ip",
				Operator: "eq",
				Value:    net.IPv4(127, 0, 0, 100).String(),
			},
		},
	}

	// Add entries to ACLs
	_ = denyACL.AddEntry(allowAdminEntry)
	_ = denyACL.AddEntry(denyRegularUserEntry)
	_ = denyACL.AddEntry(timeRestrictedEntry)
	_ = denyACL.AddEntry(conditionalEntry)
	_ = denyACL.Activate("activator")

	_ = allowACL.AddEntry(denyRegularUserEntry) // Add a deny entry to allow ACL
	_ = allowACL.Activate("activator")

	tests := []struct {
		name         string
		acl          *ACL
		principal    Principal
		permission   Permission
		context      map[string]interface{}
		wantResult   bool
		wantErr      bool
		errorPattern string
	}{
		{
			name:       "admin_user_with_all_permissions",
			acl:        denyACL,
			principal:  adminPrincipal,
			permission: PermissionRead,
			context:    map[string]interface{}{},
			wantResult: true,
			wantErr:    false,
		},
		{
			name:       "regular_user_explicitly_denied",
			acl:        denyACL,
			principal:  regularPrincipal,
			permission: PermissionRead,
			context:    map[string]interface{}{},
			wantResult: false,
			wantErr:    false,
		},
		{
			name:       "regular_user_time_restricted_permission_valid",
			acl:        denyACL,
			principal:  regularPrincipal,
			permission: PermissionWrite,
			context:    map[string]interface{}{},
			wantResult: true,
			wantErr:    false,
		},
		{
			name:       "regular_user_conditional_permission_valid",
			acl:        denyACL,
			principal:  regularPrincipal,
			permission: PermissionExecute,
			context: map[string]interface{}{
				"source_ip": net.IPv4(127, 0, 0, 100).String(),
			},
			wantResult: true,
			wantErr:    false,
		},
		{
			name:       "regular_user_conditional_permission_invalid",
			acl:        denyACL,
			principal:  regularPrincipal,
			permission: PermissionExecute,
			context: map[string]interface{}{
				"source_ip": net.IPv4(127, 0, 0, 2).String(),
			},
			wantResult: false, // Should fall back to default deny
			wantErr:    false,
		},
		{
			name:       "unknown_user_deny_acl_default",
			acl:        denyACL,
			principal:  Principal{Type: PrincipalTypeUser, Identifier: "unknown-user"},
			permission: PermissionRead,
			context:    map[string]interface{}{},
			wantResult: false, // Default deny
			wantErr:    false,
		},
		{
			name:       "unknown_user_allow_acl_default",
			acl:        allowACL,
			principal:  Principal{Type: PrincipalTypeUser, Identifier: "unknown-user"},
			permission: PermissionRead,
			context:    map[string]interface{}{},
			wantResult: true, // Default allow
			wantErr:    false,
		},
		{
			name:       "denied_user_in_allow_acl",
			acl:        allowACL,
			principal:  regularPrincipal,
			permission: PermissionRead,
			context:    map[string]interface{}{},
			wantResult: false, // Explicit deny overrides default allow
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.acl.CheckPermission(tt.principal, tt.permission, tt.context)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CheckPermission() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("CheckPermission() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("CheckPermission() unexpected error = %v", err)
				return
			}

			if result != tt.wantResult {
				t.Errorf("CheckPermission() result = %v, want %v", result, tt.wantResult)
			}
		})
	}
}

func TestACL_CheckPermission_InactiveACL(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectAllow, testCreatedBy)
	// Don't activate the ACL

	principal := Principal{Type: PrincipalTypeUser, Identifier: testUserID}

	result, err := acl.CheckPermission(principal, PermissionRead, map[string]interface{}{})

	if err == nil {
		t.Errorf("CheckPermission() expected error for inactive ACL")
		return
	}

	if !strings.Contains(err.Error(), "ACL is not active") {
		t.Errorf("CheckPermission() error = %v, want pattern 'ACL is not active'", err)
	}

	if result {
		t.Errorf("CheckPermission() result = %v, want false for inactive ACL", result)
	}
}

func TestACL_ConditionMatching(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	principal := Principal{Type: PrincipalTypeUser, Identifier: testUserID}

	tests := []struct {
		name      string
		condition Condition
		context   map[string]interface{}
		wantMatch bool
	}{
		{
			name: "eq_operator_match",
			condition: Condition{
				Field:    "user_role",
				Operator: "eq",
				Value:    "admin",
			},
			context: map[string]interface{}{
				"user_role": "admin",
			},
			wantMatch: true,
		},
		{
			name: "eq_operator_no_match",
			condition: Condition{
				Field:    "user_role",
				Operator: "eq",
				Value:    "admin",
			},
			context: map[string]interface{}{
				"user_role": "user",
			},
			wantMatch: false,
		},
		{
			name: "ne_operator_match",
			condition: Condition{
				Field:    "user_role",
				Operator: "ne",
				Value:    "admin",
			},
			context: map[string]interface{}{
				"user_role": "user",
			},
			wantMatch: true,
		},
		{
			name: "in_operator_match",
			condition: Condition{
				Field:    "user_role",
				Operator: "in",
				Value:    []interface{}{"admin", "manager", "supervisor"},
			},
			context: map[string]interface{}{
				"user_role": "manager",
			},
			wantMatch: true,
		},
		{
			name: "in_operator_no_match",
			condition: Condition{
				Field:    "user_role",
				Operator: "in",
				Value:    []interface{}{"admin", "manager"},
			},
			context: map[string]interface{}{
				"user_role": "user",
			},
			wantMatch: false,
		},
		{
			name: "contains_operator_match",
			condition: Condition{
				Field:    "user_agent",
				Operator: "contains",
				Value:    "Mozilla",
			},
			context: map[string]interface{}{
				"user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
			},
			wantMatch: true,
		},
		{
			name: "contains_operator_no_match",
			condition: Condition{
				Field:    "user_agent",
				Operator: "contains",
				Value:    "Firefox",
			},
			context: map[string]interface{}{
				"user_agent": "Mozilla/5.0 Chrome/91.0",
			},
			wantMatch: false,
		},
		{
			name: "missing_context_field",
			condition: Condition{
				Field:    "missing_field",
				Operator: "eq",
				Value:    "value",
			},
			context:   map[string]interface{}{},
			wantMatch: false,
		},
		{
			name: "unknown_operator",
			condition: Condition{
				Field:    "user_role",
				Operator: "unknown",
				Value:    "admin",
			},
			context: map[string]interface{}{
				"user_role": "admin",
			},
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create an entry with the test condition
			entry := ACLEntry{
				ID:          "conditional-test-entry",
				Principal:   principal,
				Resource:    resource,
				Permissions: []Permission{PermissionRead},
				Effect:      EffectAllow,
				Priority:    100,
				Conditions:  []Condition{tt.condition},
			}

			// Clear previous entries and add the test entry
			acl.Entries = []ACLEntry{entry}
			_ = acl.Activate("activator")

			result, err := acl.CheckPermission(principal, PermissionRead, tt.context)
			if err != nil {
				t.Errorf("CheckPermission() unexpected error = %v", err)
				return
			}

			// If condition matches, should be allowed (entry effect is allow)
			// If condition doesn't match, should fall back to default (deny)
			expected := tt.wantMatch
			if result != expected {
				t.Errorf("CheckPermission() result = %v, want %v for condition matching", result, expected)
			}
		})
	}
}

func TestACL_EvaluationModes(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	principal := Principal{Type: PrincipalTypeUser, Identifier: testUserID}

	// Test first_match mode
	t.Run("first_match_mode", func(t *testing.T) {
		acl, _ := NewACL("First Match ACL", "Description", resource, EffectDeny, testCreatedBy)
		acl.EvaluationMode = "first_match"

		// Add high priority deny entry
		denyEntry := ACLEntry{
			ID:          "deny-entry",
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead},
			Effect:      EffectDeny,
			Priority:    200,
		}

		// Add low priority allow entry
		allowEntry := ACLEntry{
			ID:          "allow-entry",
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead},
			Effect:      EffectAllow,
			Priority:    100,
		}

		_ = acl.AddEntry(denyEntry)
		_ = acl.AddEntry(allowEntry)
		_ = acl.Activate("activator")

		// Should deny because first (highest priority) match is deny
		result, err := acl.CheckPermission(principal, PermissionRead, map[string]interface{}{})
		if err != nil {
			t.Errorf("CheckPermission() unexpected error = %v", err)
			return
		}

		if result {
			t.Errorf("CheckPermission() first_match result = %v, want false", result)
		}
	})

	// Test all_match mode
	t.Run("all_match_mode_deny_overrides", func(t *testing.T) {
		acl, _ := NewACL("All Match ACL", "Description", resource, EffectAllow, testCreatedBy)
		acl.EvaluationMode = "all_match"

		allowEntry1 := ACLEntry{
			ID:          "allow-entry-1",
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead},
			Effect:      EffectAllow,
			Priority:    100,
		}

		allowEntry2 := ACLEntry{
			ID:          "allow-entry-2",
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead},
			Effect:      EffectAllow,
			Priority:    110,
		}

		denyEntry := ACLEntry{
			ID:          "deny-entry",
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead},
			Effect:      EffectDeny,
			Priority:    120,
		}

		_ = acl.AddEntry(allowEntry1)
		_ = acl.AddEntry(allowEntry2)
		_ = acl.AddEntry(denyEntry)
		_ = acl.Activate("activator")

		// Should deny because any deny overrides all allows in all_match mode
		result, err := acl.CheckPermission(principal, PermissionRead, map[string]interface{}{})
		if err != nil {
			t.Errorf("CheckPermission() unexpected error = %v", err)
			return
		}

		if result {
			t.Errorf("CheckPermission() all_match result = %v, want false (deny overrides)", result)
		}
	})

	t.Run("all_match_mode_all_allow", func(t *testing.T) {
		acl, _ := NewACL("All Allow ACL", "Description", resource, EffectDeny, testCreatedBy)
		acl.EvaluationMode = "all_match"

		allowEntry1 := ACLEntry{
			ID:          "allow-entry-1",
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead},
			Effect:      EffectAllow,
			Priority:    100,
		}

		allowEntry2 := ACLEntry{
			ID:          "allow-entry-2",
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead},
			Effect:      EffectAllow,
			Priority:    110,
		}

		_ = acl.AddEntry(allowEntry1)
		_ = acl.AddEntry(allowEntry2)
		_ = acl.Activate("activator")

		// Should allow because all matching entries are allow
		result, err := acl.CheckPermission(principal, PermissionRead, map[string]interface{}{})
		if err != nil {
			t.Errorf("CheckPermission() unexpected error = %v", err)
			return
		}

		if !result {
			t.Errorf("CheckPermission() all_match result = %v, want true (all allow)", result)
		}
	})
}
