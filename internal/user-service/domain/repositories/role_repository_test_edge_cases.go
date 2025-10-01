package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// Edge case and error handling tests

func TestMockRoleRepository_CircularReferenceDetection(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create roles for circular reference test
	roleA, _ := entities.NewRole("role-a", "Role A", "Role A")
	roleB, _ := entities.NewRole("role-b", "Role B", "Role B")
	roleC, _ := entities.NewRole("role-c", "Role C", "Role C")

	repo.Create(ctx, roleA)
	repo.Create(ctx, roleB)
	repo.Create(ctx, roleC)

	idA := string(roleA.ID)
	idB := string(roleB.ID)
	idC := string(roleC.ID)

	// Create hierarchy: A -> B -> C
	repo.UpdateParentRole(ctx, idB, idA)
	repo.UpdateParentRole(ctx, idC, idB)

	// Try to create circular reference: C -> A (should fail)
	err := repo.UpdateParentRole(ctx, idA, idC)
	if err == nil {
		t.Error("Expected error for circular reference")
	}

	// Test ValidateRoleHierarchy
	err = repo.ValidateRoleHierarchy(ctx)
	if err != nil {
		t.Errorf("Unexpected error validating hierarchy: %v", err)
	}

	// Test DetectCircularReferences
	circular, err := repo.DetectCircularReferences(ctx)
	if err != nil {
		t.Errorf("Unexpected error detecting circular references: %v", err)
	}
	if len(circular) != 0 {
		t.Errorf("Expected no circular references, found %d", len(circular))
	}
}

func TestMockRoleRepository_ErrorHandling(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Test create failure
	repo.SetCreateShouldFail(true)
	role, _ := entities.NewRole("error-test", "Error Test", "Test role for errors")
	err := repo.Create(ctx, role)
	if err == nil {
		t.Error("Expected create to fail")
	}

	// Test custom error
	customErr := errors.New("custom error")
	repo.SetError(customErr)
	repo.SetCreateShouldFail(false)
	err = repo.Create(ctx, role)
	if err != customErr {
		t.Errorf("Expected custom error, got %v", err)
	}

	// Test hierarchy error
	repo.SetError(nil)
	repo.Create(ctx, role)

	repo.SetHierarchyError(true)
	err = repo.ValidateRoleHierarchy(ctx)
	if err == nil {
		t.Error("Expected hierarchy error")
	}

	// Test query error
	repo.queryError = true
	_, err = repo.List(ctx, RoleListOptions{})
	if err == nil {
		t.Error("Expected query error")
	}
}

func TestMockRoleRepository_CallTracking(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("tracking-test", "Tracking Test", "Test role for call tracking")

	// Test call counting
	repo.Create(ctx, role)
	repo.GetByID(ctx, string(role.ID))
	repo.GetByID(ctx, string(role.ID))

	if repo.GetCallCount("Create") != 1 {
		t.Errorf("Expected 1 Create call, got %d", repo.GetCallCount("Create"))
	}
	if repo.GetCallCount("GetByID") != 2 {
		t.Errorf("Expected 2 GetByID calls, got %d", repo.GetCallCount("GetByID"))
	}
	if repo.GetCallCount("Update") != 0 {
		t.Errorf("Expected 0 Update calls, got %d", repo.GetCallCount("Update"))
	}
}

func TestMockRoleRepository_NotFoundErrors(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Test GetByID with non-existent role
	_, err := repo.GetByID(ctx, "non-existent-id")
	if err == nil {
		t.Error("Expected error for non-existent role")
	}

	// Test GetByName with non-existent role
	_, err = repo.GetByName(ctx, "non-existent-name")
	if err == nil {
		t.Error("Expected error for non-existent role name")
	}

	// Test Update with non-existent role
	role, _ := entities.NewRole("update-test", "Update Test", "Test role")
	err = repo.Update(ctx, role)
	if err == nil {
		t.Error("Expected error updating non-existent role")
	}

	// Test Delete with non-existent role
	err = repo.Delete(ctx, "non-existent-id")
	if err == nil {
		t.Error("Expected error deleting non-existent role")
	}
}

func TestMockRoleRepository_HierarchyEdgeCases(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("hierarchy-edge", "Hierarchy Edge", "Test role")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test GetParentRole when no parent exists
	_, err := repo.GetParentRole(ctx, roleID)
	if err == nil {
		t.Error("Expected error when no parent role exists")
	}

	// Test GetChildRoles when no children exist
	children, err := repo.GetChildRoles(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting child roles: %v", err)
	}
	if len(children) != 0 {
		t.Errorf("Expected 0 children, got %d", len(children))
	}

	// Test UpdateParentRole with non-existent parent
	err = repo.UpdateParentRole(ctx, roleID, "non-existent-parent")
	if err == nil {
		t.Error("Expected error when parent role doesn't exist")
	}

	// Test UpdateParentRole with non-existent child
	err = repo.UpdateParentRole(ctx, "non-existent-child", roleID)
	if err == nil {
		t.Error("Expected error when child role doesn't exist")
	}
}

func TestMockRoleRepository_PermissionEdgeCases(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("perm-edge", "Permission Edge", "Test role")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test GetRolePermissions with no permissions
	permissions, err := repo.GetRolePermissions(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting permissions: %v", err)
	}
	if len(permissions) != 0 {
		t.Errorf("Expected 0 permissions, got %d", len(permissions))
	}

	// Test RemovePermissionFromRole when permission doesn't exist
	err = repo.RemovePermissionFromRole(ctx, roleID, "non-existent-perm")
	if err != nil {
		t.Errorf("Unexpected error removing non-existent permission: %v", err)
	}

	// Test UpdateRolePermissions with empty list
	err = repo.UpdateRolePermissions(ctx, roleID, []string{})
	if err != nil {
		t.Errorf("Unexpected error updating with empty permissions: %v", err)
	}

	permissions, _ = repo.GetRolePermissions(ctx, roleID)
	if len(permissions) != 0 {
		t.Errorf("Expected 0 permissions after empty update, got %d", len(permissions))
	}
}

func TestMockRoleRepository_RoleAssignmentEdgeCases(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role, _ := entities.NewRole("assign-edge", "Assignment Edge", "Test role")
	repo.Create(ctx, role)
	roleID := string(role.ID)

	// Test AssignRoleToUser with non-existent role
	err := repo.AssignRoleToUser(ctx, "non-existent-role", "user1")
	if err == nil {
		t.Error("Expected error assigning non-existent role")
	}

	// Test GetRoleUsers with role that has no users
	users, err := repo.GetRoleUsers(ctx, roleID)
	if err != nil {
		t.Errorf("Unexpected error getting role users: %v", err)
	}
	if len(users) != 0 {
		t.Errorf("Expected 0 users, got %d", len(users))
	}

	// Test GetUserRoles with user that has no roles
	roles, err := repo.GetUserRoles(ctx, "user-without-roles")
	if err != nil {
		t.Errorf("Unexpected error getting user roles: %v", err)
	}
	if len(roles) != 0 {
		t.Errorf("Expected 0 roles, got %d", len(roles))
	}

	// Test RemoveRoleFromUser when user doesn't have the role
	err = repo.RemoveRoleFromUser(ctx, roleID, "user-without-role")
	if err != nil {
		t.Errorf("Unexpected error removing role from user: %v", err)
	}

	// Test GetUsersWithAnyRole with empty role list
	allUsers, err := repo.GetUsersWithAnyRole(ctx, []string{})
	if err != nil {
		t.Errorf("Unexpected error getting users with empty role list: %v", err)
	}
	if len(allUsers) != 0 {
		t.Errorf("Expected 0 users, got %d", len(allUsers))
	}
}

func TestMockRoleRepository_BatchOperationErrors(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Test CreateBatch with duplicate roles
	role1, _ := entities.NewRole("batch-test-1", "Batch Test 1", "Test role")
	role2, _ := entities.NewRole("batch-test-1", "Batch Test 1 Duplicate", "Test role")

	err := repo.CreateBatch(ctx, []*entities.Role{role1, role2})
	if err == nil {
		t.Error("Expected error creating batch with duplicate names")
	}

	// Test GetByIDs with non-existent IDs
	retrieved, err := repo.GetByIDs(ctx, []string{"non-existent-1", "non-existent-2"})
	if err != nil {
		t.Errorf("Unexpected error in GetByIDs: %v", err)
	}
	if len(retrieved) != 0 {
		t.Errorf("Expected 0 roles, got %d", len(retrieved))
	}

	// Test UpdateBatch with non-existent roles
	nonExistentRole, _ := entities.NewRole("non-existent", "Non Existent", "Test role")
	err = repo.UpdateBatch(ctx, []*entities.Role{nonExistentRole})
	if err == nil {
		t.Error("Expected error updating non-existent roles")
	}
}

func TestMockRoleRepository_DeleteCascade(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create parent and child roles
	parentRole, _ := entities.NewRole("parent-delete", "Parent Delete", "Parent role")
	childRole, _ := entities.NewRole("child-delete", "Child Delete", "Child role")

	repo.Create(ctx, parentRole)
	repo.Create(ctx, childRole)

	parentID := string(parentRole.ID)
	childID := string(childRole.ID)

	// Set up hierarchy
	repo.UpdateParentRole(ctx, childID, parentID)

	// Add permissions and users
	repo.AddPermissionToRole(ctx, parentID, "test:permission")
	repo.AssignRoleToUser(ctx, parentID, "test-user")

	// Delete parent role
	err := repo.Delete(ctx, parentID)
	if err != nil {
		t.Errorf("Unexpected error deleting parent role: %v", err)
	}

	// Verify parent role is deleted
	_, err = repo.GetByID(ctx, parentID)
	if err == nil {
		t.Error("Expected error getting deleted parent role")
	}

	// Verify child role's parent relationship is removed
	_, err = repo.GetParentRole(ctx, childID)
	if err == nil {
		t.Error("Expected error getting parent of orphaned child role")
	}
}

func TestMockRoleRepository_ConflictDetection(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	role1, _ := entities.NewRole("conflict-role-1", "Conflict Role 1", "Test role")
	role2, _ := entities.NewRole("conflict-role-2", "Conflict Role 2", "Test role")

	repo.Create(ctx, role1)
	repo.Create(ctx, role2)

	roleID1 := string(role1.ID)
	roleID2 := string(role2.ID)

	// Test CheckRoleConflicts
	result, err := repo.CheckRoleConflicts(ctx, "test-user", []string{roleID1, roleID2})
	if err != nil {
		t.Errorf("Unexpected error checking role conflicts: %v", err)
	}
	if result.HasConflicts {
		t.Error("Expected no conflicts")
	}

	// Test with hierarchy error
	repo.SetHierarchyError(true)
	_, err = repo.CheckRoleConflicts(ctx, "test-user", []string{roleID1})
	if err == nil {
		t.Error("Expected conflict check error")
	}
}

func TestMockRoleRepository_ComplexHierarchy(t *testing.T) {
	repo := NewMockRoleRepository()
	ctx := context.Background()

	// Create a 3-level hierarchy
	level1, _ := entities.NewRole("level-1", "Level 1", "Root role")
	level2, _ := entities.NewRole("level-2", "Level 2", "Middle role")
	level3, _ := entities.NewRole("level-3", "Level 3", "Leaf role")

	repo.Create(ctx, level1)
	repo.Create(ctx, level2)
	repo.Create(ctx, level3)

	id1 := string(level1.ID)
	id2 := string(level2.ID)
	id3 := string(level3.ID)

	// Build hierarchy
	repo.UpdateParentRole(ctx, id2, id1)
	repo.UpdateParentRole(ctx, id3, id2)

	// Test GetRoleHierarchy from root
	hierarchy, err := repo.GetRoleHierarchy(ctx, id1)
	if err != nil {
		t.Errorf("Unexpected error getting hierarchy: %v", err)
	}
	if len(hierarchy.Children) != 1 {
		t.Errorf("Expected 1 child at level 1, got %d", len(hierarchy.Children))
	}
	if len(hierarchy.Children[0].Children) != 1 {
		t.Errorf("Expected 1 child at level 2, got %d", len(hierarchy.Children[0].Children))
	}

	// Test inherited permissions through 3 levels
	repo.AddPermissionToRole(ctx, id1, "level1:perm")
	repo.AddPermissionToRole(ctx, id2, "level2:perm")
	repo.AddPermissionToRole(ctx, id3, "level3:perm")

	allPerms, err := repo.GetAllRolePermissions(ctx, id3, true)
	if err != nil {
		t.Errorf("Unexpected error getting all permissions: %v", err)
	}
	if len(allPerms) != 3 {
		t.Errorf("Expected 3 inherited permissions, got %d", len(allPerms))
	}
}
