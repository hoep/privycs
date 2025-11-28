package entities

import (
	"testing"
	"time"
)

// TestACL_GetEntriesForPrincipal tests retrieving entries for specific principals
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

	_ = acl.AddEntry(entry1)
	_ = acl.AddEntry(entry2)
	_ = acl.AddEntry(entry3)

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

// TestACL_TimeBasedAccess tests time-based access control with valid/expired/future entries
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

	_ = acl.AddEntry(futureEntry)
	_ = acl.AddEntry(expiredEntry)
	_ = acl.AddEntry(currentEntry)
	_ = acl.Activate("activator")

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
