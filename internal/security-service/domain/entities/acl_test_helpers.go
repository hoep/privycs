package entities

import (
	"fmt"
	"net"
	"testing"
)

// Benchmark tests for performance validation

// BenchmarkNewACL benchmarks ACL creation performance
func BenchmarkNewACL(b *testing.B) {
	resource := Resource{Type: ResourceTypeAPI, Identifier: testResourceID}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = NewACL(testACLName, "Description", resource, EffectDeny, testCreatedBy)
	}
}

// BenchmarkACL_CheckPermission benchmarks permission checking with realistic scenarios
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
		_ = acl.AddEntry(entry)
	}
	_ = acl.Activate("activator")

	context := map[string]interface{}{
		"source_ip": net.IPv4(127, 0, 0, 100).String(),
		"user_role": "admin",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = acl.CheckPermission(principal, PermissionRead, context)
	}
}

// BenchmarkACL_Validate benchmarks ACL validation performance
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
	_ = acl.AddEntry(entry)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = acl.Validate()
	}
}
