package entities

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// Test data constants for ACL testing
const (
	testACLName    = "Test ACL"
	testEntryID    = "entry-001"
	testUserID     = "user-123"
	testResourceID = "resource-456"
	testCreatedBy  = "admin-user"
)

func TestNewACL(t *testing.T) {
	validResource := Resource{
		Type:       ResourceTypeAPI,
		Identifier: testResourceID,
		Name:       "Test API Resource",
		Path:       "/api/v1/test",
	}

	tests := []struct {
		name          string
		aclName       string
		description   string
		resource      Resource
		defaultEffect EffectType
		createdBy     string
		wantErr       bool
		errorPattern  string
	}{
		{
			name:          "valid_acl_creation_allow_default",
			aclName:       testACLName,
			description:   "A test ACL with allow default",
			resource:      validResource,
			defaultEffect: EffectAllow,
			createdBy:     testCreatedBy,
			wantErr:       false,
		},
		{
			name:          "valid_acl_creation_deny_default",
			aclName:       "Deny Default ACL",
			description:   "A test ACL with deny default",
			resource:      validResource,
			defaultEffect: EffectDeny,
			createdBy:     testCreatedBy,
			wantErr:       false,
		},
		{
			name:          "empty_acl_name",
			aclName:       "",
			description:   "Description",
			resource:      validResource,
			defaultEffect: EffectAllow,
			createdBy:     testCreatedBy,
			wantErr:       true,
			errorPattern:  "invalid ACL name",
		},
		{
			name:          "short_acl_name",
			aclName:       "AB",
			description:   "Description",
			resource:      validResource,
			defaultEffect: EffectAllow,
			createdBy:     testCreatedBy,
			wantErr:       true,
			errorPattern:  "name must be between 3 and 100 characters",
		},
		{
			name:          "long_acl_name",
			aclName:       strings.Repeat("A", 101),
			description:   "Description",
			resource:      validResource,
			defaultEffect: EffectAllow,
			createdBy:     testCreatedBy,
			wantErr:       true,
			errorPattern:  "name must be between 3 and 100 characters",
		},
		{
			name:        "invalid_resource_empty_type",
			aclName:     testACLName,
			description: "Description",
			resource: Resource{
				Identifier: testResourceID,
				Name:       "Test Resource",
			},
			defaultEffect: EffectAllow,
			createdBy:     testCreatedBy,
			wantErr:       true,
			errorPattern:  "invalid resource",
		},
		{
			name:        "invalid_resource_empty_identifier",
			aclName:     testACLName,
			description: "Description",
			resource: Resource{
				Type: ResourceTypeAPI,
				Name: "Test Resource",
			},
			defaultEffect: EffectAllow,
			createdBy:     testCreatedBy,
			wantErr:       true,
			errorPattern:  "invalid resource",
		},
		{
			name:          "invalid_default_effect",
			aclName:       testACLName,
			description:   "Description",
			resource:      validResource,
			defaultEffect: "invalid",
			createdBy:     testCreatedBy,
			wantErr:       true,
			errorPattern:  "default effect must be allow or deny",
		},
		{
			name:          "empty_created_by",
			aclName:       testACLName,
			description:   "Description",
			resource:      validResource,
			defaultEffect: EffectAllow,
			createdBy:     "",
			wantErr:       true,
			errorPattern:  "created by is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acl, err := NewACL(tt.aclName, tt.description, tt.resource, tt.defaultEffect, tt.createdBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewACL() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("NewACL() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("NewACL() unexpected error = %v", err)
				return
			}

			if acl == nil {
				t.Errorf("NewACL() returned nil ACL")
				return
			}

			// Validate created ACL
			if acl.Name != tt.aclName {
				t.Errorf("NewACL() name = %v, want %v", acl.Name, tt.aclName)
			}
			if acl.Description != tt.description {
				t.Errorf("NewACL() description = %v, want %v", acl.Description, tt.description)
			}
			if acl.Resource.Type != tt.resource.Type || acl.Resource.Identifier != tt.resource.Identifier {
				t.Errorf("NewACL() resource = %v, want %v", acl.Resource, tt.resource)
			}
			if acl.DefaultEffect != tt.defaultEffect {
				t.Errorf("NewACL() defaultEffect = %v, want %v", acl.DefaultEffect, tt.defaultEffect)
			}
			if acl.CreatedBy != tt.createdBy {
				t.Errorf("NewACL() createdBy = %v, want %v", acl.CreatedBy, tt.createdBy)
			}
			if acl.Status != ACLStatusPending {
				t.Errorf("NewACL() status = %v, want %v", acl.Status, ACLStatusPending)
			}
			if acl.Version != 1 {
				t.Errorf("NewACL() version = %v, want %v", acl.Version, 1)
			}
			if acl.EvaluationMode != "first_match" {
				t.Errorf("NewACL() evaluationMode = %v, want %v", acl.EvaluationMode, "first_match")
			}
			if acl.InheritMode != "merge" {
				t.Errorf("NewACL() inheritMode = %v, want %v", acl.InheritMode, "merge")
			}
			if !acl.AllowInherit {
				t.Errorf("NewACL() allowInherit = %v, want %v", acl.AllowInherit, true)
			}
		})
	}
}

func TestACL_AddEntry(t *testing.T) {
	resource := Resource{
		Type:       ResourceTypeAPI,
		Identifier: testResourceID,
		Name:       "Test Resource",
	}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	validEntry := ACLEntry{
		ID: testEntryID,
		Principal: Principal{
			Type:       PrincipalTypeUser,
			Identifier: testUserID,
			Name:       "Test User",
		},
		Resource: Resource{
			Type:       ResourceTypeAPI,
			Identifier: testResourceID,
			Name:       "Test Resource",
		},
		Permissions: []Permission{PermissionRead, PermissionWrite},
		Effect:      EffectAllow,
		Priority:    100,
	}

	tests := []struct {
		name         string
		entry        ACLEntry
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_entry_addition",
			entry:   validEntry,
			wantErr: false,
		},
		{
			name:         "duplicate_entry_id",
			entry:        validEntry, // Same ID as already added
			wantErr:      true,
			errorPattern: "entry with ID entry-001 already exists",
		},
		{
			name: "invalid_entry_empty_id",
			entry: ACLEntry{
				Principal: Principal{
					Type:       PrincipalTypeUser,
					Identifier: testUserID,
				},
				Resource: Resource{
					Type:       ResourceTypeAPI,
					Identifier: testResourceID,
				},
				Permissions: []Permission{PermissionRead},
				Effect:      EffectAllow,
				Priority:    100,
			},
			wantErr:      true,
			errorPattern: "entry ID is required",
		},
		{
			name: "invalid_entry_empty_principal_type",
			entry: ACLEntry{
				ID: "different-entry",
				Principal: Principal{
					Identifier: testUserID,
				},
				Resource: Resource{
					Type:       ResourceTypeAPI,
					Identifier: testResourceID,
				},
				Permissions: []Permission{PermissionRead},
				Effect:      EffectAllow,
				Priority:    100,
			},
			wantErr:      true,
			errorPattern: "principal type is required",
		},
		{
			name: "invalid_entry_no_permissions",
			entry: ACLEntry{
				ID: "no-perms-entry",
				Principal: Principal{
					Type:       PrincipalTypeUser,
					Identifier: testUserID,
				},
				Resource: Resource{
					Type:       ResourceTypeAPI,
					Identifier: testResourceID,
				},
				Permissions: []Permission{},
				Effect:      EffectAllow,
				Priority:    100,
			},
			wantErr:      true,
			errorPattern: "at least one permission is required",
		},
		{
			name: "invalid_entry_bad_priority",
			entry: ACLEntry{
				ID: "bad-priority-entry",
				Principal: Principal{
					Type:       PrincipalTypeUser,
					Identifier: testUserID,
				},
				Resource: Resource{
					Type:       ResourceTypeAPI,
					Identifier: testResourceID,
				},
				Permissions: []Permission{PermissionRead},
				Effect:      EffectAllow,
				Priority:    0, // Invalid priority
			},
			wantErr:      true,
			errorPattern: "priority must be between 1 and 1000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialEntryCount := len(acl.Entries)
			initialUpdatedAt := acl.UpdatedAt
			time.Sleep(1 * time.Millisecond)

			err := acl.AddEntry(tt.entry)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddEntry() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("AddEntry() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify entry count didn't change on error
				if len(acl.Entries) != initialEntryCount {
					t.Errorf("AddEntry() entry count changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("AddEntry() unexpected error = %v", err)
				return
			}

			// Verify entry was added
			if len(acl.Entries) != initialEntryCount+1 {
				t.Errorf("AddEntry() entry count = %v, want %v", len(acl.Entries), initialEntryCount+1)
			}

			// Verify UpdatedAt was updated
			if !acl.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("AddEntry() UpdatedAt was not updated")
			}

			// Verify the entry was added correctly
			found := false
			for _, entry := range acl.Entries {
				if entry.ID == tt.entry.ID {
					found = true
					if entry.Principal.Type != tt.entry.Principal.Type {
						t.Errorf("AddEntry() principal type = %v, want %v", entry.Principal.Type, tt.entry.Principal.Type)
					}
					if entry.Effect != tt.entry.Effect {
						t.Errorf("AddEntry() effect = %v, want %v", entry.Effect, tt.entry.Effect)
					}
					// Verify metadata was initialized
					if entry.Metadata == nil {
						t.Errorf("AddEntry() metadata was not initialized")
					}
					if entry.Tags == nil {
						t.Errorf("AddEntry() tags was not initialized")
					}
					break
				}
			}
			if !found {
				t.Errorf("AddEntry() entry with ID %v not found in ACL", tt.entry.ID)
			}
		})
	}
}

func TestACL_RemoveEntry(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	entry := ACLEntry{
		ID: testEntryID,
		Principal: Principal{
			Type:       PrincipalTypeUser,
			Identifier: testUserID,
		},
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}

	acl.AddEntry(entry)

	tests := []struct {
		name         string
		entryID      string
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_entry_removal",
			entryID: testEntryID,
			wantErr: false,
		},
		{
			name:         "nonexistent_entry",
			entryID:      "nonexistent-entry",
			wantErr:      true,
			errorPattern: "entry with ID nonexistent-entry not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialEntryCount := len(acl.Entries)
			initialUpdatedAt := acl.UpdatedAt
			time.Sleep(1 * time.Millisecond)

			err := acl.RemoveEntry(tt.entryID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("RemoveEntry() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("RemoveEntry() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("RemoveEntry() unexpected error = %v", err)
				return
			}

			// Verify entry was removed
			if len(acl.Entries) != initialEntryCount-1 {
				t.Errorf("RemoveEntry() entry count = %v, want %v", len(acl.Entries), initialEntryCount-1)
			}

			// Verify UpdatedAt was updated
			if !acl.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("RemoveEntry() UpdatedAt was not updated")
			}

			// Verify the entry was actually removed
			for _, entry := range acl.Entries {
				if entry.ID == tt.entryID {
					t.Errorf("RemoveEntry() entry with ID %v still exists", tt.entryID)
				}
			}
		})
	}
}

func TestACL_UpdateEntry(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	originalEntry := ACLEntry{
		ID: testEntryID,
		Principal: Principal{
			Type:       PrincipalTypeUser,
			Identifier: testUserID,
		},
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}

	acl.AddEntry(originalEntry)

	updatedEntry := ACLEntry{
		ID: "different-id", // This should be overridden
		Principal: Principal{
			Type:       PrincipalTypeUser,
			Identifier: testUserID,
		},
		Resource:    resource,
		Permissions: []Permission{PermissionRead, PermissionWrite},
		Effect:      EffectDeny,
		Priority:    200,
	}

	tests := []struct {
		name         string
		entryID      string
		updatedEntry ACLEntry
		wantErr      bool
		errorPattern string
	}{
		{
			name:         "valid_entry_update",
			entryID:      testEntryID,
			updatedEntry: updatedEntry,
			wantErr:      false,
		},
		{
			name:         "nonexistent_entry",
			entryID:      "nonexistent-entry",
			updatedEntry: updatedEntry,
			wantErr:      true,
			errorPattern: "entry with ID nonexistent-entry not found",
		},
		{
			name:    "invalid_updated_entry",
			entryID: testEntryID,
			updatedEntry: ACLEntry{
				ID: "valid-id", // Need to provide ID for validation
				Principal: Principal{
					Type:       PrincipalTypeUser,
					Identifier: testUserID,
				},
				Resource:    resource,
				Permissions: []Permission{}, // Invalid: no permissions
				Effect:      EffectAllow,
				Priority:    100,
			},
			wantErr:      true,
			errorPattern: "at least one permission is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialUpdatedAt := acl.UpdatedAt
			time.Sleep(1 * time.Millisecond)

			err := acl.UpdateEntry(tt.entryID, tt.updatedEntry)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateEntry() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("UpdateEntry() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateEntry() unexpected error = %v", err)
				return
			}

			// Verify UpdatedAt was updated
			if !acl.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("UpdateEntry() UpdatedAt was not updated")
			}

			// Verify the entry was updated correctly
			found := false
			for _, entry := range acl.Entries {
				if entry.ID == tt.entryID {
					found = true
					if len(entry.Permissions) != len(tt.updatedEntry.Permissions) {
						t.Errorf("UpdateEntry() permissions count = %v, want %v", len(entry.Permissions), len(tt.updatedEntry.Permissions))
					}
					if entry.Effect != tt.updatedEntry.Effect {
						t.Errorf("UpdateEntry() effect = %v, want %v", entry.Effect, tt.updatedEntry.Effect)
					}
					if entry.Priority != tt.updatedEntry.Priority {
						t.Errorf("UpdateEntry() priority = %v, want %v", entry.Priority, tt.updatedEntry.Priority)
					}
					// Verify ID consistency
					if entry.ID != tt.entryID {
						t.Errorf("UpdateEntry() entry ID changed: got %v, want %v", entry.ID, tt.entryID)
					}
					break
				}
			}
			if !found {
				t.Errorf("UpdateEntry() entry with ID %v not found", tt.entryID)
			}
		})
	}
}

func TestACL_InheritanceManagement(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	parentACLID := ACLID("parent-acl-123")
	anotherParentID := ACLID("another-parent-456")

	// Test AddInheritance
	t.Run("add_inheritance_valid", func(t *testing.T) {
		err := acl.AddInheritance(parentACLID)
		if err != nil {
			t.Errorf("AddInheritance() unexpected error = %v", err)
			return
		}

		if len(acl.InheritFrom) != 1 {
			t.Errorf("AddInheritance() inheritFrom count = %v, want 1", len(acl.InheritFrom))
		}

		if acl.InheritFrom[0] != parentACLID {
			t.Errorf("AddInheritance() inheritFrom[0] = %v, want %v", acl.InheritFrom[0], parentACLID)
		}
	})

	t.Run("add_inheritance_self_reference", func(t *testing.T) {
		err := acl.AddInheritance(acl.ID)
		if err == nil {
			t.Errorf("AddInheritance() expected error for self reference")
			return
		}
		if !strings.Contains(err.Error(), "ACL cannot inherit from itself") {
			t.Errorf("AddInheritance() error = %v, want pattern 'ACL cannot inherit from itself'", err)
		}
	})

	t.Run("add_inheritance_duplicate", func(t *testing.T) {
		err := acl.AddInheritance(parentACLID)
		if err == nil {
			t.Errorf("AddInheritance() expected error for duplicate")
			return
		}
		if !strings.Contains(err.Error(), "ACL already inherits from") {
			t.Errorf("AddInheritance() error = %v, want pattern 'ACL already inherits from'", err)
		}
	})

	t.Run("add_multiple_inheritance", func(t *testing.T) {
		err := acl.AddInheritance(anotherParentID)
		if err != nil {
			t.Errorf("AddInheritance() unexpected error for second parent = %v", err)
			return
		}

		if len(acl.InheritFrom) != 2 {
			t.Errorf("AddInheritance() inheritFrom count = %v, want 2", len(acl.InheritFrom))
		}
	})

	// Test RemoveInheritance
	t.Run("remove_inheritance_valid", func(t *testing.T) {
		err := acl.RemoveInheritance(parentACLID)
		if err != nil {
			t.Errorf("RemoveInheritance() unexpected error = %v", err)
			return
		}

		if len(acl.InheritFrom) != 1 {
			t.Errorf("RemoveInheritance() inheritFrom count = %v, want 1", len(acl.InheritFrom))
		}

		for _, parentID := range acl.InheritFrom {
			if parentID == parentACLID {
				t.Errorf("RemoveInheritance() parent %v still exists", parentACLID)
			}
		}
	})

	t.Run("remove_inheritance_nonexistent", func(t *testing.T) {
		err := acl.RemoveInheritance(ACLID("nonexistent-parent"))
		if err == nil {
			t.Errorf("RemoveInheritance() expected error for nonexistent parent")
			return
		}
		if !strings.Contains(err.Error(), "ACL does not inherit from") {
			t.Errorf("RemoveInheritance() error = %v, want pattern 'ACL does not inherit from'", err)
		}
	})
}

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
		ValidFrom:   time.Now().Add(-1 * time.Hour), // Valid from 1 hour ago
		ValidTo:     time.Now().Add(1 * time.Hour),  // Valid until 1 hour from now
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
	denyACL.AddEntry(allowAdminEntry)
	denyACL.AddEntry(denyRegularUserEntry)
	denyACL.AddEntry(timeRestrictedEntry)
	denyACL.AddEntry(conditionalEntry)
	denyACL.Activate("activator")

	allowACL.AddEntry(denyRegularUserEntry) // Add a deny entry to allow ACL
	allowACL.Activate("activator")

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
			acl.Activate("activator")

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

		acl.AddEntry(denyEntry)
		acl.AddEntry(allowEntry)
		acl.Activate("activator")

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

		acl.AddEntry(allowEntry1)
		acl.AddEntry(allowEntry2)
		acl.AddEntry(denyEntry)
		acl.Activate("activator")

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

		acl.AddEntry(allowEntry1)
		acl.AddEntry(allowEntry2)
		acl.Activate("activator")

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

func TestACL_Activate(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}

	tests := []struct {
		name         string
		setupACL     func() *ACL
		updatedBy    string
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_activation",
			setupACL: func() *ACL {
				acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
				entry := ACLEntry{
					ID:          testEntryID,
					Principal:   Principal{Type: PrincipalTypeUser, Identifier: testUserID},
					Resource:    resource,
					Permissions: []Permission{PermissionRead},
					Effect:      EffectAllow,
					Priority:    100,
				}
				acl.AddEntry(entry)
				return acl
			},
			updatedBy: "activator-user",
			wantErr:   false,
		},
		{
			name: "activation_without_entries",
			setupACL: func() *ACL {
				acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
				return acl
			},
			updatedBy:    "activator-user",
			wantErr:      true,
			errorPattern: "cannot activate ACL without entries",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acl := tt.setupACL()
			initialStatus := acl.Status

			err := acl.Activate(tt.updatedBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Activate() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Activate() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify status didn't change on error
				if acl.Status != initialStatus {
					t.Errorf("Activate() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Activate() unexpected error = %v", err)
				return
			}

			if acl.Status != ACLStatusActive {
				t.Errorf("Activate() status = %v, want %v", acl.Status, ACLStatusActive)
			}
			if acl.UpdatedBy != tt.updatedBy {
				t.Errorf("Activate() updatedBy = %v, want %v", acl.UpdatedBy, tt.updatedBy)
			}
		})
	}
}

func TestACL_Deactivate(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	entry := ACLEntry{
		ID:          testEntryID,
		Principal:   Principal{Type: PrincipalTypeUser, Identifier: testUserID},
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}
	acl.AddEntry(entry)
	acl.Activate("activator")

	updatedBy := "deactivator-user"
	acl.Deactivate(updatedBy)

	if acl.Status != ACLStatusInactive {
		t.Errorf("Deactivate() status = %v, want %v", acl.Status, ACLStatusInactive)
	}
	if acl.UpdatedBy != updatedBy {
		t.Errorf("Deactivate() updatedBy = %v, want %v", acl.UpdatedBy, updatedBy)
	}
}

func TestACL_IsActive(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	entry := ACLEntry{
		ID:          testEntryID,
		Principal:   Principal{Type: PrincipalTypeUser, Identifier: testUserID},
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}
	acl.AddEntry(entry)

	// Test inactive initially
	if acl.IsActive() {
		t.Errorf("IsActive() expected false for pending ACL")
	}

	// Test active after activation
	acl.Activate("activator")
	if !acl.IsActive() {
		t.Errorf("IsActive() expected true for active ACL")
	}

	// Test inactive after deactivation
	acl.Deactivate("deactivator")
	if acl.IsActive() {
		t.Errorf("IsActive() expected false for inactive ACL")
	}
}

func TestACL_IncrementVersion(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	initialVersion := acl.Version
	initialUpdatedAt := acl.UpdatedAt
	time.Sleep(1 * time.Millisecond)

	acl.IncrementVersion()

	if acl.Version != initialVersion+1 {
		t.Errorf("IncrementVersion() version = %v, want %v", acl.Version, initialVersion+1)
	}
	if !acl.UpdatedAt.After(initialUpdatedAt) {
		t.Errorf("IncrementVersion() UpdatedAt was not updated")
	}
}

func TestACL_GetEntriesForPrincipal(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	principal1 := Principal{Type: PrincipalTypeUser, Identifier: "user1"}
	principal2 := Principal{Type: PrincipalTypeUser, Identifier: "user2"}

	entry1 := ACLEntry{
		ID:          "entry1",
		Principal:   principal1,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}

	entry2 := ACLEntry{
		ID:          "entry2",
		Principal:   principal1,
		Resource:    resource,
		Permissions: []Permission{PermissionWrite},
		Effect:      EffectDeny,
		Priority:    200,
	}

	entry3 := ACLEntry{
		ID:          "entry3",
		Principal:   principal2,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    150,
	}

	acl.AddEntry(entry1)
	acl.AddEntry(entry2)
	acl.AddEntry(entry3)

	// Test getting entries for principal1
	entries1 := acl.GetEntriesForPrincipal(principal1)
	if len(entries1) != 2 {
		t.Errorf("GetEntriesForPrincipal() count for principal1 = %v, want 2", len(entries1))
	}

	// Test getting entries for principal2
	entries2 := acl.GetEntriesForPrincipal(principal2)
	if len(entries2) != 1 {
		t.Errorf("GetEntriesForPrincipal() count for principal2 = %v, want 1", len(entries2))
	}

	// Test getting entries for unknown principal
	unknownPrincipal := Principal{Type: PrincipalTypeUser, Identifier: "unknown"}
	entriesUnknown := acl.GetEntriesForPrincipal(unknownPrincipal)
	if len(entriesUnknown) != 0 {
		t.Errorf("GetEntriesForPrincipal() count for unknown principal = %v, want 0", len(entriesUnknown))
	}
}

func TestACL_Validate(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}

	tests := []struct {
		name         string
		setupACL     func() *ACL
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_acl",
			setupACL: func() *ACL {
				acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
				entry := ACLEntry{
					ID:          testEntryID,
					Principal:   Principal{Type: PrincipalTypeUser, Identifier: testUserID},
					Resource:    resource,
					Permissions: []Permission{PermissionRead},
					Effect:      EffectAllow,
					Priority:    100,
				}
				acl.AddEntry(entry)
				return acl
			},
			wantErr: false,
		},
		{
			name: "invalid_empty_id",
			setupACL: func() *ACL {
				acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
				acl.ID = ""
				return acl
			},
			wantErr:      true,
			errorPattern: "ACL ID is required",
		},
		{
			name: "invalid_default_effect",
			setupACL: func() *ACL {
				acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
				acl.DefaultEffect = "invalid"
				return acl
			},
			wantErr:      true,
			errorPattern: "invalid default effect",
		},
		{
			name: "invalid_entry",
			setupACL: func() *ACL {
				acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
				invalidEntry := ACLEntry{
					ID: testEntryID,
					Principal: Principal{
						Type: PrincipalTypeUser,
						// Missing Identifier
					},
					Resource:    resource,
					Permissions: []Permission{PermissionRead},
					Effect:      EffectAllow,
					Priority:    100,
				}
				// Bypass normal validation by directly manipulating the slice
				acl.Entries = []ACLEntry{invalidEntry}
				return acl
			},
			wantErr:      true,
			errorPattern: "invalid entry",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acl := tt.setupACL()

			err := acl.Validate()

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

// Test all resource types
func TestResourceTypes(t *testing.T) {
	resourceTypes := []ResourceType{
		ResourceTypeServer,
		ResourceTypeDatabase,
		ResourceTypeAPI,
		ResourceTypeFile,
		ResourceTypeNetwork,
		ResourceTypeService,
	}

	for _, resourceType := range resourceTypes {
		t.Run(string(resourceType), func(t *testing.T) {
			resource := Resource{
				Type:       resourceType,
				Identifier: "test-resource",
				Name:       "Test Resource",
			}

			acl, err := NewACL("Test ACL", "Description", resource, EffectAllow, testCreatedBy)
			if err != nil {
				t.Errorf("NewACL() with resource type %v failed: %v", resourceType, err)
				return
			}

			if acl.Resource.Type != resourceType {
				t.Errorf("NewACL() resource type = %v, want %v", acl.Resource.Type, resourceType)
			}
		})
	}
}

// Test all permission types
func TestPermissionTypes(t *testing.T) {
	permissions := []Permission{
		PermissionRead,
		PermissionWrite,
		PermissionExecute,
		PermissionDelete,
		PermissionCreate,
		PermissionUpdate,
		PermissionAdmin,
		PermissionAll,
	}

	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	principal := Principal{Type: PrincipalTypeUser, Identifier: testUserID}

	for i, permission := range permissions {
		t.Run(string(permission), func(t *testing.T) {
			entry := ACLEntry{
				ID:          fmt.Sprintf("entry-%d", i),
				Principal:   principal,
				Resource:    resource,
				Permissions: []Permission{permission},
				Effect:      EffectAllow,
				Priority:    100 + i,
			}

			err := acl.AddEntry(entry)
			if err != nil {
				t.Errorf("AddEntry() with permission %v failed: %v", permission, err)
				return
			}
		})
	}
}

// Test all principal types
func TestPrincipalTypes(t *testing.T) {
	principalTypes := []PrincipalType{
		PrincipalTypeUser,
		PrincipalTypeGroup,
		PrincipalTypeRole,
		PrincipalTypeAPI,
	}

	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	for i, principalType := range principalTypes {
		t.Run(string(principalType), func(t *testing.T) {
			principal := Principal{
				Type:       principalType,
				Identifier: fmt.Sprintf("test-%s-%d", principalType, i),
				Name:       fmt.Sprintf("Test %s", principalType),
			}

			entry := ACLEntry{
				ID:          fmt.Sprintf("entry-%d", i),
				Principal:   principal,
				Resource:    resource,
				Permissions: []Permission{PermissionRead},
				Effect:      EffectAllow,
				Priority:    100,
			}

			err := acl.AddEntry(entry)
			if err != nil {
				t.Errorf("AddEntry() with principal type %v failed: %v", principalType, err)
				return
			}

			if entry.Principal.Type != principalType {
				t.Errorf("AddEntry() principal type = %v, want %v", entry.Principal.Type, principalType)
			}
		})
	}
}

// Test time-based access control
func TestACL_TimeBasedAccess(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	principal := Principal{Type: PrincipalTypeUser, Identifier: testUserID}

	now := time.Now()

	// Entry that's not yet valid
	futureEntry := ACLEntry{
		ID:          "future-entry",
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
		ValidFrom:   now.Add(1 * time.Hour),
		ValidTo:     now.Add(2 * time.Hour),
	}

	// Entry that's expired
	expiredEntry := ACLEntry{
		ID:          "expired-entry",
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionWrite},
		Effect:      EffectAllow,
		Priority:    100,
		ValidFrom:   now.Add(-2 * time.Hour),
		ValidTo:     now.Add(-1 * time.Hour),
	}

	// Entry that's currently valid
	currentEntry := ACLEntry{
		ID:          "current-entry",
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionExecute},
		Effect:      EffectAllow,
		Priority:    100,
		ValidFrom:   now.Add(-1 * time.Hour),
		ValidTo:     now.Add(1 * time.Hour),
	}

	acl.AddEntry(futureEntry)
	acl.AddEntry(expiredEntry)
	acl.AddEntry(currentEntry)
	acl.Activate("activator")

	// Test future permission (should be denied)
	result, err := acl.CheckPermission(principal, PermissionRead, map[string]interface{}{})
	if err != nil {
		t.Errorf("CheckPermission() future entry error = %v", err)
	}
	if result {
		t.Errorf("CheckPermission() future entry result = %v, want false", result)
	}

	// Test expired permission (should be denied)
	result, err = acl.CheckPermission(principal, PermissionWrite, map[string]interface{}{})
	if err != nil {
		t.Errorf("CheckPermission() expired entry error = %v", err)
	}
	if result {
		t.Errorf("CheckPermission() expired entry result = %v, want false", result)
	}

	// Test current permission (should be allowed)
	result, err = acl.CheckPermission(principal, PermissionExecute, map[string]interface{}{})
	if err != nil {
		t.Errorf("CheckPermission() current entry error = %v", err)
	}
	if !result {
		t.Errorf("CheckPermission() current entry result = %v, want true", result)
	}
}

// Benchmark tests for performance validation
func BenchmarkNewACL(b *testing.B) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	}
}

func BenchmarkACL_CheckPermission(b *testing.B) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	principal := Principal{Type: PrincipalTypeUser, Identifier: testUserID}

	// Add multiple entries to make evaluation realistic
	for i := 0; i < 10; i++ {
		entry := ACLEntry{
			ID:          fmt.Sprintf("entry-%d", i),
			Principal:   principal,
			Resource:    resource,
			Permissions: []Permission{PermissionRead, PermissionWrite},
			Effect:      EffectAllow,
			Priority:    100 + i,
		}
		acl.AddEntry(entry)
	}
	acl.Activate("activator")

	context := map[string]interface{}{
		"source_ip": net.IPv4(127, 0, 0, 100).String(),
		"user_role": "admin",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		acl.CheckPermission(principal, PermissionRead, context)
	}
}

func BenchmarkACL_Validate(b *testing.B) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	principal := Principal{Type: PrincipalTypeUser, Identifier: testUserID}

	entry := ACLEntry{
		ID:          testEntryID,
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}
	acl.AddEntry(entry)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		acl.Validate()
	}
}
