package entities

import (
	"testing"
	"time"
)

// Shared test constants used across all ACL test modules
const (
	// Resource identifiers
	testResourceID = "test-resource-001"

	// ACL identifiers
	testACLName = "Test ACL"

	// User identifiers
	testCreatedBy = "test-creator"
	testUserID    = "test-user-001"

	// Entry identifiers
	testEntryID = "test-entry-001"
)

// Time duration constants for test scenarios
const (
	testHour = time.Hour
)

// testNow returns the current time for testing
// This function provides a consistent time reference across all test modules
func testNow() time.Time {
	return time.Now()
}

// TestACL_NewACL tests basic ACL creation with valid parameters
func TestACL_NewACL(t *testing.T) {
	resource := Resource{
		Type:       ResourceTypeAPI,
		Identifier: testResourceID,
		Name:       "Test API Resource",
	}

	tests := []struct {
		name          string
		aclName       string
		description   string
		resource      Resource
		defaultEffect EffectType
		createdBy     string
		wantErr       bool
	}{
		{
			name:          "valid_acl_with_deny_default",
			aclName:       testACLName,
			description:   "Test ACL with deny default",
			resource:      resource,
			defaultEffect: EffectDeny,
			createdBy:     testCreatedBy,
			wantErr:       false,
		},
		{
			name:          "valid_acl_with_allow_default",
			aclName:       "Allow ACL",
			description:   "Test ACL with allow default",
			resource:      resource,
			defaultEffect: EffectAllow,
			createdBy:     testCreatedBy,
			wantErr:       false,
		},
		{
			name:          "empty_name",
			aclName:       "",
			description:   "ACL with empty name",
			resource:      resource,
			defaultEffect: EffectDeny,
			createdBy:     testCreatedBy,
			wantErr:       true,
		},
		{
			name:          "empty_created_by",
			aclName:       testACLName,
			description:   "ACL with empty creator",
			resource:      resource,
			defaultEffect: EffectDeny,
			createdBy:     "",
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acl, err := NewACL(tt.aclName, tt.description, tt.resource, tt.defaultEffect, tt.createdBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewACL() expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewACL() unexpected error = %v", err)
				return
			}

			if acl.Name != tt.aclName {
				t.Errorf("NewACL() Name = %v, want %v", acl.Name, tt.aclName)
			}

			if acl.DefaultEffect != tt.defaultEffect {
				t.Errorf("NewACL() DefaultEffect = %v, want %v", acl.DefaultEffect, tt.defaultEffect)
			}

			if acl.CreatedBy != tt.createdBy {
				t.Errorf("NewACL() CreatedBy = %v, want %v", acl.CreatedBy, tt.createdBy)
			}

			if acl.Resource.Type != tt.resource.Type {
				t.Errorf("NewACL() Resource.Type = %v, want %v", acl.Resource.Type, tt.resource.Type)
			}

			if acl.IsActive() {
				t.Errorf("NewACL() IsActive = %v, want false (new ACL should not be active)", acl.IsActive())
			}

			if len(acl.Entries) != 0 {
				t.Errorf("NewACL() Entries count = %v, want 0 (new ACL should have no entries)", len(acl.Entries))
			}
		})
	}
}

// TestACL_AddEntry tests adding entries to an ACL
func TestACL_AddEntry(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	principal := Principal{
		Type:       PrincipalTypeUser,
		Identifier: testUserID,
		Name:       "Test User",
	}

	validEntry := ACLEntry{
		ID:          testEntryID,
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}

	tests := []struct {
		name    string
		entry   ACLEntry
		wantErr bool
	}{
		{
			name:    "valid_entry",
			entry:   validEntry,
			wantErr: false,
		},
		{
			name: "duplicate_entry_id",
			entry: ACLEntry{
				ID:          testEntryID, // Same ID as validEntry
				Principal:   principal,
				Resource:    resource,
				Permissions: []Permission{PermissionWrite},
				Effect:      EffectAllow,
				Priority:    110,
			},
			wantErr: true,
		},
		{
			name: "empty_entry_id",
			entry: ACLEntry{
				ID:          "",
				Principal:   principal,
				Resource:    resource,
				Permissions: []Permission{PermissionRead},
				Effect:      EffectAllow,
				Priority:    100,
			},
			wantErr: true,
		},
		{
			name: "empty_permissions",
			entry: ACLEntry{
				ID:          "entry-no-perms",
				Principal:   principal,
				Resource:    resource,
				Permissions: []Permission{},
				Effect:      EffectAllow,
				Priority:    100,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := acl.AddEntry(tt.entry)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddEntry() expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("AddEntry() unexpected error = %v", err)
				return
			}

			// Verify entry was added
			found := false
			for _, entry := range acl.Entries {
				if entry.ID == tt.entry.ID {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("AddEntry() entry not found in ACL entries")
			}
		})
	}
}

// TestACL_RemoveEntry tests removing entries from an ACL
func TestACL_RemoveEntry(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	principal := Principal{
		Type:       PrincipalTypeUser,
		Identifier: testUserID,
		Name:       "Test User",
	}

	entry1 := ACLEntry{
		ID:          "entry-1",
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}

	entry2 := ACLEntry{
		ID:          "entry-2",
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionWrite},
		Effect:      EffectAllow,
		Priority:    110,
	}

	acl.AddEntry(entry1)
	acl.AddEntry(entry2)

	tests := []struct {
		name           string
		entryID        string
		wantErr        bool
		expectedCount  int
		removedBy      string
	}{
		{
			name:          "remove_existing_entry",
			entryID:       "entry-1",
			wantErr:       false,
			expectedCount: 1,
			removedBy:     "test-remover",
		},
		{
			name:          "remove_non_existent_entry",
			entryID:       "non-existent",
			wantErr:       true,
			expectedCount: 1,
			removedBy:     "test-remover",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := acl.RemoveEntry(tt.entryID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("RemoveEntry() expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("RemoveEntry() unexpected error = %v", err)
				return
			}

			if len(acl.Entries) != tt.expectedCount {
				t.Errorf("RemoveEntry() entries count = %v, want %v", len(acl.Entries), tt.expectedCount)
			}
		})
	}
}

// TestACL_Activate tests ACL activation
func TestACL_Activate(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	// Add at least one entry as required by Activate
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

	if acl.IsActive() {
		t.Errorf("Activate() ACL should not be active initially")
	}

	activatedBy := "test-activator"
	err := acl.Activate(activatedBy)
	if err != nil {
		t.Errorf("Activate() unexpected error = %v", err)
		return
	}

	if !acl.IsActive() {
		t.Errorf("Activate() IsActive = %v, want true", acl.IsActive())
	}

	if acl.UpdatedBy != activatedBy {
		t.Errorf("Activate() UpdatedBy = %v, want %v", acl.UpdatedBy, activatedBy)
	}
}

// TestACL_Deactivate tests ACL deactivation
func TestACL_Deactivate(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	// Add at least one entry as required by Activate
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

	// First activate
	acl.Activate("activator")

	if !acl.IsActive() {
		t.Errorf("Deactivate() ACL should be active before deactivation")
	}

	// Then deactivate
	deactivatedBy := "test-deactivator"
	acl.Deactivate(deactivatedBy)

	if acl.IsActive() {
		t.Errorf("Deactivate() IsActive = %v, want false", acl.IsActive())
	}

	if acl.UpdatedBy != deactivatedBy {
		t.Errorf("Deactivate() UpdatedBy = %v, want %v", acl.UpdatedBy, deactivatedBy)
	}
}

// TestACL_UpdateEntry tests updating existing entries
func TestACL_UpdateEntry(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	principal := Principal{
		Type:       PrincipalTypeUser,
		Identifier: testUserID,
		Name:       "Test User",
	}

	originalEntry := ACLEntry{
		ID:          testEntryID,
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}

	acl.AddEntry(originalEntry)

	updatedEntry := ACLEntry{
		ID:          testEntryID,
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead, PermissionWrite},
		Effect:      EffectAllow,
		Priority:    150,
	}

	tests := []struct {
		name      string
		entry     ACLEntry
		updatedBy string
		wantErr   bool
	}{
		{
			name:      "update_existing_entry",
			entry:     updatedEntry,
			updatedBy: "test-updater",
			wantErr:   false,
		},
		{
			name: "update_non_existent_entry",
			entry: ACLEntry{
				ID:          "non-existent",
				Principal:   principal,
				Resource:    resource,
				Permissions: []Permission{PermissionRead},
				Effect:      EffectAllow,
				Priority:    100,
			},
			updatedBy: "test-updater",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := acl.UpdateEntry(tt.entry.ID, tt.entry)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateEntry() expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateEntry() unexpected error = %v", err)
				return
			}

			// Verify entry was updated
			found := false
			for _, entry := range acl.Entries {
				if entry.ID == tt.entry.ID {
					found = true
					if len(entry.Permissions) != len(tt.entry.Permissions) {
						t.Errorf("UpdateEntry() permissions count = %v, want %v", len(entry.Permissions), len(tt.entry.Permissions))
					}
					if entry.Priority != tt.entry.Priority {
						t.Errorf("UpdateEntry() priority = %v, want %v", entry.Priority, tt.entry.Priority)
					}
					break
				}
			}
			if !found {
				t.Errorf("UpdateEntry() entry not found in ACL entries")
			}
		})
	}
}

// TestACL_Entries tests retrieving entries
func TestACL_Entries(t *testing.T) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}
	acl, _ := NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)

	principal := Principal{
		Type:       PrincipalTypeUser,
		Identifier: testUserID,
		Name:       "Test User",
	}

	entry := ACLEntry{
		ID:          testEntryID,
		Principal:   principal,
		Resource:    resource,
		Permissions: []Permission{PermissionRead},
		Effect:      EffectAllow,
		Priority:    100,
	}

	acl.AddEntry(entry)

	// Test that we can access entries
	if len(acl.Entries) != 1 {
		t.Errorf("Entries count = %v, want 1", len(acl.Entries))
	}

	// Find the entry
	found := false
	for _, e := range acl.Entries {
		if e.ID == testEntryID {
			found = true
			if e.Priority != 100 {
				t.Errorf("Entry priority = %v, want 100", e.Priority)
			}
			break
		}
	}

	if !found {
		t.Errorf("Added entry not found in ACL entries")
	}
}
