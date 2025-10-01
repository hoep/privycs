package repositories

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// Query operation tests

func TestMockRoleRepository_QueryOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create test roles
	systemRole, _ := entities.NewRole("system-role", "System Role", "System role")
	systemRole.IsSystem = true
	customRole, _ := entities.NewRole("custom-role", "Custom Role", "Custom role")
	customRole.IsSystem = false

	repo.Create(ctx, systemRole)
	repo.Create(ctx, customRole)

	// Test List with no filters
	result, err := repo.List(ctx, RoleListOptions{})
	if err != nil {
		t.Errorf("Unexpected error listing roles: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("Expected 2 total roles, got %d", result.Total)
	}

	// Test List with system role filter
	isSystem := true
	result, err = repo.List(ctx, RoleListOptions{IsSystem: &isSystem})
	if err != nil {
		t.Errorf("Unexpected error listing system roles: %v", err)
	}
	if len(result.Roles) != 1 {
		t.Errorf("Expected 1 system role, got %d", len(result.Roles))
	}

	// Test Count
	count, err := repo.Count(ctx, RoleCountOptions{})
	if err != nil {
		t.Errorf("Unexpected error counting roles: %v", err)
	}
	if count != 2 {
		t.Errorf("Expected count of 2, got %d", count)
	}
}

func TestMockRoleRepository_StatusOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("status-test", "Status Test", "Test role for status")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test ActivateRole
	err := repo.ActivateRole(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error activating role: %v", err)
	}

	// Test GetActiveRoles
	activeRoles, err := repo.GetActiveRoles(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting active roles: %v", err)
	}
	if len(activeRoles) != 1 {
		t.Errorf("Expected 1 active role, got %d", len(activeRoles))
	}

	// Test DeactivateRole
	err = repo.DeactivateRole(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error deactivating role: %v", err)
	}

	// Test GetInactiveRoles
	inactiveRoles, err := repo.GetInactiveRoles(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting inactive roles: %v", err)
	}
	if len(inactiveRoles) != 1 {
		t.Errorf("Expected 1 inactive role, got %d", len(inactiveRoles))
	}
}

func TestMockRoleRepository_Analytics(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("analytics-test", "Analytics Test", "Test role for analytics")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test GetRoleStats
	stats, err := repo.GetRoleStats(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting role stats: %v", err)
	}
	if stats.TotalRoles != 1 {
		t.Errorf("Expected 1 total role, got %d", stats.TotalRoles)
	}

	// Test analytics error
	repo.analyticsError = true
	_, err = repo.GetRoleStats(ctx)
	if err == nil {
		t.Error("Expected analytics error")
	}

	// Test other analytics methods
	repo.analyticsError = false
	_, err = repo.GetRoleUsageStats(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting role usage stats: %v", err)
	}

	_, err = repo.GetPermissionUsageStats(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting permission usage stats: %v", err)
	}
}

func TestMockRoleRepository_HierarchyOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create parent and child roles
	parentRole, _ := entities.NewRole("parent-role", "Parent Role", "Parent role")
	childRole, _ := entities.NewRole("child-role", "Child Role", "Child role")

	repo.Create(ctx, parentRole)
	repo.Create(ctx, childRole)

	parentID := string(parentRole.ID)
	childID := string(childRole.ID)

	// Test UpdateParentRole
	err := repo.UpdateParentRole(ctx, childID, parentID)
	if err != nil {
		t.Errorf("Unexpected error setting parent role: %v", err)
	}

	// Test GetParentRole
	retrievedParent, err := repo.GetParentRole(ctx, childID)
	if err != nil {
		t.Errorf("Unexpected error getting parent role: %v", err)
	}
	if retrievedParent.ID != parentRole.ID {
		t.Error("Wrong parent role returned")
	}

	// Test GetChildRoles
	children, err := repo.GetChildRoles(ctx, parentID)
	if err != nil {
		t.Errorf("Unexpected error getting child roles: %v", err)
	}
	if len(children) != 1 || children[0].ID != childRole.ID {
		t.Error("Wrong child roles returned")
	}

	// Test GetRoleHierarchy
	hierarchy, err := repo.GetRoleHierarchy(ctx, parentID)
	if err != nil {
		t.Errorf("Unexpected error getting role hierarchy: %v", err)
	}
	if hierarchy.Role.ID != parentRole.ID {
		t.Error("Wrong root role in hierarchy")
	}
	if len(hierarchy.Children) != 1 {
		t.Errorf("Expected 1 child in hierarchy, got %d", len(hierarchy.Children))
	}

	// Test RemoveParentRole
	err = repo.RemoveParentRole(ctx, childID)
	if err != nil {
		t.Errorf("Unexpected error removing parent role: %v", err)
	}

	_, err = repo.GetParentRole(ctx, childID)
	if err == nil {
		t.Error("Expected error after removing parent role")
	}
}

func TestMockRoleRepository_PermissionOperations(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("permission-test", "Permission Test Role", "Test role for permissions")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test AddPermissionToRole
	err := repo.AddPermissionToRole(ctx, roleID, "user:read")
	if err != nil {
		t.Errorf("Unexpected error adding permission: %v", err)
	}

	err = repo.AddPermissionToRole(ctx, roleID, "user:write")
	if err != nil {
		t.Errorf("Unexpected error adding permission: %v", err)
	}

	// Test GetRolePermissions
	permissions, err := repo.GetRolePermissions(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting permissions: %v", err)
	}
	if len(permissions) != 2 {
		t.Errorf("Expected 2 permissions, got %d", len(permissions))
	}

	// Test UpdateRolePermissions
	newPermissions := []string{"admin:read", "admin:write", "admin:delete"}
	err = repo.UpdateRolePermissions(ctx, roleID, newPermissions)
	if err != nil {
		t.Errorf("Unexpected error updating permissions: %v", err)
	}

	permissions, _ = repo.GetRolePermissions(ctx, roleID)
	if len(permissions) != 3 {
		t.Errorf("Expected 3 permissions after update, got %d", len(permissions))
	}

	// Test RemovePermissionFromRole
	err = repo.RemovePermissionFromRole(ctx, roleID, "admin:delete")
	if err != nil {
		t.Errorf("Unexpected error removing permission: %v", err)
	}

	permissions, _ = repo.GetRolePermissions(ctx, roleID)
	if len(permissions) != 2 {
		t.Errorf("Expected 2 permissions after removal, got %d", len(permissions))
	}
}

func TestMockRoleRepository_RoleAssignment(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("assignment-test", "Assignment Test", "Test role for assignment")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	userID1 := "user_1"
	userID2 := "user_2"

	// Test AssignRoleToUser
	err := repo.AssignRoleToUser(ctx, roleID, userID1)
	if err != nil {
		t.Errorf("Unexpected error assigning role: %v", err)
	}

	err = repo.AssignRoleToUser(ctx, roleID, userID2)
	if err != nil {
		t.Errorf("Unexpected error assigning role: %v", err)
	}

	// Test GetRoleUsers
	users, err := repo.GetRoleUsers(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting role users: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}

	// Test GetUserRoles
	userRoles, err := repo.GetUserRoles(ctx, userID1)
	if err != nil {
		t.Errorf("Unexpected error getting user roles: %v", err)
	}
	if len(userRoles) != 1 || userRoles[0].ID != role.ID {
		t.Error("Wrong user roles returned")
	}

	// Test RemoveRoleFromUser
	err = repo.RemoveRoleFromUser(ctx, roleID, userID1)
	if err != nil {
		t.Errorf("Unexpected error removing role from user: %v", err)
	}

	users, _ = repo.GetRoleUsers(ctx, roleID)
	if len(users) != 1 {
		t.Errorf("Expected 1 user after removal, got %d", len(users))
	}

	// Test GetUsersWithAnyRole
	allUsers, err := repo.GetUsersWithAnyRole(ctx, []string{roleID})
	if err != nil {
		t.Errorf("Unexpected error getting users with any role: %v", err)
	}
	if len(allUsers) != 1 {
		t.Errorf("Expected 1 user with role, got %d", len(allUsers))
	}
}

func TestMockRoleRepository_InheritedPermissions(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create parent and child roles
	parentRole, _ := entities.NewRole("parent-perm", "Parent Permission Role", "Parent role")
	childRole, _ := entities.NewRole("child-perm", "Child Permission Role", "Child role")

	repo.Create(ctx, parentRole)
	repo.Create(ctx, childRole)

	parentID := string(parentRole.ID)
	childID := string(childRole.ID)

	// Set up hierarchy
	repo.UpdateParentRole(ctx, childID, parentID)

	// Add permissions to parent
	repo.AddPermissionToRole(ctx, parentID, "parent:read")
	repo.AddPermissionToRole(ctx, parentID, "parent:write")

	// Add permissions to child
	repo.AddPermissionToRole(ctx, childID, "child:read")

	// Test GetAllRolePermissions without inheritance
	childPerms, err := repo.GetAllRolePermissions(ctx, childID, false)
	if err != nil {
		t.Errorf("Unexpected error getting child permissions: %v", err)
	}
	if len(childPerms) != 1 {
		t.Errorf("Expected 1 child permission, got %d", len(childPerms))
	}

	// Test GetAllRolePermissions with inheritance
	allPerms, err := repo.GetAllRolePermissions(ctx, childID, true)
	if err != nil {
		t.Errorf("Unexpected error getting all permissions: %v", err)
	}
	if len(allPerms) != 3 { // 1 child + 2 parent
		t.Errorf("Expected 3 total permissions, got %d", len(allPerms))
	}
}
