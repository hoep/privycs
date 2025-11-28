package entities

import (
	"fmt"
	"strings"
	"testing"
)

// TestACL_Validate tests ACL validation with various scenarios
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
				_ = acl.AddEntry(entry)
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

// TestResourceTypes tests all supported resource types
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

// TestPermissionTypes tests all supported permission types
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

// TestPrincipalTypes tests all supported principal types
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
